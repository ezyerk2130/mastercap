package equity

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"

	"github.com/mastercap/backend/config"
	"github.com/mastercap/backend/internal/crypto"
	"github.com/mastercap/backend/internal/platform"
)

type Service struct {
	repo      *Repository
	pool      *pgxpool.Pool
	cfg       *config.Config
	encryptor *crypto.Encryptor
}

func NewService(pool *pgxpool.Pool, cfg *config.Config) *Service {
	enc, err := crypto.NewEncryptor(cfg.EncryptionKey)
	if err != nil {
		log.Fatal().Err(err).Msg("equity: failed to create encryptor")
	}

	return &Service{
		repo:      NewRepository(pool, enc),
		pool:      pool,
		cfg:       cfg,
		encryptor: enc,
	}
}

// ListShareClasses returns all share classes for the tenant.
func (s *Service) ListShareClasses(ctx context.Context, tenantID string) ([]ShareClass, *platform.AppError) {
	classes, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) ([]ShareClass, error) {
		return s.repo.ListShareClasses(ctx, tx, tenantID)
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("equity: list share classes failed")
		return nil, platform.ErrInternal
	}
	return classes, nil
}

// CreateShareClass creates a new share class for the tenant.
func (s *Service) CreateShareClass(ctx context.Context, tenantID, userID string, req CreateShareClassRequest) (*ShareClass, *platform.AppError) {
	sc, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*ShareClass, error) {
		sc, err := s.repo.CreateShareClass(ctx, tx, tenantID, req)
		if err != nil {
			return nil, err
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      tenantID,
			UserID:     userID,
			Action:     "create",
			EntityType: "share_class",
			EntityID:   sc.ID.String(),
			NewValues:  req,
		})

		return sc, nil
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("equity: create share class failed")
		return nil, platform.ErrInternal
	}
	return sc, nil
}

// ListShareholders returns a paginated list of shareholders for the tenant.
func (s *Service) ListShareholders(ctx context.Context, tenantID string, page platform.Pagination) ([]Shareholder, int, *platform.AppError) {
	type result struct {
		shareholders []Shareholder
		total        int
	}

	r, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (result, error) {
		shareholders, err := s.repo.ListShareholders(ctx, tx, tenantID, page.PerPage, page.Offset())
		if err != nil {
			return result{}, err
		}
		total, err := s.repo.CountShareholders(ctx, tx, tenantID)
		if err != nil {
			return result{}, err
		}
		return result{shareholders: shareholders, total: total}, nil
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("equity: list shareholders failed")
		return nil, 0, platform.ErrInternal
	}
	return r.shareholders, r.total, nil
}

// CreateShareholder creates a new shareholder with encrypted PII.
func (s *Service) CreateShareholder(ctx context.Context, tenantID, userID string, req CreateShareholderRequest) (*Shareholder, *platform.AppError) {
	sh, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*Shareholder, error) {
		sh, err := s.repo.CreateShareholder(ctx, tx, tenantID, req)
		if err != nil {
			return nil, err
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      tenantID,
			UserID:     userID,
			Action:     "create",
			EntityType: "shareholder",
			EntityID:   sh.ID.String(),
			NewValues: map[string]interface{}{
				"shareholder_type": req.ShareholderType,
				"is_ubo":          req.IsUBO,
			},
		})

		return sh, nil
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("equity: create shareholder failed")
		return nil, platform.ErrInternal
	}
	return sh, nil
}

