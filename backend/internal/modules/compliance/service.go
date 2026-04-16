package compliance

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"

	"github.com/mastercap/backend/config"
	"github.com/mastercap/backend/internal/crypto"
	"github.com/mastercap/backend/internal/platform"
)

// Service implements the business logic for the compliance module.
type Service struct {
	repo      *Repository
	pool      *pgxpool.Pool
	rdb       *redis.Client
	cfg       *config.Config
	gepg      *GePGClient
	brela     *BRELAClient
	encryptor *crypto.Encryptor
}

// NewService creates a new compliance service.
func NewService(pool *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) *Service {
	enc, err := crypto.NewEncryptor(cfg.EncryptionKey)
	if err != nil {
		log.Fatal().Err(err).Msg("compliance: failed to create encryptor")
	}

	return &Service{
		repo: NewRepository(pool),
		pool: pool,
		rdb:  rdb,
		cfg:  cfg,
		gepg: NewGePGClient(GePGConfig{
			APIURL:    cfg.GePGAPIURL,
			ServiceID: cfg.GePGServiceID,
			SPCode:    cfg.GePGSPCode,
		}),
		brela: NewBRELAClient(BRELAConfig{}),
		encryptor: enc,
	}
}

// GetComplianceStatus returns all compliance items for an organisation with a status summary.
func (s *Service) GetComplianceStatus(ctx context.Context, tenantID string) (*ComplianceStatusResponse, *platform.AppError) {
	resp, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*ComplianceStatusResponse, error) {
		items, err := s.repo.ListComplianceItems(ctx, tx, tenantID)
		if err != nil {
			return nil, err
		}

		counts, err := s.repo.CountComplianceItemsByStatus(ctx, tx, tenantID)
		if err != nil {
			return nil, err
		}

		total := 0
		for _, c := range counts {
			total += c
		}

		return &ComplianceStatusResponse{
			Items: items,
			Summary: ComplianceSummary{
				Total:     total,
				Pending:   counts["pending"],
				Submitted: counts["submitted"],
				Overdue:   counts["overdue"],
				Waived:    counts["waived"],
			},
		}, nil
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("compliance: get status failed")
		return nil, platform.ErrInternal
	}
	return resp, nil
}

// CreateComplianceItem creates a new compliance calendar entry.
func (s *Service) CreateComplianceItem(ctx context.Context, tenantID, userID string, req CreateComplianceItemRequest) (*ComplianceItem, *platform.AppError) {
	item, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*ComplianceItem, error) {
		item, err := s.repo.CreateComplianceItem(ctx, tx, tenantID, req)
		if err != nil {
			return nil, err
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      tenantID,
			UserID:     userID,
			Action:     "create",
			EntityType: "compliance_item",
			EntityID:   item.ID.String(),
			NewValues:  req,
		})

		return item, nil
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("compliance: create item failed")
		return nil, platform.ErrInternal
	}
	return item, nil
}

// UpdateComplianceItemStatus updates the status of a compliance item.
func (s *Service) UpdateComplianceItemStatus(ctx context.Context, tenantID, userID, itemID string, req UpdateComplianceItemRequest) *platform.AppError {
	err := platform.WithTx(ctx, s.pool, tenantID, func(tx pgx.Tx) error {
		// Fetch existing item for audit log
		oldItem, err := s.repo.GetComplianceItem(ctx, tx, itemID)
		if err != nil {
			return err
		}

		if err := s.repo.UpdateComplianceItemStatus(ctx, tx, itemID, req.Status); err != nil {
			return err
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      tenantID,
			UserID:     userID,
			Action:     "update",
			EntityType: "compliance_item",
			EntityID:   itemID,
			OldValues:  map[string]interface{}{"status": oldItem.Status},
			NewValues:  map[string]interface{}{"status": req.Status},
		})

		return nil
	})
	if err != nil {
		if errors.Is(err, ErrComplianceItemNotFound) {
			return platform.NewNotFoundError("compliance item")
		}
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("compliance: update item status failed")
		return platform.ErrInternal
	}
	return nil
}

// CalculateStampDuty computes stamp duty for a share transfer.
func (s *Service) CalculateStampDuty(req CalculateStampDutyRequest) (*StampDutyResponse, *platform.AppError) {
	result, err := CalculateStampDuty(req.TransferAmount, req.MarketValue, req.Currency)
	if err != nil {
		return nil, platform.NewValidationError(err.Error())
	}
	return &StampDutyResponse{StampDutyResult: result}, nil
}

