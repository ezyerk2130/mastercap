package platform

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

// WithTx executes fn inside a transaction with the tenant context set for RLS.
// This is the ONLY correct way to run tenant-scoped queries.
func WithTx(ctx context.Context, pool *pgxpool.Pool, tenantID string, fn func(tx pgx.Tx) error) error {
	if _, err := uuid.Parse(tenantID); err != nil {
		return fmt.Errorf("invalid tenant ID %q: %w", tenantID, err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && err != pgx.ErrTxClosed {
			log.Error().Err(err).Msg("rollback failed")
		}
	}()

	if _, err := tx.Exec(ctx, fmt.Sprintf("SET LOCAL app.current_org_id = '%s'", tenantID)); err != nil {
		return fmt.Errorf("set tenant context: %w", err)
	}

	if err := fn(tx); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// WithTxResult is like WithTx but returns a value from the transaction function.
func WithTxResult[T any](ctx context.Context, pool *pgxpool.Pool, tenantID string, fn func(tx pgx.Tx) (T, error)) (T, error) {
	var result T

	if _, err := uuid.Parse(tenantID); err != nil {
		return result, fmt.Errorf("invalid tenant ID %q: %w", tenantID, err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return result, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && err != pgx.ErrTxClosed {
			log.Error().Err(err).Msg("rollback failed")
		}
	}()

	if _, err := tx.Exec(ctx, fmt.Sprintf("SET LOCAL app.current_org_id = '%s'", tenantID)); err != nil {
		return result, fmt.Errorf("set tenant context: %w", err)
	}

	result, err = fn(tx)
	if err != nil {
		return result, err
	}

	if err := tx.Commit(ctx); err != nil {
		return result, fmt.Errorf("commit transaction: %w", err)
	}

	return result, nil
}

// WithUnscoped executes fn inside a transaction WITHOUT tenant context.
// Use ONLY for cross-tenant operations (login by email, admin queries).
func WithUnscoped(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && err != pgx.ErrTxClosed {
			log.Error().Err(err).Msg("rollback failed")
		}
	}()

	if err := fn(tx); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// WithUnscopedResult is like WithUnscoped but returns a value.
func WithUnscopedResult[T any](ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) (T, error)) (T, error) {
	var result T

	tx, err := pool.Begin(ctx)
	if err != nil {
		return result, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && err != pgx.ErrTxClosed {
			log.Error().Err(err).Msg("rollback failed")
		}
	}()

	result, err = fn(tx)
	if err != nil {
		return result, err
	}

	if err := tx.Commit(ctx); err != nil {
		return result, fmt.Errorf("commit transaction: %w", err)
	}

	return result, nil
}