// IssueShares creates an "issue" share transaction. The resolution_id is enforced as mandatory.
func (s *Service) IssueShares(ctx context.Context, tenantID, userID string, req IssueSharesRequest) (*ShareTransaction, *platform.AppError) {
	// Parse and validate quantity
	quantity, err := strconv.ParseInt(req.Quantity, 10, 64)
	if err != nil || quantity <= 0 {
		return nil, platform.NewValidationError("quantity must be a positive integer")
	}

	shareClassID, err := uuid.Parse(req.ShareClassID)
	if err != nil {
		return nil, platform.NewValidationError("invalid share_class_id")
	}
	toShareholderID, err := uuid.Parse(req.ToShareholderID)
	if err != nil {
		return nil, platform.NewValidationError("invalid to_shareholder_id")
	}
	resolutionID, err := uuid.Parse(req.ResolutionID)
	if err != nil {
		return nil, platform.NewValidationError("invalid resolution_id")
	}

	createdBy, _ := uuid.Parse(userID)

	txn, txErr := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*ShareTransaction, error) {
		// Validate resolution exists
		var exists bool
		err := tx.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM resolutions WHERE id = $1 AND org_id = $2)`,
			resolutionID, tenantID,
		).Scan(&exists)
		if err != nil {
			return nil, fmt.Errorf("check resolution: %w", err)
		}
		if !exists {
			return nil, fmt.Errorf("%w: resolution %s", ErrResolutionNotFound, resolutionID)
		}

		// Validate shareholder exists
		_, err = s.repo.GetShareholder(ctx, tx, toShareholderID.String())
		if err != nil {
			if errors.Is(err, ErrShareholderNotFound) {
				return nil, err
			}
			return nil, fmt.Errorf("validate shareholder: %w", err)
		}

		st := ShareTransaction{
			TransactionType: "issue",
			ShareClassID:    shareClassID,
			ToShareholderID: &toShareholderID,
			Quantity:        req.Quantity,
			PricePerShare:   req.PricePerShare,
			Currency:        req.Currency,
			ExchangeRate:    req.ExchangeRate,
			TransactionDate: req.TransactionDate,
			ResolutionID:    &resolutionID,
			Notes:           req.Notes,
			CreatedBy:       &createdBy,
		}

		result, err := s.repo.CreateShareTransaction(ctx, tx, tenantID, st)
		if err != nil {
			return nil, err
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      tenantID,
			UserID:     userID,
			Action:     "create",
			EntityType: "share_transaction",
			EntityID:   result.ID.String(),
			NewValues: map[string]interface{}{
				"type":            "issue",
				"share_class_id":  req.ShareClassID,
				"to_shareholder":  req.ToShareholderID,
				"quantity":        req.Quantity,
				"resolution_id":   req.ResolutionID,
			},
		})

		return result, nil
	})

	if txErr != nil {
		if errors.Is(txErr, ErrShareholderNotFound) {
			return nil, platform.NewNotFoundError("shareholder")
		}
		if errors.Is(txErr, ErrResolutionNotFound) {
			return nil, platform.NewNotFoundError("resolution")
		}
		log.Error().Err(txErr).Str("tenant_id", tenantID).Msg("equity: issue shares failed")
		return nil, platform.ErrInternal
	}
	return txn, nil
}

// TransferShares creates a "transfer" share transaction after validating the sender has sufficient shares.
func (s *Service) TransferShares(ctx context.Context, tenantID, userID string, req TransferSharesRequest) (*ShareTransaction, *platform.AppError) {
	quantity, err := strconv.ParseInt(req.Quantity, 10, 64)
	if err != nil || quantity <= 0 {
		return nil, platform.NewValidationError("quantity must be a positive integer")
	}

	shareClassID, err := uuid.Parse(req.ShareClassID)
	if err != nil {
		return nil, platform.NewValidationError("invalid share_class_id")
	}
	fromShareholderID, err := uuid.Parse(req.FromShareholderID)
	if err != nil {
		return nil, platform.NewValidationError("invalid from_shareholder_id")
	}
	toShareholderID, err := uuid.Parse(req.ToShareholderID)
	if err != nil {
		return nil, platform.NewValidationError("invalid to_shareholder_id")
	}
	resolutionID, err := uuid.Parse(req.ResolutionID)
	if err != nil {
		return nil, platform.NewValidationError("invalid resolution_id")
	}

	if fromShareholderID == toShareholderID {
		return nil, platform.NewValidationError("from_shareholder_id and to_shareholder_id must be different")
	}

	createdBy, _ := uuid.Parse(userID)

	txn, txErr := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*ShareTransaction, error) {
		// Validate resolution exists
		var exists bool
		err := tx.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM resolutions WHERE id = $1 AND org_id = $2)`,
			resolutionID, tenantID,
		).Scan(&exists)
		if err != nil {
			return nil, fmt.Errorf("check resolution: %w", err)
		}
		if !exists {
			return nil, fmt.Errorf("%w: resolution %s", ErrResolutionNotFound, resolutionID)
		}

		// Validate sender has enough shares
		holding, err := s.repo.GetShareholderHolding(ctx, tx, tenantID, fromShareholderID, shareClassID)
		if err != nil {
			return nil, fmt.Errorf("check sender holding: %w", err)
		}
		if holding < quantity {
			return nil, ErrInsufficientShares
		}

		st := ShareTransaction{
			TransactionType:   "transfer",
			ShareClassID:      shareClassID,
			FromShareholderID: &fromShareholderID,
			ToShareholderID:   &toShareholderID,
			Quantity:          req.Quantity,
			PricePerShare:     req.PricePerShare,
			Currency:          req.Currency,
			ExchangeRate:      req.ExchangeRate,
			TransactionDate:   req.TransactionDate,
			ResolutionID:      &resolutionID,
			Notes:             req.Notes,
			CreatedBy:         &createdBy,
		}

		result, err := s.repo.CreateShareTransaction(ctx, tx, tenantID, st)
		if err != nil {
			return nil, err
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      tenantID,
			UserID:     userID,
			Action:     "create",
			EntityType: "share_transaction",
			EntityID:   result.ID.String(),
			NewValues: map[string]interface{}{
				"type":              "transfer",
				"share_class_id":    req.ShareClassID,
				"from_shareholder":  req.FromShareholderID,
				"to_shareholder":    req.ToShareholderID,
				"quantity":          req.Quantity,
				"resolution_id":     req.ResolutionID,
			},
		})

		return result, nil
	})

	if txErr != nil {
		if errors.Is(txErr, ErrInsufficientShares) {
			return nil, platform.NewValidationError("sender does not hold enough shares for this transfer")
		}
		if errors.Is(txErr, ErrResolutionNotFound) {
			return nil, platform.NewNotFoundError("resolution")
		}
		log.Error().Err(txErr).Str("tenant_id", tenantID).Msg("equity: transfer shares failed")
		return nil, platform.ErrInternal
	}
	return txn, nil
}

