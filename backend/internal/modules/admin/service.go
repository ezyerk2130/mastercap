package admin

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"

	"github.com/mastercap/backend/config"
	"github.com/mastercap/backend/internal/platform"
)

// Service orchestrates admin back-office operations across
// the onboarding pipeline, verification, and configuration.
type Service struct {
	pool         *pgxpool.Pool
	rdb          *redis.Client
	cfg          *config.Config
	onboarding   *OnboardingRepository
	verification *VerificationService
}

// NewService creates a new admin Service wired with all sub-components.
func NewService(pool *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) *Service {
	return &Service{
		pool:         pool,
		rdb:          rdb,
		cfg:          cfg,
		onboarding:   NewOnboardingRepository(),
		verification: NewVerificationService(),
	}
}

// --- Pipeline board ---

// GetPipelineBoard returns all onboarding cases grouped by stage.
func (s *Service) GetPipelineBoard(ctx context.Context) (*PipelineBoard, *platform.AppError) {
	board, err := platform.WithUnscopedResult(ctx, s.pool, func(tx pgx.Tx) (*PipelineBoard, error) {
		cases, err := s.onboarding.ListCases(ctx, tx)
		if err != nil {
			return nil, err
		}

		board := &PipelineBoard{
			Collection:   []OnboardingCase{},
			Digitization: []OnboardingCase{},
			Verification: []OnboardingCase{},
			Live:         []OnboardingCase{},
		}

		for _, c := range cases {
			switch c.Stage {
			case StageCollection:
				board.Collection = append(board.Collection, c)
			case StageDigitization:
				board.Digitization = append(board.Digitization, c)
			case StageVerification:
				board.Verification = append(board.Verification, c)
			case StageLive:
				board.Live = append(board.Live, c)
			}
		}

		return board, nil
	})
	if err != nil {
		log.Error().Err(err).Msg("admin: get pipeline board failed")
		return nil, platform.ErrInternal
	}
	return board, nil
}

// UpdateCaseStage moves an onboarding case to a new pipeline stage.
func (s *Service) UpdateCaseStage(ctx context.Context, userID, caseID, stage string) (*OnboardingCase, *platform.AppError) {
	updated, err := platform.WithUnscopedResult(ctx, s.pool, func(tx pgx.Tx) (*OnboardingCase, error) {
		return s.onboarding.UpdateStage(ctx, tx, caseID, stage, userID)
	})
	if err != nil {
		log.Error().Err(err).Str("case_id", caseID).Str("stage", stage).Msg("admin: update case stage failed")
		return nil, platform.NewNotFoundError("onboarding case")
	}
	return updated, nil
}

// --- Verification ---

// GetVerificationData fetches all data needed for side-by-side verification.
func (s *Service) GetVerificationData(ctx context.Context, orgID string) (*VerificationData, *platform.AppError) {
	data, err := platform.WithUnscopedResult(ctx, s.pool, func(tx pgx.Tx) (*VerificationData, error) {
		return s.verification.GetVerificationData(ctx, tx, orgID)
	})
	if err != nil {
		log.Error().Err(err).Str("org_id", orgID).Msg("admin: get verification data failed")
		return nil, platform.NewNotFoundError("organization")
	}
	return data, nil
}

// ApproveVerification approves an organization and moves its case to "live".
func (s *Service) ApproveVerification(ctx context.Context, userID, orgID string) *platform.AppError {
	err := platform.WithUnscoped(ctx, s.pool, func(tx pgx.Tx) error {
		return s.verification.ApproveOrg(ctx, tx, userID, orgID)
	})
	if err != nil {
		log.Error().Err(err).Str("org_id", orgID).Msg("admin: approve verification failed")
		return platform.NewNotFoundError("organization")
	}
	return nil
}

// --- Configuration ---

