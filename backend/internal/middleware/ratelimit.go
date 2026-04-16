package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// RateLimit returns a rate limiter middleware with the given max requests per duration.
func RateLimit(max int, duration time.Duration) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        max,
		Expiration: duration,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return fiber.NewError(fiber.StatusTooManyRequests, "rate limit exceeded")
		},
	})
}

// AuthRateLimit returns a strict rate limiter for auth endpoints: 5 per minute per IP.
func AuthRateLimit() fiber.Handler {
	return RateLimit(5, 1*time.Minute)
}
