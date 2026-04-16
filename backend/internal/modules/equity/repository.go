package equity

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mastercap/backend/internal/crypto"
)

var (
	ErrShareholderNotFound  = errors.New("shareholder not found")
	ErrShareClassNotFound   = errors.New("share class not found")
	ErrInsufficientShares   = errors.New("insufficient shares for transfer")
)

type Repository struct {
	pool      *pgxpool.Pool
	encryptor *crypto.Encryptor
}

func NewRepository(pool *pgxpool.Pool, encryptor *crypto.Encryptor) *Repository {
	return &Repository{pool: pool, encryptor: encryptor}
}

// ListShareClasses returns all share classes for the organisation.
func (r *Repository) ListShareClasses(ctx context.Context, tx pgx.Tx, orgID string) ([]ShareClass, error) {
	rows, err := tx.Query(ctx,
		`SELECT id, org_id, name, votes_per_share, liquidation_preference, par_value, currency, created_at
		 FROM share_classes
		 WHERE org_id = $1
		 ORDER BY created_at ASC`, orgID)
	if err != nil {
		return nil, fmt.Errorf("list share classes: %w", err)
	}
	defer rows.Close()

	var classes []ShareClass
	for rows.Next() {
		var sc ShareClass
		if err := rows.Scan(
			&sc.ID, &sc.OrgID, &sc.Name, &sc.VotesPerShare,
			&sc.LiquidationPreference, &sc.ParValue, &sc.Currency, &sc.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan share class: %w", err)
		}
		classes = append(classes, sc)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate share classes: %w", err)
	}

	return classes, nil
}

// CreateShareClass inserts a new share class and returns it.
func (r *Repository) CreateShareClass(ctx context.Context, tx pgx.Tx, orgID string, req CreateShareClassRequest) (*ShareClass, error) {
	var sc ShareClass
	err := tx.QueryRow(ctx,
		`INSERT INTO share_classes (org_id, name, votes_per_share, liquidation_preference, par_value, currency)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, org_id, name, votes_per_share, liquidation_preference, par_value, currency, created_at`,
		orgID, req.Name, req.VotesPerShare, req.LiquidationPreference, req.ParValue, req.Currency,
	).Scan(
		&sc.ID, &sc.OrgID, &sc.Name, &sc.VotesPerShare,
		&sc.LiquidationPreference, &sc.ParValue, &sc.Currency, &sc.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create share class: %w", err)
	}
	return &sc, nil
}

// GetShareholder returns a shareholder by ID, decrypting PII fields.
func (r *Repository) GetShareholder(ctx context.Context, tx pgx.Tx, id string) (*Shareholder, error) {
	var sh Shareholder
	var encryptedName string
	var encryptedEmail *string
	var encryptedNationality *string

	err := tx.QueryRow(ctx,
		`SELECT id, org_id, user_id, full_name, shareholder_type, nationality, email, is_ubo, ubo_percentage, created_at
		 FROM shareholders
		 WHERE id = $1`, id,
	).Scan(
		&sh.ID, &sh.OrgID, &sh.UserID, &encryptedName,
		&sh.ShareholderType, &encryptedNationality, &encryptedEmail,
		&sh.IsUBO, &sh.UBOPercentage, &sh.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrShareholderNotFound
		}
		return nil, fmt.Errorf("get shareholder: %w", err)
	}

	// Decrypt PII fields
	decryptedName, err := r.encryptor.Decrypt(encryptedName)
	if err != nil {
		return nil, fmt.Errorf("decrypt shareholder name: %w", err)
	}
	sh.FullName = decryptedName

	sh.Email, err = r.encryptor.DecryptOptional(encryptedEmail)
	if err != nil {
		return nil, fmt.Errorf("decrypt shareholder email: %w", err)
	}

	sh.Nationality, err = r.encryptor.DecryptOptional(encryptedNationality)
	if err != nil {
		return nil, fmt.Errorf("decrypt shareholder nationality: %w", err)
	}

	return &sh, nil
}

// ListShareholders returns a paginated list of shareholders, decrypting PII fields.
func (r *Repository) ListShareholders(ctx context.Context, tx pgx.Tx, orgID string, limit, offset int) ([]Shareholder, error) {
	rows, err := tx.Query(ctx,
		`SELECT id, org_id, user_id, full_name, shareholder_type, nationality, email, is_ubo, ubo_percentage, created_at
		 FROM shareholders
		 WHERE org_id = $1
		 ORDER BY created_at ASC
		 LIMIT $2 OFFSET $3`, orgID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list shareholders: %w", err)
	}
	defer rows.Close()

	var shareholders []Shareholder
	for rows.Next() {
		var sh Shareholder
		var encryptedName string
		var encryptedEmail *string
		var encryptedNationality *string

		if err := rows.Scan(
			&sh.ID, &sh.OrgID, &sh.UserID, &encryptedName,
			&sh.ShareholderType, &encryptedNationality, &encryptedEmail,
			&sh.IsUBO, &sh.UBOPercentage, &sh.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan shareholder: %w", err)
		}

		decryptedName, err := r.encryptor.Decrypt(encryptedName)
		if err != nil {
			return nil, fmt.Errorf("decrypt shareholder name: %w", err)
		}
		sh.FullName = decryptedName

		sh.Email, err = r.encryptor.DecryptOptional(encryptedEmail)
		if err != nil {
			return nil, fmt.Errorf("decrypt shareholder email: %w", err)
		}

		sh.Nationality, err = r.encryptor.DecryptOptional(encryptedNationality)
		if err != nil {
			return nil, fmt.Errorf("decrypt shareholder nationality: %w", err)
		}

		shareholders = append(shareholders, sh)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate shareholders: %w", err)
	}

	return shareholders, nil
}

