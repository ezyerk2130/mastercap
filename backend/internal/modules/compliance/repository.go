package compliance

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrComplianceItemNotFound = errors.New("compliance item not found")
)

// Repository handles all database operations for the compliance module.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates a new compliance repository.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// complianceItemColumns is the standard SELECT column list.
const complianceItemColumns = `id, org_id, item_type, due_date, status, last_alert_sent, created_at`

// ListComplianceItems returns all compliance items for an organisation.
func (r *Repository) ListComplianceItems(ctx context.Context, tx pgx.Tx, orgID string) ([]ComplianceItem, error) {
	rows, err := tx.Query(ctx,
		fmt.Sprintf(`SELECT %s FROM compliance_items WHERE org_id = $1 ORDER BY due_date ASC`, complianceItemColumns),
		orgID,
	)
	if err != nil {
		return nil, fmt.Errorf("list compliance items: %w", err)
	}
	defer rows.Close()

	return scanComplianceItems(rows)
}

// ListComplianceItemsByStatus returns compliance items filtered by status.
func (r *Repository) ListComplianceItemsByStatus(ctx context.Context, tx pgx.Tx, orgID, status string) ([]ComplianceItem, error) {
	rows, err := tx.Query(ctx,
		fmt.Sprintf(`SELECT %s FROM compliance_items WHERE org_id = $1 AND status = $2 ORDER BY due_date ASC`, complianceItemColumns),
		orgID, status,
	)
	if err != nil {
		return nil, fmt.Errorf("list compliance items by status: %w", err)
	}
	defer rows.Close()

	return scanComplianceItems(rows)
}

// GetComplianceItem returns a single compliance item by ID.
func (r *Repository) GetComplianceItem(ctx context.Context, tx pgx.Tx, id string) (*ComplianceItem, error) {
	var item ComplianceItem
	err := tx.QueryRow(ctx,
		fmt.Sprintf(`SELECT %s FROM compliance_items WHERE id = $1`, complianceItemColumns), id,
	).Scan(
		&item.ID, &item.OrgID, &item.ItemType, &item.DueDate,
		&item.Status, &item.LastAlertSent, &item.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrComplianceItemNotFound
		}
		return nil, fmt.Errorf("get compliance item: %w", err)
	}
	return &item, nil
}

// CreateComplianceItem inserts a new compliance item.
func (r *Repository) CreateComplianceItem(ctx context.Context, tx pgx.Tx, orgID string, req CreateComplianceItemRequest) (*ComplianceItem, error) {
	var item ComplianceItem
	err := tx.QueryRow(ctx,
		`INSERT INTO compliance_items (org_id, item_type, due_date)
		 VALUES ($1, $2, $3)
		 RETURNING `+complianceItemColumns,
		orgID, req.ItemType, req.DueDate,
	).Scan(
		&item.ID, &item.OrgID, &item.ItemType, &item.DueDate,
		&item.Status, &item.LastAlertSent, &item.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create compliance item: %w", err)
	}
	return &item, nil
}

// UpdateComplianceItemStatus updates the status of a compliance item.
func (r *Repository) UpdateComplianceItemStatus(ctx context.Context, tx pgx.Tx, id, status string) error {
	tag, err := tx.Exec(ctx,
		`UPDATE compliance_items SET status = $2 WHERE id = $1`, id, status,
	)
	if err != nil {
		return fmt.Errorf("update compliance item status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrComplianceItemNotFound
	}
	return nil
}

// DeleteComplianceItem removes a compliance item.
func (r *Repository) DeleteComplianceItem(ctx context.Context, tx pgx.Tx, id string) error {
	tag, err := tx.Exec(ctx,
		`DELETE FROM compliance_items WHERE id = $1`, id,
	)
	if err != nil {
		return fmt.Errorf("delete compliance item: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrComplianceItemNotFound
	}
	return nil
}

// CountComplianceItemsByStatus counts items grouped by status for an organisation.
func (r *Repository) CountComplianceItemsByStatus(ctx context.Context, tx pgx.Tx, orgID string) (map[string]int, error) {
	rows, err := tx.Query(ctx,
		`SELECT status, COUNT(*) FROM compliance_items WHERE org_id = $1 GROUP BY status`, orgID,
	)
	if err != nil {
		return nil, fmt.Errorf("count compliance items by status: %w", err)
	}
	defer rows.Close()

	counts := make(map[string]int)
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, fmt.Errorf("scan compliance status count: %w", err)
		}
		counts[status] = count
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate compliance status counts: %w", err)
	}
	return counts, nil
}

// UpdateAlertSent records that an alert was sent for a compliance item.
func (r *Repository) UpdateAlertSent(ctx context.Context, tx pgx.Tx, id string) error {
	tag, err := tx.Exec(ctx,
		`UPDATE compliance_items SET last_alert_sent = NOW() WHERE id = $1`, id,
	)
	if err != nil {
		return fmt.Errorf("update alert sent: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrComplianceItemNotFound
	}
	return nil
}

// ListOverdueItems returns all compliance items that are past their due date and not yet submitted or waived.
func (r *Repository) ListOverdueItems(ctx context.Context, tx pgx.Tx, orgID string) ([]ComplianceItem, error) {
	rows, err := tx.Query(ctx,
		fmt.Sprintf(`SELECT %s FROM compliance_items
		 WHERE org_id = $1 AND due_date < CURRENT_DATE AND status NOT IN ('submitted', 'waived')
		 ORDER BY due_date ASC`, complianceItemColumns),
		orgID,
	)
	if err != nil {
		return nil, fmt.Errorf("list overdue items: %w", err)
	}
	defer rows.Close()

	return scanComplianceItems(rows)
}

// scanComplianceItems scans multiple rows into a slice of ComplianceItem structs.
func scanComplianceItems(rows pgx.Rows) ([]ComplianceItem, error) {
	var items []ComplianceItem
	for rows.Next() {
		var item ComplianceItem
		if err := rows.Scan(
			&item.ID, &item.OrgID, &item.ItemType, &item.DueDate,
			&item.Status, &item.LastAlertSent, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan compliance item: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate compliance items: %w", err)
	}
	return items, nil
}
