package equity

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

var ErrESOPGrantNotFound = errors.New("esop grant not found")

// ListESOPGrants returns a paginated list of ESOP grants for the organisation.
func (r *Repository) ListESOPGrants(ctx context.Context, tx pgx.Tx, orgID string, limit, offset int) ([]ESOPGrant, error) {
	rows, err := tx.Query(ctx,
		`SELECT id, org_id, employee_id, share_class_id, total_options, exercise_price,
		        currency, grant_date, cliff_months, vesting_months, expiry_date, status, created_at
		 FROM esop_grants
		 WHERE org_id = $1
		 ORDER BY created_at DESC
		 LIMIT $2 OFFSET $3`, orgID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list esop grants: %w", err)
	}
	defer rows.Close()

	var grants []ESOPGrant
	for rows.Next() {
		var g ESOPGrant
		if err := rows.Scan(
			&g.ID, &g.OrgID, &g.EmployeeID, &g.ShareClassID,
			&g.TotalOptions, &g.ExercisePrice, &g.Currency,
			&g.GrantDate, &g.CliffMonths, &g.VestingMonths,
			&g.ExpiryDate, &g.Status, &g.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan esop grant: %w", err)
		}
		grants = append(grants, g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate esop grants: %w", err)
	}

	return grants, nil
}

// ListESOPGrantsByEmployee returns all ESOP grants for a specific employee.
func (r *Repository) ListESOPGrantsByEmployee(ctx context.Context, tx pgx.Tx, employeeID string) ([]ESOPGrant, error) {
	rows, err := tx.Query(ctx,
		`SELECT id, org_id, employee_id, share_class_id, total_options, exercise_price,
		        currency, grant_date, cliff_months, vesting_months, expiry_date, status, created_at
		 FROM esop_grants
		 WHERE employee_id = $1
		 ORDER BY grant_date DESC`, employeeID)
	if err != nil {
		return nil, fmt.Errorf("list esop grants by employee: %w", err)
	}
	defer rows.Close()

	var grants []ESOPGrant
	for rows.Next() {
		var g ESOPGrant
		if err := rows.Scan(
			&g.ID, &g.OrgID, &g.EmployeeID, &g.ShareClassID,
			&g.TotalOptions, &g.ExercisePrice, &g.Currency,
			&g.GrantDate, &g.CliffMonths, &g.VestingMonths,
			&g.ExpiryDate, &g.Status, &g.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan esop grant by employee: %w", err)
		}
		grants = append(grants, g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate esop grants by employee: %w", err)
	}

	return grants, nil
}

// CountESOPGrants returns the total number of ESOP grants for an organisation.
func (r *Repository) CountESOPGrants(ctx context.Context, tx pgx.Tx, orgID string) (int, error) {
	var count int
	err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM esop_grants WHERE org_id = $1`, orgID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count esop grants: %w", err)
	}
	return count, nil
}

// GetESOPGrant returns a single ESOP grant by ID.
func (r *Repository) GetESOPGrant(ctx context.Context, tx pgx.Tx, grantID string) (*ESOPGrant, error) {
	var g ESOPGrant
	err := tx.QueryRow(ctx,
		`SELECT id, org_id, employee_id, share_class_id, total_options, exercise_price,
		        currency, grant_date, cliff_months, vesting_months, expiry_date, status, created_at
		 FROM esop_grants
		 WHERE id = $1`, grantID,
	).Scan(
		&g.ID, &g.OrgID, &g.EmployeeID, &g.ShareClassID,
		&g.TotalOptions, &g.ExercisePrice, &g.Currency,
		&g.GrantDate, &g.CliffMonths, &g.VestingMonths,
		&g.ExpiryDate, &g.Status, &g.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrESOPGrantNotFound
		}
		return nil, fmt.Errorf("get esop grant: %w", err)
	}
	return &g, nil
}

// CreateESOPGrant inserts a new ESOP grant and returns it.
func (r *Repository) CreateESOPGrant(ctx context.Context, tx pgx.Tx, orgID string, req CreateESOPGrantRequest) (*ESOPGrant, error) {
	var g ESOPGrant
	err := tx.QueryRow(ctx,
		`INSERT INTO esop_grants
			(org_id, employee_id, share_class_id, total_options, exercise_price,
			 currency, grant_date, cliff_months, vesting_months, expiry_date, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'active')
		 RETURNING id, org_id, employee_id, share_class_id, total_options, exercise_price,
		           currency, grant_date, cliff_months, vesting_months, expiry_date, status, created_at`,
		orgID, req.EmployeeID, req.ShareClassID, req.TotalOptions, req.ExercisePrice,
		req.Currency, req.GrantDate, req.CliffMonths, req.VestingMonths, req.ExpiryDate,
	).Scan(
		&g.ID, &g.OrgID, &g.EmployeeID, &g.ShareClassID,
		&g.TotalOptions, &g.ExercisePrice, &g.Currency,
		&g.GrantDate, &g.CliffMonths, &g.VestingMonths,
		&g.ExpiryDate, &g.Status, &g.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create esop grant: %w", err)
	}
	return &g, nil
}

// UpdateESOPGrantStatus updates the status of an ESOP grant.
func (r *Repository) UpdateESOPGrantStatus(ctx context.Context, tx pgx.Tx, grantID string, status string) error {
	tag, err := tx.Exec(ctx,
		`UPDATE esop_grants SET status = $2 WHERE id = $1`, grantID, status,
	)
	if err != nil {
		return fmt.Errorf("update esop grant status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrESOPGrantNotFound
	}
	return nil
}