// PayStampDuty calculates stamp duty, generates a GePG control number,
// and creates a compliance record for tracking.
func (s *Service) PayStampDuty(ctx context.Context, tenantID, userID string, req PayStampDutyRequest) (*StampDutyPaymentResponse, *platform.AppError) {
	// Calculate the duty amount
	dutyResult, err := CalculateStampDuty(req.TransferAmount, req.MarketValue, req.Currency)
	if err != nil {
		return nil, platform.NewValidationError(err.Error())
	}

	// Generate GePG control number
	controlNumber, err := s.gepg.GenerateControlNumber(ctx, dutyResult.DutyAmount, req.Currency, req.Description)
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("compliance: GePG control number generation failed")
		return nil, platform.NewInternalError("failed to generate payment control number")
	}

	// Create a compliance record for tracking the stamp duty payment
	txErr := platform.WithTx(ctx, s.pool, tenantID, func(tx pgx.Tx) error {
		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      tenantID,
			UserID:     userID,
			Action:     "create",
			EntityType: "stamp_duty_payment",
			EntityID:   controlNumber,
			NewValues: map[string]interface{}{
				"control_number":  controlNumber,
				"duty_amount":     dutyResult.DutyAmount,
				"transfer_amount": req.TransferAmount,
				"market_value":    req.MarketValue,
				"currency":        req.Currency,
				"description":     req.Description,
				"transaction_id":  req.TransactionID,
			},
		})

		return nil
	})
	if txErr != nil {
		log.Error().Err(txErr).Str("tenant_id", tenantID).Msg("compliance: stamp duty audit log failed")
		return nil, platform.ErrInternal
	}

	return &StampDutyPaymentResponse{
		ControlNumber: controlNumber,
		DutyAmount:    dutyResult.DutyAmount,
		Currency:      req.Currency,
		Status:        "pending",
	}, nil
}

// GenerateUBOReport queries shareholders marked as UBOs and formats a report.
func (s *Service) GenerateUBOReport(ctx context.Context, tenantID string) (*UBOReportResponse, *platform.AppError) {
	report, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*UBOReportResponse, error) {
		rows, err := tx.Query(ctx,
			`SELECT id, full_name, shareholder_type, nationality, ubo_percentage
			 FROM shareholders
			 WHERE org_id = $1 AND is_ubo = true
			 ORDER BY ubo_percentage DESC NULLS LAST`, tenantID,
		)
		if err != nil {
			return nil, fmt.Errorf("query UBO shareholders: %w", err)
		}
		defer rows.Close()

		var entries []UBOEntry
		for rows.Next() {
			var entry UBOEntry
			var encryptedName string
			var encryptedNationality *string

			if err := rows.Scan(
				&entry.ShareholderID, &encryptedName, &entry.ShareholderType,
				&encryptedNationality, &entry.UBOPercentage,
			); err != nil {
				return nil, fmt.Errorf("scan UBO entry: %w", err)
			}

			// Decrypt PII fields
			decryptedName, err := s.encryptor.Decrypt(encryptedName)
			if err != nil {
				return nil, fmt.Errorf("decrypt UBO name: %w", err)
			}
			entry.FullName = decryptedName

			entry.Nationality, err = s.encryptor.DecryptOptional(encryptedNationality)
			if err != nil {
				return nil, fmt.Errorf("decrypt UBO nationality: %w", err)
			}

			entries = append(entries, entry)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("iterate UBO entries: %w", err)
		}

		return &UBOReportResponse{
			OrgID:       tenantID,
			GeneratedAt: time.Now(),
			Entries:     entries,
			TotalUBOs:   len(entries),
		}, nil
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("compliance: generate UBO report failed")
		return nil, platform.ErrInternal
	}
	return report, nil
}

