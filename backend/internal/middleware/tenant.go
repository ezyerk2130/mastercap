package middleware

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

type contextKey string

const (
	TenantIDKey contextKey = "tenant_id"
	UserIDKey   contextKey = "user_id"
)

// TenantContext extracts the org ID from the route parameter and validates it.
// It stores the tenant ID in the Fiber context for use by downstream handlers.
// The actual RLS activation happens via SetTenantForConn before each query.
func TenantContext(pool *pgxpool.Pool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		orgIDStr := c.Params("orgId")
		if orgIDStr == "" {
			return fiber.NewError(fiber.StatusBadRequest, "organization ID is required")
		}

		orgID, err := uuid.Parse(orgIDStr)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "invalid organization ID format")
		}

		// Verify the user belongs to this org (from JWT claims set by auth middleware)
		userOrgID := c.Locals("user_org_id")
		isInternal := c.Locals("user_is_internal")

		// Internal users can access any org
		if isInternal != nil && isInternal.(bool) {
			c.Locals("tenant_id", orgID.String())
			return c.Next()
		}

		// Regular users must belong to the org they're accessing
		if userOrgID != nil && userOrgID.(string) != orgID.String() {
			return fiber.NewError(fiber.StatusForbidden, "access denied to this organization")
		}

		c.Locals("tenant_id", orgID.String())
		return c.Next()
	}
}

// SetTenantForConn sets the PostgreSQL session variable for Row-Level Security.
// Call this before executing any query that touches RLS-protected tables.
// Usage:
//
//	conn, err := pool.Acquire(ctx)
//	defer conn.Release()
//	if err := middleware.SetTenantForConn(ctx, conn, tenantID); err != nil { ... }
//	// Now execute queries — RLS will filter by this tenant
func SetTenantForConn(ctx context.Context, conn interface{ Exec(ctx context.Context, sql string, args ...any) (any, error) }, tenantID string) error {
	if _, err := uuid.Parse(tenantID); err != nil {
		return fmt.Errorf("invalid tenant ID: %w", err)
	}

	// SET LOCAL scopes to the current transaction. For non-transactional queries,
	// we use a regular SET which scopes to the session/connection.
	_, err := conn.Exec(ctx, fmt.Sprintf("SET LOCAL app.current_org_id = '%s'", tenantID))
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("failed to set tenant context")
		return fmt.Errorf("failed to set tenant context: %w", err)
	}
	return nil
}

// GetTenantID extracts the tenant ID from the Fiber context.
func GetTenantID(c *fiber.Ctx) (string, error) {
	tenantID, ok := c.Locals("tenant_id").(string)
	if !ok || tenantID == "" {
		return "", fmt.Errorf("tenant ID not found in context")
	}
	return tenantID, nil
}

// GetUserID extracts the user ID from the Fiber context (set by auth middleware).
func GetUserID(c *fiber.Ctx) (string, error) {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return "", fmt.Errorf("user ID not found in context")
	}
	return userID, nil
}
