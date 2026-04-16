package auth

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type userRow struct {
	ID           string
	OrgID        *string
	Email        string
	PasswordHash string
	FullName     string
	Phone        *string
	NidaNumber   *string
	Role         string
	IsInternal   bool
	MFASecret    *string
	MFAEnabled   bool
	LastLogin    *time.Time
	CreatedAt    time.Time
}

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

var ErrUserNotFound = errors.New("user not found")

func (r *Repository) GetUserByEmail(ctx context.Context, tx pgx.Tx, email string) (*userRow, error) {
	row := tx.QueryRow(ctx,
		`SELECT id, org_id, email, password_hash, full_name, phone, nida_number, role, is_internal, mfa_secret, mfa_enabled, last_login, created_at
		 FROM users WHERE email = $1`, email)

	u := &userRow{}
	err := row.Scan(
		&u.ID, &u.OrgID, &u.Email, &u.PasswordHash, &u.FullName,
		&u.Phone, &u.NidaNumber, &u.Role, &u.IsInternal,
		&u.MFASecret, &u.MFAEnabled, &u.LastLogin, &u.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return u, nil
}

func (r *Repository) GetUserByID(ctx context.Context, tx pgx.Tx, id string) (*userRow, error) {
	row := tx.QueryRow(ctx,
		`SELECT id, org_id, email, password_hash, full_name, phone, nida_number, role, is_internal, mfa_secret, mfa_enabled, last_login, created_at
		 FROM users WHERE id = $1`, id)

	u := &userRow{}
	err := row.Scan(
		&u.ID, &u.OrgID, &u.Email, &u.PasswordHash, &u.FullName,
		&u.Phone, &u.NidaNumber, &u.Role, &u.IsInternal,
		&u.MFASecret, &u.MFAEnabled, &u.LastLogin, &u.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return u, nil
}

func (r *Repository) UpdateLastLogin(ctx context.Context, tx pgx.Tx, userID string) error {
	_, err := tx.Exec(ctx, `UPDATE users SET last_login = NOW() WHERE id = $1`, userID)
	return err
}

func (r *Repository) SetMFASecret(ctx context.Context, tx pgx.Tx, userID, encryptedSecret string) error {
	_, err := tx.Exec(ctx, `UPDATE users SET mfa_secret = $2 WHERE id = $1`, userID, encryptedSecret)
	return err
}

func (r *Repository) EnableMFA(ctx context.Context, tx pgx.Tx, userID string) error {
	_, err := tx.Exec(ctx, `UPDATE users SET mfa_enabled = true WHERE id = $1`, userID)
	return err
}

func (r *Repository) CreateUser(ctx context.Context, tx pgx.Tx, orgID *string, email, passwordHash, fullName, phone, nidaNumber, role string, isInternal bool) (string, error) {
	var id string
	err := tx.QueryRow(ctx,
		`INSERT INTO users (org_id, email, password_hash, full_name, phone, nida_number, role, is_internal)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
		orgID, email, passwordHash, fullName,
		nilIfEmpty(phone), nilIfEmpty(nidaNumber),
		role, isInternal,
	).Scan(&id)
	return id, err
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
