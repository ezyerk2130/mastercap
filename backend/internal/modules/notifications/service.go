package notifications

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"

	"github.com/mastercap/backend/config"
	"github.com/mastercap/backend/internal/platform"
)

// Service handles notification business logic including WhatsApp command routing.
type Service struct {
	pool     *pgxpool.Pool
	rdb      *redis.Client
	cfg      *config.Config
	whatsapp *WhatsAppClient
	email    *EmailSender
}

// NewService creates a notification Service with all required clients.
func NewService(pool *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) *Service {
	return &Service{
		pool:     pool,
		rdb:      rdb,
		cfg:      cfg,
		whatsapp: NewWhatsAppClient(cfg.WhatsAppToken, cfg.WhatsAppPhoneNumberID),
		email:    NewEmailSender(cfg),
	}
}

// HandleCommand routes an inbound WhatsApp command to the appropriate handler
// and sends a response back to the user.
func (s *Service) HandleCommand(ctx context.Context, cmd WhatsAppCommand) error {
	log.Info().
		Str("from", cmd.From).
		Str("command", cmd.Command).
		Str("args", cmd.Args).
		Msg("notifications: handling whatsapp command")

	var responseText string
	var err error

	switch cmd.Command {
	case CmdStructure:
		responseText, err = s.handleStructureCommand(ctx, cmd)
	case CmdCapTable:
		responseText, err = s.handleCapTableCommand(ctx, cmd)
	case CmdVesting:
		responseText, err = s.handleVestingCommand(ctx, cmd)
	case CmdAlerts:
		responseText, err = s.handleAlertsCommand(ctx, cmd)
	case CmdHelp:
		responseText = buildHelpResponse()
	default:
		responseText = buildHelpResponse()
	}

	if err != nil {
		log.Error().Err(err).Str("command", cmd.Command).Msg("notifications: command handler failed")
		responseText = "Sorry, an error occurred processing your request. Please try again later.\n\nPole, kosa imetokea wakati wa kushughulikia ombi lako. Tafadhali jaribu tena baadaye."
	}

	if sendErr := s.whatsapp.SendTextMessage(ctx, cmd.From, responseText); sendErr != nil {
		return fmt.Errorf("notifications: send response to %s: %w", cmd.From, sendErr)
	}

	return nil
}

// handleStructureCommand returns a summary of the user's organisation structure.
func (s *Service) handleStructureCommand(ctx context.Context, cmd WhatsAppCommand) (string, error) {
	// Look up the organisation linked to this phone number.
	type orgInfo struct {
		name     string
		orgType  string
		regNum   string
		country  string
	}

	info, err := platform.WithUnscopedResult(ctx, s.pool, func(tx pgx.Tx) (*orgInfo, error) {
		var o orgInfo
		err := tx.QueryRow(ctx,
			`SELECT o.name, o.entity_type, COALESCE(o.registration_number, 'N/A'), COALESCE(o.country, 'TZ')
			 FROM organisations o
			 JOIN users u ON u.id = ANY(
				SELECT user_id FROM org_members WHERE org_id = o.id
			 )
			 WHERE u.phone = $1
			 LIMIT 1`, cmd.From,
		).Scan(&o.name, &o.orgType, &o.regNum, &o.country)
		if err != nil {
			return nil, err
		}
		return &o, nil
	})
	if err != nil {
		return "", fmt.Errorf("query org structure: %w", err)
	}

	return fmt.Sprintf(
		"*Company Structure / Muundo wa Kampuni*\n\n"+
			"Name: %s\n"+
			"Type: %s\n"+
			"Registration: %s\n"+
			"Country: %s\n\n"+
			"Use /captable for ownership details.",
		info.name, info.orgType, info.regNum, info.country,
	), nil
}

