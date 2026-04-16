package jobs

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"

	"github.com/mastercap/backend/config"
	"github.com/mastercap/backend/internal/modules/compliance"
	"github.com/mastercap/backend/internal/platform"
)

// BRELASyncer queries all organisations with a BRELA number and synchronises
// their registration data with the BRELA ORS system.
type BRELASyncer struct {
	pool *pgxpool.Pool
	cfg  *config.Config
}

// NewBRELASyncer creates a new BRELASyncer.
func NewBRELASyncer(pool *pgxpool.Pool, cfg *config.Config) *BRELASyncer {
	return &BRELASyncer{pool: pool, cfg: cfg}
}

// Handle is invoked by Asynq when a brela:sync task fires.
func (s *BRELASyncer) Handle(ctx context.Context, t *asynq.Task) error {
	log.Info().Str("type", t.Type()).Msg("brela sync: job started")

	// 1. Query all organisations with a BRELA number (cross-tenant).
	type orgRow struct {
		ID           string
		Name         string
		BRELANumber  string
		Status       *string
		ShareCapital *string
	}

	orgs, err := platform.WithUnscopedResult(ctx, s.pool, func(tx pgx.Tx) ([]orgRow, error) {
		rows, err := tx.Query(ctx,
			`SELECT id::TEXT, name, brela_number, status, share_capital::TEXT
			 FROM organizations
			 WHERE brela_number IS NOT NULL AND brela_number != ''
			 ORDER BY name ASC`)
		if err != nil {
			return nil, fmt.Errorf("brela sync: query organizations: %w", err)
		}
		defer rows.Close()

		var results []orgRow
		for rows.Next() {
			var o orgRow
			if err := rows.Scan(&o.ID, &o.Name, &o.BRELANumber, &o.Status, &o.ShareCapital); err != nil {
				return nil, fmt.Errorf("brela sync: scan organization: %w", err)
			}
			results = append(results, o)
		}
		return results, rows.Err()
	})
	if err != nil {
		return fmt.Errorf("brela sync: fetch organizations: %w", err)
	}

	log.Info().Int("org_count", len(orgs)).Msg("brela sync: found organizations with BRELA numbers")

	if len(orgs) == 0 {
		return nil
	}

	// 2. Initialize BRELA client.
	brelaClient := compliance.NewBRELAClient(compliance.BRELAConfig{
		APIURL: s.cfg.GePGAPIURL, // BRELA config could be separate; reusing for now
	})

	var syncCount, discrepancyCount int

	// 3. For each org, fetch details from BRELA and compare.
	for _, org := range orgs {
		lg := log.With().
			Str("org_id", org.ID).
			Str("brela_number", org.BRELANumber).
			Str("org_name", org.Name).
			Logger()

		details, err := brelaClient.FetchCompanyDetails(ctx, org.BRELANumber)
		if err != nil {
			lg.Error().Err(err).Msg("brela sync: fetch company details failed, skipping")
			continue
		}

		syncCount++

		// 4. Compare fetched data with stored data and collect discrepancies.
		type discrepancy struct {
			Field    string `json:"field"`
			OurValue string `json:"our_value"`
			BRELAVal string `json:"brela_value"`
		}
		var discrepancies []discrepancy

		if details.CompanyName != "" && details.CompanyName != "Company details not yet available (stub)" && details.CompanyName != org.Name {
			discrepancies = append(discrepancies, discrepancy{
				Field:    "name",
				OurValue: org.Name,
				BRELAVal: details.CompanyName,
			})
		}

		if details.Status != "" && details.Status != "unknown" {
			orgStatus := ""
			if org.Status != nil {
				orgStatus = *org.Status
			}
			if orgStatus != "" && orgStatus != details.Status {
				discrepancies = append(discrepancies, discrepancy{
					Field:    "status",
					OurValue: orgStatus,
					BRELAVal: details.Status,
				})
			}
		}

		// 5. Upsert into brela_registrations and log discrepancies.
		if err := platform.WithTx(ctx, s.pool, org.ID, func(tx pgx.Tx) error {
			// Upsert the brela_registrations record.
			_, err := tx.Exec(ctx,
				`INSERT INTO brela_registrations (org_id, brela_number, company_name, company_type, status, retrieved_at)
				 VALUES ($1, $2, $3, $4, $5, $6)
				 ON CONFLICT (org_id) DO UPDATE SET
				   company_name = EXCLUDED.company_name,
				   company_type = EXCLUDED.company_type,
				   status       = EXCLUDED.status,
				   retrieved_at = EXCLUDED.retrieved_at`,
				org.ID, org.BRELANumber, details.CompanyName,
				details.CompanyType, details.Status, details.RetrievedAt,
			)
			if err != nil {
				return fmt.Errorf("brela sync: upsert registration: %w", err)
			}

			// Write audit log if discrepancies were found.
			if len(discrepancies) > 0 {
				discrepancyCount += len(discrepancies)

				discJSON, _ := json.Marshal(discrepancies)
				lg.Warn().
					RawJSON("discrepancies", discJSON).
					Int("count", len(discrepancies)).
					Msg("brela sync: discrepancies found")

				platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
					OrgID:      org.ID,
					Action:     "update",
					EntityType: "brela_registration",
					EntityID:   org.BRELANumber,
					OldValues: map[string]interface{}{
						"name":   org.Name,
						"status": org.Status,
					},
					NewValues: map[string]interface{}{
						"brela_name":    details.CompanyName,
						"brela_status":  details.Status,
						"discrepancies": discrepancies,
					},
				})
			}

			return nil
		}); err != nil {
			lg.Error().Err(err).Msg("brela sync: persist sync result failed")
			continue
		}
	}

	log.Info().
		Int("synced", syncCount).
		Int("discrepancies", discrepancyCount).
		Int("total_orgs", len(orgs)).
		Msg("brela sync: job completed")

	return nil
}
