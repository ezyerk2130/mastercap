package governance

import (
	"context"
	"errors"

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
		log.Fatal().Err(err).Msg("governance: failed to create encryptor")
	}

	return &Service{
		repo:      NewRepository(pool, enc),
		pool:      pool,
		cfg:       cfg,
		encryptor: enc,
	}
}

// --- Directors ---

// ListDirectors returns all directors for the tenant.
func (s *Service) ListDirectors(ctx context.Context, tenantID string, activeOnly bool) ([]Director, *platform.AppError) {
	directors, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) ([]Director, error) {
		return s.repo.ListDirectors(ctx, tx, tenantID, activeOnly)
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("governance: list directors failed")
		return nil, platform.ErrInternal
	}
	return directors, nil
}

// CreateDirector creates a new director with encrypted PII and writes an audit log.
func (s *Service) CreateDirector(ctx context.Context, tenantID, userID string, req CreateDirectorRequest) (*Director, *platform.AppError) {
	d, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*Director, error) {
		d, err := s.repo.CreateDirector(ctx, tx, tenantID, req)
		if err != nil {
			return nil, err
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      tenantID,
			UserID:     userID,
			Action:     "create",
			EntityType: "director",
			EntityID:   d.ID.String(),
			NewValues: map[string]interface{}{
				"director_type":    req.DirectorType,
				"appointment_date": req.AppointmentDate,
			},
		})

		return d, nil
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("governance: create director failed")
		return nil, platform.ErrInternal
	}
	return d, nil
}

// ResignDirector marks a director as resigned and writes an audit log.
func (s *Service) ResignDirector(ctx context.Context, tenantID, userID, directorID string, req ResignDirectorRequest) *platform.AppError {
	err := platform.WithTx(ctx, s.pool, tenantID, func(tx pgx.Tx) error {
		if err := s.repo.ResignDirector(ctx, tx, directorID, req.ResignationDate); err != nil {
			return err
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      tenantID,
			UserID:     userID,
			Action:     "update",
			EntityType: "director",
			EntityID:   directorID,
			NewValues: map[string]interface{}{
				"status":           "resigned",
				"resignation_date": req.ResignationDate,
			},
		})

		return nil
	})
	if err != nil {
		if errors.Is(err, ErrDirectorNotFound) {
			return platform.NewNotFoundError("director")
		}
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("governance: resign director failed")
		return platform.ErrInternal
	}
	return nil
}

// --- Committees ---

// ListCommittees returns all committees for the tenant.
func (s *Service) ListCommittees(ctx context.Context, tenantID string) ([]Committee, *platform.AppError) {
	committees, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) ([]Committee, error) {
		return s.repo.ListCommittees(ctx, tx, tenantID)
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("governance: list committees failed")
		return nil, platform.ErrInternal
	}
	return committees, nil
}

// CreateCommittee creates a new committee and writes an audit log.
func (s *Service) CreateCommittee(ctx context.Context, tenantID, userID string, req CreateCommitteeRequest) (*Committee, *platform.AppError) {
	cm, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*Committee, error) {
		cm, err := s.repo.CreateCommittee(ctx, tx, tenantID, req)
		if err != nil {
			return nil, err
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      tenantID,
			UserID:     userID,
			Action:     "create",
			EntityType: "committee",
			EntityID:   cm.ID.String(),
			NewValues:  req,
		})

		return cm, nil
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("governance: create committee failed")
		return nil, platform.ErrInternal
	}
	return cm, nil
}

// AddCommitteeMember adds a director to a committee and writes an audit log.
func (s *Service) AddCommitteeMember(ctx context.Context, tenantID, userID, committeeID string, req AddCommitteeMemberRequest) (*CommitteeMember, *platform.AppError) {
	m, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*CommitteeMember, error) {
		m, err := s.repo.AddCommitteeMember(ctx, tx, committeeID, req)
		if err != nil {
			return nil, err
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      tenantID,
			UserID:     userID,
			Action:     "create",
			EntityType: "committee_member",
			EntityID:   m.ID.String(),
			NewValues: map[string]interface{}{
				"committee_id": committeeID,
				"director_id":  req.DirectorID,
				"role":         req.Role,
			},
		})

		return m, nil
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("governance: add committee member failed")
		return nil, platform.ErrInternal
	}
	return m, nil
}