// handleCapTableCommand returns a cap table summary.
func (s *Service) handleCapTableCommand(ctx context.Context, cmd WhatsAppCommand) (string, error) {
	type capEntry struct {
		name       string
		shares     string
		percentage string
	}

	entries, err := platform.WithUnscopedResult(ctx, s.pool, func(tx pgx.Tx) ([]capEntry, error) {
		rows, err := tx.Query(ctx,
			`SELECT sh.full_name, CAST(COALESCE(SUM(
				CASE
					WHEN st.to_shareholder_id = sh.id THEN CAST(st.quantity AS NUMERIC)
					WHEN st.from_shareholder_id = sh.id THEN -CAST(st.quantity AS NUMERIC)
					ELSE 0
				END
			), 0) AS TEXT) AS total_shares
			 FROM shareholders sh
			 JOIN org_members om ON om.org_id = sh.org_id
			 JOIN users u ON u.id = om.user_id
			 LEFT JOIN share_transactions st ON (st.to_shareholder_id = sh.id OR st.from_shareholder_id = sh.id)
			 WHERE u.phone = $1
			 GROUP BY sh.id, sh.full_name
			 HAVING COALESCE(SUM(
				CASE
					WHEN st.to_shareholder_id = sh.id THEN CAST(st.quantity AS NUMERIC)
					WHEN st.from_shareholder_id = sh.id THEN -CAST(st.quantity AS NUMERIC)
					ELSE 0
				END
			 ), 0) > 0
			 ORDER BY total_shares DESC
			 LIMIT 10`, cmd.From)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		var results []capEntry
		for rows.Next() {
			var e capEntry
			if err := rows.Scan(&e.name, &e.shares); err != nil {
				return nil, err
			}
			results = append(results, e)
		}
		return results, rows.Err()
	})
	if err != nil {
		return "", fmt.Errorf("query cap table: %w", err)
	}

	if len(entries) == 0 {
		return "No cap table data found for your organisation.\nHakuna data ya jedwali la hisa kwa shirika lako.", nil
	}

	var sb strings.Builder
	sb.WriteString("*Cap Table / Jedwali la Hisa*\n\n")
	for _, e := range entries {
		sb.WriteString(fmt.Sprintf("- %s: %s shares\n", e.name, e.shares))
	}
	sb.WriteString("\nFor full details, visit the MasterCap dashboard.")

	return sb.String(), nil
}

// handleVestingCommand returns vesting info for the requesting user.
func (s *Service) handleVestingCommand(ctx context.Context, cmd WhatsAppCommand) (string, error) {
	type vestInfo struct {
		employeeName  string
		totalOptions  string
		grantDate     string
		cliffMonths   int
		vestingMonths int
		status        string
	}

	grants, err := platform.WithUnscopedResult(ctx, s.pool, func(tx pgx.Tx) ([]vestInfo, error) {
		rows, err := tx.Query(ctx,
			`SELECT sh.full_name, eg.total_options, eg.grant_date, eg.cliff_months, eg.vesting_months, eg.status
			 FROM esop_grants eg
			 JOIN shareholders sh ON sh.id = eg.employee_id
			 JOIN org_members om ON om.org_id = eg.org_id
			 JOIN users u ON u.id = om.user_id
			 WHERE u.phone = $1
			 ORDER BY eg.grant_date DESC
			 LIMIT 5`, cmd.From)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		var results []vestInfo
		for rows.Next() {
			var v vestInfo
			if err := rows.Scan(&v.employeeName, &v.totalOptions, &v.grantDate, &v.cliffMonths, &v.vestingMonths, &v.status); err != nil {
				return nil, err
			}
			results = append(results, v)
		}
		return results, rows.Err()
	})
	if err != nil {
		return "", fmt.Errorf("query vesting: %w", err)
	}

	if len(grants) == 0 {
		return "No ESOP grants found for your organisation.\nHakuna ruzuku za ESOP zilizopatikana kwa shirika lako.", nil
	}

	var sb strings.Builder
	sb.WriteString("*Vesting Schedule / Ratiba ya Umiliki*\n\n")
	for _, g := range grants {
		sb.WriteString(fmt.Sprintf(
			"- %s: %s options, granted %s, cliff %d mo, vesting %d mo (%s)\n",
			g.employeeName, g.totalOptions, g.grantDate,
			g.cliffMonths, g.vestingMonths, g.status,
		))
	}

	return sb.String(), nil
}

