package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"

	"github.com/mastercap/backend/config"
	"github.com/mastercap/backend/internal/modules/notifications"
	"github.com/mastercap/backend/internal/platform"
)

// --- ComplianceAlerter ---

// ComplianceAlerter checks for upcoming compliance deadlines and sends WhatsApp alerts.
type ComplianceAlerter struct {
	pool *pgxpool.Pool
	rdb  *redis.Client
	cfg  *config.Config
}

// NewComplianceAlerter creates a new ComplianceAlerter.
func NewComplianceAlerter(pool *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) *ComplianceAlerter {
	return &ComplianceAlerter{pool: pool, rdb: rdb, cfg: cfg}
}

// Handle is invoked by Asynq when a compliance:alert task fires.
// It queries compliance_items due within 30 days across all orgs,
// finds contacts with founder/admin roles, and sends formatted WhatsApp messages.
func (a *ComplianceAlerter) Handle(ctx context.Context, t *asynq.Task) error {
	log.Info().Str("type", t.Type()).Msg("compliance alert job started")

	type alertTarget struct {
		phone    string
		title    string
		dueDate  string
		orgName  string
		itemID   string
	}

	targets, err := platform.WithUnscopedResult(ctx, a.pool, func(tx pgx.Tx) ([]alertTarget, error) {
		rows, err := tx.Query(ctx,
			`SELECT u.phone, ci.title, ci.due_date::TEXT, o.name, ci.id::TEXT
			 FROM compliance_items ci
			 JOIN organisations o ON o.id = ci.org_id
			 JOIN org_members om ON om.org_id = ci.org_id AND om.role IN ('founder', 'admin')
			 JOIN users u ON u.id = om.user_id
			 WHERE ci.due_date BETWEEN CURRENT_DATE AND CURRENT_DATE + INTERVAL '30 days'
			   AND ci.status != 'completed'
			   AND u.phone IS NOT NULL
			   AND (ci.last_alert_sent IS NULL OR ci.last_alert_sent < CURRENT_DATE)
			 ORDER BY ci.due_date ASC`)
		if err != nil {
			return nil, fmt.Errorf("query compliance items: %w", err)
		}
		defer rows.Close()

		var results []alertTarget
		for rows.Next() {
			var at alertTarget
			if err := rows.Scan(&at.phone, &at.title, &at.dueDate, &at.orgName, &at.itemID); err != nil {
				return nil, fmt.Errorf("scan compliance alert target: %w", err)
			}
			results = append(results, at)
		}
		return results, rows.Err()
	})
	if err != nil {
		return fmt.Errorf("compliance alerter: query targets: %w", err)
	}

	log.Info().Int("targets", len(targets)).Msg("compliance alerter: found alert targets")

	if len(targets) == 0 {
		return nil
	}

	wa := notifications.NewWhatsAppClient(a.cfg.WhatsAppToken, a.cfg.WhatsAppPhoneNumberID)
	var sendErrors int

	for _, tgt := range targets {
		msg := fmt.Sprintf(
			"*MasterCap Compliance Alert*\n\n"+
				"Organisation: %s\n"+
				"Item: %s\n"+
				"Due: %s\n\n"+
				"Please take action before the deadline.\n"+
				"Tafadhali chukua hatua kabla ya tarehe ya mwisho.",
			tgt.orgName, tgt.title, tgt.dueDate,
		)

		if err := wa.SendTextMessage(ctx, tgt.phone, msg); err != nil {
			log.Error().Err(err).
				Str("phone", tgt.phone).
				Str("item", tgt.title).
				Msg("compliance alerter: send failed")
			sendErrors++
			continue
		}

		log.Info().
			Str("phone", tgt.phone).
			Str("item", tgt.title).
			Str("due", tgt.dueDate).
			Msg("compliance alerter: alert sent")
	}

	// Update last_alert_sent for all eligible items.
	if err := platform.WithUnscoped(ctx, a.pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`UPDATE compliance_items
			 SET last_alert_sent = CURRENT_DATE
			 WHERE due_date BETWEEN CURRENT_DATE AND CURRENT_DATE + INTERVAL '30 days'
			   AND status != 'completed'
			   AND (last_alert_sent IS NULL OR last_alert_sent < CURRENT_DATE)`)
		return err
	}); err != nil {
		log.Error().Err(err).Msg("compliance alerter: failed to update last_alert_sent")
	}

	if sendErrors > 0 {
		return fmt.Errorf("compliance alerter: %d of %d alerts failed", sendErrors, len(targets))
	}

	log.Info().Int("sent", len(targets)-sendErrors).Msg("compliance alerter: completed")
	return nil
}