// DraftAnnualReturn gathers organisation, shareholder, and director data
// needed for an annual return filing with BRELA.
func (s *Service) DraftAnnualReturn(ctx context.Context, tenantID string) (*AnnualReturnData, *platform.AppError) {
	data, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*AnnualReturnData, error) {
		// Fetch organisation details
		var orgName string
		var brelaNumber *string
		var incDate *string
		var shareCapital *string
		var currency string

		err := tx.QueryRow(ctx,
			`SELECT name, brela_number, incorporation_date::TEXT, share_capital::TEXT, currency
			 FROM organizations WHERE id = $1`, tenantID,
		).Scan(&orgName, &brelaNumber, &incDate, &shareCapital, &currency)
		if err != nil {
			return nil, fmt.Errorf("fetch organisation for annual return: %w", err)
		}

		// Fetch active directors
		dirRows, err := tx.Query(ctx,
			`SELECT full_name, director_type, appointment_date::TEXT, status
			 FROM directors WHERE org_id = $1 AND status = 'active'
			 ORDER BY appointment_date ASC`, tenantID,
		)
		if err != nil {
			return nil, fmt.Errorf("fetch directors for annual return: %w", err)
		}
		defer dirRows.Close()

		var directors []DirectorEntry
		for dirRows.Next() {
			var d DirectorEntry
			var encryptedName string
			if err := dirRows.Scan(&encryptedName, &d.DirectorType, &d.AppointmentDate, &d.Status); err != nil {
				return nil, fmt.Errorf("scan director: %w", err)
			}
			decryptedName, err := s.encryptor.Decrypt(encryptedName)
			if err != nil {
				return nil, fmt.Errorf("decrypt director name: %w", err)
			}
			d.FullName = decryptedName
			directors = append(directors, d)
		}
		if err := dirRows.Err(); err != nil {
			return nil, fmt.Errorf("iterate directors: %w", err)
		}

		// Fetch shareholders
		shRows, err := tx.Query(ctx,
			`SELECT full_name, shareholder_type, is_ubo, ubo_percentage
			 FROM shareholders WHERE org_id = $1
			 ORDER BY created_at ASC`, tenantID,
		)
		if err != nil {
			return nil, fmt.Errorf("fetch shareholders for annual return: %w", err)
		}
		defer shRows.Close()

		var shareholders []ShareholderEntry
		for shRows.Next() {
			var sh ShareholderEntry
			var encryptedName string
			if err := shRows.Scan(&encryptedName, &sh.ShareholderType, &sh.IsUBO, &sh.UBOPercentage); err != nil {
				return nil, fmt.Errorf("scan shareholder: %w", err)
			}
			decryptedName, err := s.encryptor.Decrypt(encryptedName)
			if err != nil {
				return nil, fmt.Errorf("decrypt shareholder name: %w", err)
			}
			sh.FullName = decryptedName
			shareholders = append(shareholders, sh)
		}
		if err := shRows.Err(); err != nil {
			return nil, fmt.Errorf("iterate shareholders: %w", err)
		}

		return &AnnualReturnData{
			OrgName:           orgName,
			BRELANumber:       brelaNumber,
			IncorporationDate: incDate,
			ShareCapital:      shareCapital,
			Currency:          currency,
			Directors:         directors,
			Shareholders:      shareholders,
			GeneratedAt:       time.Now(),
		}, nil
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("compliance: draft annual return failed")
		return nil, platform.ErrInternal
	}
	return data, nil
}

// ExportDueDiligence gathers all compliance-relevant documents for an organisation
// into a list suitable for ZIP generation or review.
func (s *Service) ExportDueDiligence(ctx context.Context, tenantID string) (*DueDiligenceExport, *platform.AppError) {
	export, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*DueDiligenceExport, error) {
		rows, err := tx.Query(ctx,
			`SELECT id, document_type, title, file_path, mime_type, verified_by IS NOT NULL, created_at
			 FROM documents
			 WHERE org_id = $1
			 ORDER BY document_type ASC, created_at DESC`, tenantID,
		)
		if err != nil {
			return nil, fmt.Errorf("fetch documents for due diligence: %w", err)
		}
		defer rows.Close()

		var docs []DueDiligenceDocument
		for rows.Next() {
			var d DueDiligenceDocument
			if err := rows.Scan(
				&d.DocumentID, &d.DocumentType, &d.Title,
				&d.FilePath, &d.MimeType, &d.IsVerified, &d.CreatedAt,
			); err != nil {
				return nil, fmt.Errorf("scan due diligence document: %w", err)
			}
			docs = append(docs, d)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("iterate due diligence documents: %w", err)
		}

		return &DueDiligenceExport{
			OrgID:       tenantID,
			GeneratedAt: time.Now(),
			Documents:   docs,
		}, nil
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("compliance: export due diligence failed")
		return nil, platform.ErrInternal
	}
	return export, nil
}