// handleAlertsCommand returns upcoming compliance deadlines.
func (s *Service) handleAlertsCommand(ctx context.Context, cmd WhatsAppCommand) (string, error) {
	type alertItem struct {
		title   string
		dueDate string
	}

	items, err := platform.WithUnscopedResult(ctx, s.pool, func(tx pgx.Tx) ([]alertItem, error) {
		rows, err := tx.Query(ctx,
			`SELECT ci.title, ci.due_date::TEXT
			 FROM compliance_items ci
			 JOIN org_members om ON om.org_id = ci.org_id
			 JOIN users u ON u.id = om.user_id
			 WHERE u.phone = $1
			   AND ci.due_date >= CURRENT_DATE
			   AND ci.status != 'completed'
			 ORDER BY ci.due_date ASC
			 LIMIT 10`, cmd.From)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		var results []alertItem
		for rows.Next() {
			var a alertItem
			if err := rows.Scan(&a.title, &a.dueDate); err != nil {
				return nil, err
			}
			results = append(results, a)
		}
		return results, rows.Err()
	})
	if err != nil {
		return "", fmt.Errorf("query alerts: %w", err)
	}

	if len(items) == 0 {
		return "No upcoming compliance deadlines.\nHakuna tarehe za mwisho za uzingatiaji zinazokuja.", nil
	}

	var sb strings.Builder
	sb.WriteString("*Upcoming Deadlines / Tarehe za Mwisho Zinazokuja*\n\n")
	for _, item := range items {
		sb.WriteString(fmt.Sprintf("- %s — due %s\n", item.title, item.dueDate))
	}
	sb.WriteString("\nStay compliant! / Zingatia sheria!")

	return sb.String(), nil
}

// buildHelpResponse returns the help text in both English and Swahili.
func buildHelpResponse() string {
	return "*MasterCap Bot — Help / Msaada*\n\n" +
		"Available commands / Amri zinazopatikana:\n\n" +
		"/structure — View company structure / Angalia muundo wa kampuni\n" +
		"/captable — View cap table summary / Angalia muhtasari wa jedwali la hisa\n" +
		"/vesting — View ESOP vesting schedule / Angalia ratiba ya umiliki wa ESOP\n" +
		"/alerts — View upcoming compliance deadlines / Angalia tarehe za mwisho za uzingatiaji\n" +
		"/help — Show this help message / Onyesha ujumbe huu wa msaada\n\n" +
		"Just type a command to get started!\n" +
		"Andika amri kuanza!"
}

// SendComplianceAlerts queries upcoming compliance items and sends WhatsApp alerts
// to org admins/founders.
func (s *Service) SendComplianceAlerts(ctx context.Context) error {
	type alertTarget struct {
		phone   string
		title   string
		dueDate string
		orgName string
	}

	targets, err := platform.WithUnscopedResult(ctx, s.pool, func(tx pgx.Tx) ([]alertTarget, error) {
		rows, err := tx.Query(ctx,
			`SELECT u.phone, ci.title, ci.due_date::TEXT, o.name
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
			return nil, err
		}
		defer rows.Close()

		var results []alertTarget
		for rows.Next() {
			var t alertTarget
			if err := rows.Scan(&t.phone, &t.title, &t.dueDate, &t.orgName); err != nil {
				return nil, err
			}
			results = append(results, t)
		}
		return results, rows.Err()
	})
	if err != nil {
		return fmt.Errorf("query compliance alerts: %w", err)
	}

	log.Info().Int("count", len(targets)).Msg("notifications: sending compliance alerts")

	var sendErrors int
	for _, t := range targets {
		msg := fmt.Sprintf(
			"*MasterCap Compliance Alert*\n\n"+
				"Organisation: %s\n"+
				"Item: %s\n"+
				"Due: %s\n\n"+
				"Please take action before the deadline.\n"+
				"Tafadhali chukua hatua kabla ya tarehe ya mwisho.",
			t.orgName, t.title, t.dueDate,
		)

		if err := s.whatsapp.SendTextMessage(ctx, t.phone, msg); err != nil {
			log.Error().Err(err).Str("phone", t.phone).Str("title", t.title).Msg("notifications: failed to send compliance alert")
			sendErrors++
			continue
		}
	}

	// Update last_alert_sent for items we attempted to alert on.
	if len(targets) > 0 {
		if err := platform.WithUnscoped(ctx, s.pool, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx,
				`UPDATE compliance_items
				 SET last_alert_sent = CURRENT_DATE
				 WHERE due_date BETWEEN CURRENT_DATE AND CURRENT_DATE + INTERVAL '30 days'
				   AND status != 'completed'
				   AND (last_alert_sent IS NULL OR last_alert_sent < CURRENT_DATE)`)
			return err
		}); err != nil {
			log.Error().Err(err).Msg("notifications: failed to update last_alert_sent")
		}
	}

	if sendErrors > 0 {
		return fmt.Errorf("notifications: %d of %d alerts failed to send", sendErrors, len(targets))
	}

	return nil
}