// ListCommitteeMembers returns all active members of a committee.
func (s *Service) ListCommitteeMembers(ctx context.Context, tenantID, committeeID string) ([]CommitteeMember, *platform.AppError) {
	members, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) ([]CommitteeMember, error) {
		return s.repo.ListCommitteeMembers(ctx, tx, committeeID)
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("governance: list committee members failed")
		return nil, platform.ErrInternal
	}
	return members, nil
}

// --- Resolutions ---

// ListResolutions returns paginated resolutions for the tenant.
func (s *Service) ListResolutions(ctx context.Context, tenantID string, page platform.Pagination) ([]Resolution, int, *platform.AppError) {
	type result struct {
		resolutions []Resolution
		total       int
	}

	r, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (result, error) {
		resolutions, err := s.repo.ListResolutions(ctx, tx, tenantID, page.PerPage, page.Offset())
		if err != nil {
			return result{}, err
		}
		total, err := s.repo.CountResolutions(ctx, tx, tenantID)
		if err != nil {
			return result{}, err
		}
		return result{resolutions: resolutions, total: total}, nil
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("governance: list resolutions failed")
		return nil, 0, platform.ErrInternal
	}
	return r.resolutions, r.total, nil
}

// CreateResolution creates a new resolution in draft status and writes an audit log.
func (s *Service) CreateResolution(ctx context.Context, tenantID, userID string, req CreateResolutionRequest) (*Resolution, *platform.AppError) {
	proposedBy, _ := uuid.Parse(userID)

	res, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*Resolution, error) {
		res, err := s.repo.CreateResolution(ctx, tx, tenantID, &proposedBy, req)
		if err != nil {
			return nil, err
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      tenantID,
			UserID:     userID,
			Action:     "create",
			EntityType: "resolution",
			EntityID:   res.ID.String(),
			NewValues:  req,
		})

		return res, nil
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("governance: create resolution failed")
		return nil, platform.ErrInternal
	}
	return res, nil
}

// UpdateResolutionStatus transitions a resolution to a new status and writes an audit log.
func (s *Service) UpdateResolutionStatus(ctx context.Context, tenantID, userID, resolutionID string, req UpdateResolutionStatusRequest) (*Resolution, *platform.AppError) {
	res, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*Resolution, error) {
		// Fetch current state for audit old_values
		old, err := s.repo.GetResolution(ctx, tx, resolutionID)
		if err != nil {
			return nil, err
		}

		updated, err := s.repo.UpdateResolutionStatus(ctx, tx, resolutionID, req.Status)
		if err != nil {
			return nil, err
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      tenantID,
			UserID:     userID,
			Action:     "update",
			EntityType: "resolution",
			EntityID:   resolutionID,
			OldValues:  map[string]interface{}{"status": old.Status},
			NewValues:  map[string]interface{}{"status": req.Status},
		})

		return updated, nil
	})
	if err != nil {
		if errors.Is(err, ErrResolutionNotFound) {
			return nil, platform.NewNotFoundError("resolution")
		}
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("governance: update resolution status failed")
		return nil, platform.ErrInternal
	}
	return res, nil
}

// --- Governance Tree ---

// GetGovernanceTree returns the full hierarchical governance structure for the tenant.
func (s *Service) GetGovernanceTree(ctx context.Context, tenantID string) (*GovernanceTree, *platform.AppError) {
	tree, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*GovernanceTree, error) {
		return s.repo.GetGovernanceTree(ctx, tx, tenantID)
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("governance: get governance tree failed")
		return nil, platform.ErrInternal
	}
	return tree, nil
}
