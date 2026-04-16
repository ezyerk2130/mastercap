package middleware

import (
	"sync"

	"github.com/casbin/casbin/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

var (
	enforcer     *casbin.Enforcer
	enforcerOnce sync.Once
)

// InitCasbin initializes the Casbin enforcer from model and policy files.
// Call once at startup from main.go.
func InitCasbin(modelPath, policyPath string) error {
	var initErr error
	enforcerOnce.Do(func() {
		e, err := casbin.NewEnforcer(modelPath, policyPath)
		if err != nil {
			initErr = err
			return
		}
		enforcer = e
		log.Info().Msg("Casbin RBAC enforcer initialized")
	})
	return initErr
}

// RequireRole checks that the authenticated user has one of the allowed roles.
func RequireRole(allowedRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRole, ok := c.Locals("user_role").(string)
		if !ok || userRole == "" {
			return fiber.NewError(fiber.StatusForbidden, "role not found in token")
		}

		if isInternal, ok := c.Locals("user_is_internal").(bool); ok && isInternal {
			return c.Next()
		}

		for _, role := range allowedRoles {
			if userRole == role {
				return c.Next()
			}
		}

		log.Warn().
			Str("user_role", userRole).
			Strs("required_roles", allowedRoles).
			Msg("RBAC: access denied")

		return fiber.NewError(fiber.StatusForbidden, "insufficient permissions")
	}
}

// RequirePermission uses Casbin to check fine-grained access.
// sub = user role, obj = request path, act = HTTP method mapped to action.
func RequirePermission(action string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if enforcer == nil {
			log.Warn().Msg("RBAC: enforcer not initialized, allowing request")
			return c.Next()
		}

		if isInternal, ok := c.Locals("user_is_internal").(bool); ok && isInternal {
			return c.Next()
		}

		userRole, ok := c.Locals("user_role").(string)
		if !ok || userRole == "" {
			return fiber.NewError(fiber.StatusForbidden, "role not found in token")
		}

		allowed, err := enforcer.Enforce(userRole, c.Path(), action)
		if err != nil {
			log.Error().Err(err).Msg("RBAC: enforcement error")
			return fiber.NewError(fiber.StatusInternalServerError, "authorization error")
		}

		if !allowed {
			log.Warn().
				Str("role", userRole).
				Str("path", c.Path()).
				Str("action", action).
				Msg("RBAC: permission denied")
			return fiber.NewError(fiber.StatusForbidden, "insufficient permissions")
		}

		return c.Next()
	}
}