// GetTaxRates returns the current tax rate configuration.
func (s *Service) GetTaxRates(ctx context.Context) (*TaxRateConfig, *platform.AppError) {
	rates, err := platform.WithUnscopedResult(ctx, s.pool, func(tx pgx.Tx) (*TaxRateConfig, error) {
		var cfg TaxRateConfig
		err := tx.QueryRow(ctx,
			`SELECT stamp_duty_rate, cgt_resident_rate, cgt_non_resident_rate
			 FROM system_config
			 WHERE key = 'tax_rates'
			 LIMIT 1`,
		).Scan(&cfg.StampDutyRate, &cfg.CGTResidentRate, &cfg.CGTNonResidentRate)
		if err != nil {
			if err == pgx.ErrNoRows {
				// Return defaults.
				return &TaxRateConfig{
					StampDutyRate:      1.0,
					CGTResidentRate:    10.0,
					CGTNonResidentRate: 20.0,
				}, nil
			}
			return nil, err
		}
		return &cfg, nil
	})
	if err != nil {
		log.Error().Err(err).Msg("admin: get tax rates failed")
		return nil, platform.ErrInternal
	}
	return rates, nil
}

// UpdateTaxRates patches the tax rate configuration.
func (s *Service) UpdateTaxRates(ctx context.Context, userID string, req UpdateTaxRatesRequest) (*TaxRateConfig, *platform.AppError) {
	rates, err := platform.WithUnscopedResult(ctx, s.pool, func(tx pgx.Tx) (*TaxRateConfig, error) {
		// Upsert tax rates into system_config.
		var cfg TaxRateConfig
		err := tx.QueryRow(ctx,
			`INSERT INTO system_config (key, stamp_duty_rate, cgt_resident_rate, cgt_non_resident_rate)
			 VALUES ('tax_rates',
			         COALESCE($1, 1.0),
			         COALESCE($2, 10.0),
			         COALESCE($3, 20.0))
			 ON CONFLICT (key) DO UPDATE SET
			   stamp_duty_rate = COALESCE($1, system_config.stamp_duty_rate),
			   cgt_resident_rate = COALESCE($2, system_config.cgt_resident_rate),
			   cgt_non_resident_rate = COALESCE($3, system_config.cgt_non_resident_rate),
			   updated_at = NOW()
			 RETURNING stamp_duty_rate, cgt_resident_rate, cgt_non_resident_rate`,
			req.StampDutyRate, req.CGTResidentRate, req.CGTNonResidentRate,
		).Scan(&cfg.StampDutyRate, &cfg.CGTResidentRate, &cfg.CGTNonResidentRate)
		if err != nil {
			return nil, err
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			UserID:     userID,
			Action:     "update",
			EntityType: "system_config",
			EntityID:   "tax_rates",
			NewValues:  cfg,
		})

		return &cfg, nil
	})
	if err != nil {
		log.Error().Err(err).Msg("admin: update tax rates failed")
		return nil, platform.ErrInternal
	}
	return rates, nil
}

// GetGePGEntries returns GePG control number tracker entries.
func (s *Service) GetGePGEntries(ctx context.Context) ([]GePGEntry, *platform.AppError) {
	entries, err := platform.WithUnscopedResult(ctx, s.pool, func(tx pgx.Tx) ([]GePGEntry, error) {
		rows, err := tx.Query(ctx,
			`SELECT g.id, g.control_number, g.org_id, o.name AS org_name,
			        g.amount, g.currency, g.status, g.created_at
			 FROM gepg_payments g
			 JOIN organizations o ON o.id = g.org_id
			 ORDER BY g.created_at DESC
			 LIMIT 100`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		var entries []GePGEntry
		for rows.Next() {
			var e GePGEntry
			if err := rows.Scan(
				&e.ID, &e.ControlNumber, &e.OrgID, &e.OrgName,
				&e.Amount, &e.Currency, &e.Status, &e.CreatedAt,
			); err != nil {
				return nil, err
			}
			entries = append(entries, e)
		}
		if entries == nil {
			entries = []GePGEntry{}
		}
		return entries, rows.Err()
	})
	if err != nil {
		log.Error().Err(err).Msg("admin: get gepg entries failed")
		return nil, platform.ErrInternal
	}
	return entries, nil
}