// --- WhatsAppSender ---

// WhatsAppSendPayload is the task payload for sending a WhatsApp message.
type WhatsAppSendPayload struct {
	To      string `json:"to"`
	Message string `json:"message"`
}

// WhatsAppSender sends a message via Meta Cloud API.
type WhatsAppSender struct {
	cfg *config.Config
}

// NewWhatsAppSender creates a new WhatsAppSender.
func NewWhatsAppSender(cfg *config.Config) *WhatsAppSender {
	return &WhatsAppSender{cfg: cfg}
}

// Handle processes a whatsapp:send task.
func (s *WhatsAppSender) Handle(ctx context.Context, t *asynq.Task) error {
	var payload WhatsAppSendPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("whatsapp sender: unmarshal payload: %w", err)
	}

	log.Info().
		Str("to", payload.To).
		Msg("whatsapp sender: sending message")

	wa := notifications.NewWhatsAppClient(s.cfg.WhatsAppToken, s.cfg.WhatsAppPhoneNumberID)
	if err := wa.SendTextMessage(ctx, payload.To, payload.Message); err != nil {
		return fmt.Errorf("whatsapp sender: send failed: %w", err)
	}

	log.Info().Str("to", payload.To).Msg("whatsapp sender: message sent")
	return nil
}

// --- ExchangeRateRefresher ---

// ExchangeRateRefresher fetches the latest BOT exchange rate and caches it in Redis.
type ExchangeRateRefresher struct {
	rdb *redis.Client
	cfg *config.Config
}

// NewExchangeRateRefresher creates a new ExchangeRateRefresher.
func NewExchangeRateRefresher(rdb *redis.Client, cfg *config.Config) *ExchangeRateRefresher {
	return &ExchangeRateRefresher{rdb: rdb, cfg: cfg}
}

// Handle fetches USD/TZS from a public exchange rate API, stores in Redis with 24h TTL.
func (r *ExchangeRateRefresher) Handle(ctx context.Context, t *asynq.Task) error {
	log.Info().Str("type", t.Type()).Msg("exchange rate refresh job started")

	apiURL := r.cfg.BOTExchangeRateURL
	if apiURL == "" {
		// Fallback to a common free exchange rate API.
		apiURL = "https://open.er-api.com/v6/latest/USD"
	}

	httpClient := &http.Client{Timeout: 15 * time.Second}
	resp, err := httpClient.Get(apiURL)
	if err != nil {
		return fmt.Errorf("exchange rate: fetch from %s: %w", apiURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("exchange rate: API returned %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("exchange rate: read response body: %w", err)
	}

	// Parse the response — expecting a JSON object with "rates" containing "TZS".
	var apiResp struct {
		Rates map[string]float64 `json:"rates"`
	}
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return fmt.Errorf("exchange rate: parse response: %w", err)
	}

	tzsRate, ok := apiResp.Rates["TZS"]
	if !ok {
		return fmt.Errorf("exchange rate: TZS rate not found in API response")
	}

	// Store in Redis with 24h TTL.
	rateStr := fmt.Sprintf("%.4f", tzsRate)
	if err := r.rdb.Set(ctx, "exchange_rate:USD_TZS", rateStr, 24*time.Hour).Err(); err != nil {
		return fmt.Errorf("exchange rate: store in redis: %w", err)
	}

	log.Info().
		Str("rate", rateStr).
		Str("source", apiURL).
		Msg("exchange rate: USD/TZS rate cached successfully")

	return nil
}
