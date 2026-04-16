package admin

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/mastercap/backend/internal/platform"
)

// OnboardingRepository provides database operations for the onboarding pipeline.
type OnboardingRepository struct{}

// NewOnboardingRepository creates a new OnboardingRepository.
func NewOnboardingRepository() *OnboardingRepository {
	return &OnboardingRepository{}
}

// ListCases returns all onboarding cases with org name and assigned user name.
func (r *OnboardingRepository) ListCases(ctx context.Context, tx pgx.Tx) ([]OnboardingCase, error) {
	rows, err := tx.Query(ctx,
		`SELECT oc.id, oc.org_id, o.name AS org_name, oc.stage,
		        oc.assigned_to, u.full_name AS assigned_name, oc.notes,
		        oc.created_at, oc.updated_at
		 FROM onboarding_cases oc
		 JOIN organizations o ON o.id = oc.org_id
		 LEFT JOIN users u ON u.id = oc.assigned_to
		 ORDER BY oc.updated_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list onboarding cases: %w", err)
	}
	defer rows.Close()

	var cases []OnboardingCase
	for rows.Next() {
		var c OnboardingCase
		if err := rows.Scan(
			&c.ID, &c.OrgID, &c.OrgName, &c.Stage,
			&c.AssignedTo, &c.AssignedName, &c.Notes,
			&c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan onboarding case: %w", err)
		}
		cases = append(cases, c)
	}

	if cases == nil {
		cases = []OnboardingCase{}
	}

	return cases, rows.Err()
}

// ListCasesByStage returns onboarding cases filtered by pipeline stage.
func (r *OnboardingRepository) ListCasesByStage(ctx context.Context, tx pgx.Tx, stage string) ([]OnboardingCase, error) {
	rows, err := tx.Query(ctx,
		`SELECT oc.id, oc.org_id, o.name AS org_name, oc.stage,
		        oc.assigned_to, u.full_name AS assigned_name, oc.notes,
		        oc.created_at, oc.updated_at
		 FROM onboarding_cases oc
		 JOIN organizations o ON o.id = oc.org_id
		 LEFT JOIN users u ON u.id = oc.assigned_to
		 WHERE oc.stage = $1
		 ORDER BY oc.updated_at DESC`, stage)
	if err != nil {
		return nil, fmt.Errorf("list cases by stage %q: %w", stage, err)
	}
	defer rows.Close()

	var cases []OnboardingCase
	for rows.Next() {
		var c OnboardingCase
		if err := rows.Scan(
			&c.ID, &c.OrgID, &c.OrgName, &c.Stage,
			&c.AssignedTo, &c.AssignedName, &c.Notes,
			&c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan onboarding case: %w", err)
		}
		cases = append(cases, c)
	}

	if cases == nil {
		cases = []OnboardingCase{}
	}

	return cases, rows.Err()
}

// GetCase returns a single onboarding case by ID.
func (r *OnboardingRepository) GetCase(ctx context.Context, tx pgx.Tx, caseID string) (*OnboardingCase, error) {
	var c OnboardingCase
	err := tx.QueryRow(ctx,
		`SELECT oc.id, oc.org_id, o.name AS org_name, oc.stage,
		        oc.assigned_to, u.full_name AS assigned_name, oc.notes,
		        oc.created_at, oc.updated_at
		 FROM onboarding_cases oc
		 JOIN organizations o ON o.id = oc.org_id
		 LEFT JOIN users u ON u.id = oc.assigned_to
		 WHERE oc.id = $1`, caseID,
	).Scan(
		&c.ID, &c.OrgID, &c.OrgName, &c.Stage,
		&c.AssignedTo, &c.AssignedName, &c.Notes,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("onboarding case %s not found", caseID)
		}
		return nil, fmt.Errorf("get onboarding case: %w", err)
	}
	return &c, nil
}

// CreateCase creates a new onboarding case for the given org, starting at "collection".
func (r *OnboardingRepository) CreateCase(ctx context.Context, tx pgx.Tx, orgID string) (*OnboardingCase, error) {
	var c OnboardingCase
	err := tx.QueryRow(ctx,
		`INSERT INTO onboarding_cases (org_id, stage)
		 VALUES ($1, $2)
		 RETURNING id, org_id, stage, assigned_to, notes, created_at, updated_at`,
		orgID, StageCollection,
	).Scan(&c.ID, &c.OrgID, &c.Stage, &c.AssignedTo, &c.Notes, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create onboarding case: %w", err)
	}

	// Fetch org name separately.
	err = tx.QueryRow(ctx, `SELECT name FROM organizations WHERE id = $1`, orgID).Scan(&c.OrgName)
	if err != nil {
		return nil, fmt.Errorf("fetch org name: %w", err)
	}

	return &c, nil
}

// UpdateStage moves an onboarding case to a new stage and writes an audit log entry.
func (r *OnboardingRepository) UpdateStage(ctx context.Context, tx pgx.Tx, caseID, stage, userID string) (*OnboardingCase, error) {
	// Fetch old stage for audit.
	var oldStage string
	err := tx.QueryRow(ctx, `SELECT stage FROM onboarding_cases WHERE id = $1`, caseID).Scan(&oldStage)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("onboarding case %s not found", caseID)
		}
		return nil, fmt.Errorf("fetch old stage: %w", err)
	}

	// Update the stage.
	tag, err := tx.Exec(ctx,
		`UPDATE onboarding_cases SET stage = $1, updated_at = NOW() WHERE id = $2`,
		stage, caseID)
	if err != nil {
		return nil, fmt.Errorf("update stage: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, fmt.Errorf("onboarding case %s not found", caseID)
	}

	// Write audit log.
	platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
		UserID:     userID,
		Action:     "update",
		EntityType: "onboarding_case",
		EntityID:   caseID,
		OldValues:  map[string]string{"stage": oldStage},
		NewValues:  map[string]string{"stage": stage},
	})

	// Return updated case.
	return r.GetCase(ctx, tx, caseID)
}

// AssignCase assigns an onboarding case to an internal user.
func (r *OnboardingRepository) AssignCase(ctx context.Context, tx pgx.Tx, caseID, userID string) (*OnboardingCase, error) {
	tag, err := tx.Exec(ctx,
		`UPDATE onboarding_cases SET assigned_to = $1, updated_at = NOW() WHERE id = $2`,
		userID, caseID)
	if err != nil {
		return nil, fmt.Errorf("assign case: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, fmt.Errorf("onboarding case %s not found", caseID)
	}

	return r.GetCase(ctx, tx, caseID)
}
