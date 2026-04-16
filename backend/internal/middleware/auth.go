package middleware

import (
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/mastercap/backend/config"
)

type JWTClaims struct {
	UserID     string `json:"user_id"`
	OrgID      string `json:"org_id"`
	Email      string `json:"email"`
	Role       string `json:"role"`
	IsInternal bool   `json:"is_internal"`
	jwt.RegisteredClaims
}

// AuthRequired validates the JWT token from the Authorization header.
func AuthRequired(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "missing authorization header")
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid authorization header format")
		}

		tokenString := parts[1]

		claims := &JWTClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "unexpected signing method")
			}
			return []byte(cfg.JWTSecret), nil
		})

		if err != nil || !token.Valid {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid or expired token")
		}

		// Store claims in context for downstream handlers
		c.Locals("user_id", claims.UserID)
		c.Locals("user_org_id", claims.OrgID)
		c.Locals("user_email", claims.Email)
		c.Locals("user_role", claims.Role)
		c.Locals("user_is_internal", claims.IsInternal)

		return c.Next()
	}
}

// InternalOnly ensures the request is from a MasterCap internal staff member.
func InternalOnly() fiber.Handler {
	return func(c *fiber.Ctx) error {
		isInternal, ok := c.Locals("user_is_internal").(bool)
		if !ok || !isInternal {
			return fiber.NewError(fiber.StatusForbidden, "internal access only")
		}
		return c.Next()
	}
}

// PartnerAPIKey validates API keys for partner integrations.
func PartnerAPIKey(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		apiKey := c.Get("X-API-Key")
		if apiKey == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "missing API key")
		}

		// TODO: Validate against stored partner API keys in database
		// For now, reject all requests until partner key system is implemented
		return fiber.NewError(fiber.StatusUnauthorized, "invalid API key")
	}
}

// GenerateToken creates a new JWT access token.
func GenerateToken(cfg *config.Config, claims *JWTClaims) (string, error) {
	claims.RegisteredClaims = jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(cfg.JWTExpiryMinutes) * time.Minute)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		Issuer:    "mastercap",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWTSecret))
}

// GenerateRefreshToken creates a new JWT refresh token.
func GenerateRefreshToken(cfg *config.Config, userID string) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(cfg.RefreshExpiryDays) * 24 * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		Issuer:    "mastercap",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWTRefreshSecret))
}

// ParseRefreshToken validates a refresh token and returns its claims.
func ParseRefreshToken(cfg *config.Config, tokenString string) (*jwt.RegisteredClaims, error) {
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(cfg.JWTRefreshSecret), nil
	})
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("invalid refresh token")
	}
	return claims, nil
}