// GetCapTable derives the current cap table from the transaction ledger and enriches with ownership percentages.
func (s *Service) GetCapTable(ctx context.Context, tenantID string) (*CapTableResponse, *platform.AppError) {
	resp, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*CapTableResponse, error) {
		entries, err := s.repo.GetCapTable(ctx, tx, tenantID)
		if err != nil {
			return nil, err
		}

		// Calculate total shares across all entries for percentage computation
		totalShares := new(big.Float)
		for _, e := range entries {
			shares, _, err := new(big.Float).Parse(e.TotalShares, 10)
			if err != nil {
				return nil, fmt.Errorf("parse total shares for percentage: %w", err)
			}
			totalShares.Add(totalShares, shares)
		}

		// Enrich each entry with ownership percentage
		for i := range entries {
			if totalShares.Sign() == 0 {
				entries[i].Percentage = "0.00"
				continue
			}
			shares, _, err := new(big.Float).Parse(entries[i].TotalShares, 10)
			if err != nil {
				return nil, fmt.Errorf("parse shares for percentage: %w", err)
			}
			pct := new(big.Float).Quo(shares, totalShares)
			pct.Mul(pct, new(big.Float).SetFloat64(100))
			entries[i].Percentage = pct.Text('f', 2)
		}

		return &CapTableResponse{
			Entries:     entries,
			TotalShares: totalShares.Text('f', 0),
		}, nil
	})

	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("equity: get cap table failed")
		return nil, platform.ErrInternal
	}
	return resp, nil
}

// GetCapTableHistory returns paginated share transaction history.
func (s *Service) GetCapTableHistory(ctx context.Context, tenantID string, page platform.Pagination) ([]ShareTransaction, int, *platform.AppError) {
	type result struct {
		transactions []ShareTransaction
		total        int
	}

	r, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (result, error) {
		txns, err := s.repo.GetCapTableHistory(ctx, tx, tenantID, page.PerPage, page.Offset())
		if err != nil {
			return result{}, err
		}
		total, err := s.repo.CountShareTransactions(ctx, tx, tenantID)
		if err != nil {
			return result{}, err
		}
		return result{transactions: txns, total: total}, nil
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("equity: get cap table history failed")
		return nil, 0, platform.ErrInternal
	}
	return r.transactions, r.total, nil
}

// ErrResolutionNotFound is returned when a resolution referenced by a share transaction does not exist.
var ErrResolutionNotFound = errors.New("resolution not found")

// --- ESOP service methods ---