// CountShareholders returns the total number of shareholders for an org.
func (r *Repository) CountShareholders(ctx context.Context, tx pgx.Tx, orgID string) (int, error) {
	var count int
	err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM shareholders WHERE org_id = $1`, orgID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count shareholders: %w", err)
	}
	return count, nil
}

// CreateShareholder inserts a new shareholder with encrypted PII fields.
func (r *Repository) CreateShareholder(ctx context.Context, tx pgx.Tx, orgID string, req CreateShareholderRequest) (*Shareholder, error) {
	encryptedName, err := r.encryptor.Encrypt(req.FullName)
	if err != nil {
		return nil, fmt.Errorf("encrypt shareholder name: %w", err)
	}

	encryptedEmail, err := r.encryptor.EncryptOptional(req.Email)
	if err != nil {
		return nil, fmt.Errorf("encrypt shareholder email: %w", err)
	}

	encryptedNationality, err := r.encryptor.EncryptOptional(req.Nationality)
	if err != nil {
		return nil, fmt.Errorf("encrypt shareholder nationality: %w", err)
	}

	var userID *uuid.UUID
	if req.UserID != nil {
		parsed, err := uuid.Parse(*req.UserID)
		if err != nil {
			return nil, fmt.Errorf("parse user_id: %w", err)
		}
		userID = &parsed
	}

	var sh Shareholder
	err = tx.QueryRow(ctx,
		`INSERT INTO shareholders (org_id, user_id, full_name, shareholder_type, nationality, email, is_ubo, ubo_percentage)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 RETURNING id, org_id, user_id, shareholder_type, is_ubo, ubo_percentage, created_at`,
		orgID, userID, encryptedName, req.ShareholderType,
		encryptedNationality, encryptedEmail, req.IsUBO, req.UBOPercentage,
	).Scan(
		&sh.ID, &sh.OrgID, &sh.UserID,
		&sh.ShareholderType, &sh.IsUBO, &sh.UBOPercentage, &sh.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create shareholder: %w", err)
	}

	// Return decrypted values in the response
	sh.FullName = req.FullName
	sh.Email = req.Email
	sh.Nationality = req.Nationality

	return &sh, nil
}

// CreateShareTransaction inserts an immutable share transaction record.
func (r *Repository) CreateShareTransaction(ctx context.Context, tx pgx.Tx, orgID string, txn ShareTransaction) (*ShareTransaction, error) {
	var result ShareTransaction
	err := tx.QueryRow(ctx,
		`INSERT INTO share_transactions
			(org_id, transaction_type, share_class_id, from_shareholder_id, to_shareholder_id,
			 quantity, price_per_share, currency, exchange_rate, transaction_date,
			 resolution_id, stamp_duty_paid, stamp_duty_amount, gepg_control_number, notes, created_by)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		 RETURNING id, org_id, transaction_type, share_class_id, from_shareholder_id, to_shareholder_id,
			quantity, price_per_share, currency, exchange_rate, transaction_date,
			resolution_id, stamp_duty_paid, stamp_duty_amount, gepg_control_number, notes, created_by, created_at`,
		orgID, txn.TransactionType, txn.ShareClassID, txn.FromShareholderID, txn.ToShareholderID,
		txn.Quantity, txn.PricePerShare, txn.Currency, txn.ExchangeRate, txn.TransactionDate,
		txn.ResolutionID, txn.StampDutyPaid, txn.StampDutyAmount, txn.GePGControlNumber, txn.Notes, txn.CreatedBy,
	).Scan(
		&result.ID, &result.OrgID, &result.TransactionType, &result.ShareClassID,
		&result.FromShareholderID, &result.ToShareholderID,
		&result.Quantity, &result.PricePerShare, &result.Currency, &result.ExchangeRate,
		&result.TransactionDate, &result.ResolutionID, &result.StampDutyPaid,
		&result.StampDutyAmount, &result.GePGControlNumber, &result.Notes,
		&result.CreatedBy, &result.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create share transaction: %w", err)
	}
	return &result, nil
}

// GetCapTable derives the current cap table by aggregating all share transactions.
// Shares issued TO a shareholder are added; shares transferred FROM are subtracted.
func (r *Repository) GetCapTable(ctx context.Context, tx pgx.Tx, orgID string) ([]CapTableEntry, error) {
	rows, err := tx.Query(ctx,
		`SELECT
			sh.id AS shareholder_id,
			sh.full_name,
			sh.shareholder_type,
			sh.is_ubo,
			sc.id AS share_class_id,
			sc.name AS share_class_name,
			COALESCE(SUM(
				CASE
					WHEN st.to_shareholder_id = sh.id THEN CAST(st.quantity AS NUMERIC)
					WHEN st.from_shareholder_id = sh.id THEN -CAST(st.quantity AS NUMERIC)
					ELSE 0
				END
			), 0) AS total_shares,
			sc.par_value,
			sc.currency
		 FROM shareholders sh
		 CROSS JOIN share_classes sc
		 LEFT JOIN share_transactions st
			ON st.org_id = $1
			AND sc.id = st.share_class_id
			AND (st.to_shareholder_id = sh.id OR st.from_shareholder_id = sh.id)
		 WHERE sh.org_id = $1 AND sc.org_id = $1
		 GROUP BY sh.id, sh.full_name, sh.shareholder_type, sh.is_ubo, sc.id, sc.name, sc.par_value, sc.currency
		 HAVING COALESCE(SUM(
			CASE
				WHEN st.to_shareholder_id = sh.id THEN CAST(st.quantity AS NUMERIC)
				WHEN st.from_shareholder_id = sh.id THEN -CAST(st.quantity AS NUMERIC)
				ELSE 0
			END
		 ), 0) > 0
		 ORDER BY total_shares DESC`, orgID)
	if err != nil {
		return nil, fmt.Errorf("get cap table: %w", err)
	}
	defer rows.Close()

	var entries []CapTableEntry
	for rows.Next() {
		var entry CapTableEntry
		var encryptedName string

		if err := rows.Scan(
			&entry.ShareholderID, &encryptedName, &entry.ShareholderType,
			&entry.IsUBO, &entry.ShareClassID, &entry.ShareClassName,
			&entry.TotalShares, &entry.ParValue, &entry.Currency,
		); err != nil {
			return nil, fmt.Errorf("scan cap table entry: %w", err)
		}

		decryptedName, err := r.encryptor.Decrypt(encryptedName)
		if err != nil {
			return nil, fmt.Errorf("decrypt cap table shareholder name: %w", err)
		}
		entry.FullName = decryptedName

		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate cap table: %w", err)
	}

	return entries, nil
}

// GetCapTableHistory returns paginated share transactions ordered by date descending.
func (r *Repository) GetCapTableHistory(ctx context.Context, tx pgx.Tx, orgID string, limit, offset int) ([]ShareTransaction, error) {
	rows, err := tx.Query(ctx,
		`SELECT id, org_id, transaction_type, share_class_id, from_shareholder_id, to_shareholder_id,
			quantity, price_per_share, currency, exchange_rate, transaction_date,
			resolution_id, stamp_duty_paid, stamp_duty_amount, gepg_control_number, notes, created_by, created_at
		 FROM share_transactions
		 WHERE org_id = $1
		 ORDER BY created_at DESC
		 LIMIT $2 OFFSET $3`, orgID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get cap table history: %w", err)
	}
	defer rows.Close()

	var transactions []ShareTransaction
	for rows.Next() {
		var st ShareTransaction
		if err := rows.Scan(
			&st.ID, &st.OrgID, &st.TransactionType, &st.ShareClassID,
			&st.FromShareholderID, &st.ToShareholderID,
			&st.Quantity, &st.PricePerShare, &st.Currency, &st.ExchangeRate,
			&st.TransactionDate, &st.ResolutionID, &st.StampDutyPaid,
			&st.StampDutyAmount, &st.GePGControlNumber, &st.Notes,
			&st.CreatedBy, &st.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan share transaction: %w", err)
		}
		transactions = append(transactions, st)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate cap table history: %w", err)
	}

	return transactions, nil
}

// CountShareTransactions returns the total number of share transactions for an org.
func (r *Repository) CountShareTransactions(ctx context.Context, tx pgx.Tx, orgID string) (int, error) {
	var count int
	err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM share_transactions WHERE org_id = $1`, orgID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count share transactions: %w", err)
	}
	return count, nil
}

// GetShareholderHolding returns the total shares a shareholder holds for a specific share class.
func (r *Repository) GetShareholderHolding(ctx context.Context, tx pgx.Tx, orgID string, shareholderID uuid.UUID, shareClassID uuid.UUID) (int64, error) {
	var holding int64
	err := tx.QueryRow(ctx,
		`SELECT COALESCE(SUM(
			CASE
				WHEN to_shareholder_id = $2 THEN CAST(quantity AS BIGINT)
				WHEN from_shareholder_id = $2 THEN -CAST(quantity AS BIGINT)
				ELSE 0
			END
		), 0)
		 FROM share_transactions
		 WHERE org_id = $1 AND share_class_id = $3
		   AND (to_shareholder_id = $2 OR from_shareholder_id = $2)`,
		orgID, shareholderID, shareClassID,
	).Scan(&holding)
	if err != nil {
		return 0, fmt.Errorf("get shareholder holding: %w", err)
	}
	return holding, nil
}