// ListESOPGrants returns a paginated list of ESOP grants for the tenant.
func (s *Service) ListESOPGrants(ctx context.Context, tenantID string, page platform.Pagination) ([]ESOPGrant, int, *platform.AppError) {
	type result struct {
		grants []ESOPGrant
		total  int
	}

	r, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (result, error) {
		grants, err := s.repo.ListESOPGrants(ctx, tx, tenantID, page.PerPage, page.Offset())
		if err != nil {
			return result{}, err
		}
		total, err := s.repo.CountESOPGrants(ctx, tx, tenantID)
		if err != nil {
			return result{}, err
		}
		return result{grants: grants, total: total}, nil
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("equity: list esop grants failed")
		return nil, 0, platform.ErrInternal
	}
	return r.grants, r.total, nil
}

// CreateESOPGrant creates a new ESOP grant with audit logging.
func (s *Service) CreateESOPGrant(ctx context.Context, tenantID, userID string, req CreateESOPGrantRequest) (*ESOPGrant, *platform.AppError) {
	// Validate total_options is a positive integer.
	totalOpts, err := strconv.ParseInt(req.TotalOptions, 10, 64)
	if err != nil || totalOpts <= 0 {
		return nil, platform.NewValidationError("total_options must be a positive integer")
	}

	// Validate grant_date format.
	if _, err := time.Parse("2006-01-02", req.GrantDate); err != nil {
		return nil, platform.NewValidationError("grant_date must be in YYYY-MM-DD format")
	}

	// Validate expiry_date format if provided.
	if req.ExpiryDate != nil {
		if _, err := time.Parse("2006-01-02", *req.ExpiryDate); err != nil {
			return nil, platform.NewValidationError("expiry_date must be in YYYY-MM-DD format")
		}
	}

	// Validate vesting_months >= cliff_months.
	if req.CliffMonths > req.VestingMonths {
		return nil, platform.NewValidationError("cliff_months cannot exceed vesting_months")
	}

	grant, txErr := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*ESOPGrant, error) {
		// Validate share class exists.
		var scExists bool
		err := tx.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM share_classes WHERE id = $1 AND org_id = $2)`,
			req.ShareClassID, tenantID,
		).Scan(&scExists)
		if err != nil {
			return nil, fmt.Errorf("check share class: %w", err)
		}
		if !scExists {
			return nil, ErrShareClassNotFound
		}

		g, err := s.repo.CreateESOPGrant(ctx, tx, tenantID, req)
		if err != nil {
			return nil, err
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      tenantID,
			UserID:     userID,
			Action:     "create",
			EntityType: "esop_grant",
			EntityID:   g.ID.String(),
			NewValues: map[string]interface{}{
				"employee_id":    req.EmployeeID,
				"share_class_id": req.ShareClassID,
				"total_options":  req.TotalOptions,
				"cliff_months":   req.CliffMonths,
				"vesting_months": req.VestingMonths,
			},
		})

		return g, nil
	})

	if txErr != nil {
		if errors.Is(txErr, ErrShareClassNotFound) {
			return nil, platform.NewNotFoundError("share class")
		}
		log.Error().Err(txErr).Str("tenant_id", tenantID).Msg("equity: create esop grant failed")
		return nil, platform.ErrInternal
	}
	return grant, nil
}

// GetVestingSchedule fetches an ESOP grant and computes its vesting schedule as of now.
func (s *Service) GetVestingSchedule(ctx context.Context, tenantID, grantID string) (*VestingSchedule, *platform.AppError) {
	if _, err := uuid.Parse(grantID); err != nil {
		return nil, platform.NewValidationError("invalid grant ID")
	}

	schedule, txErr := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*VestingSchedule, error) {
		grant, err := s.repo.GetESOPGrant(ctx, tx, grantID)
		if err != nil {
			return nil, err
		}

		vs := CalculateVesting(*grant, time.Now().UTC())
		return &vs, nil
	})

	if txErr != nil {
		if errors.Is(txErr, ErrESOPGrantNotFound) {
			return nil, platform.NewNotFoundError("esop grant")
		}
		log.Error().Err(txErr).Str("tenant_id", tenantID).Str("grant_id", grantID).Msg("equity: get vesting schedule failed")
		return nil, platform.ErrInternal
	}
	return schedule, nil
}
