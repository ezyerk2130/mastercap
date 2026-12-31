package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/mastercap/backend/config"
	"github.com/mastercap/backend/internal/platform"
	"github.com/mastercap/backend/internal/middleware"
	"github.com/mastercap/backend/internal/modules/auth"
	"github.com/mastercap/backend/internal/modules/equity"
	"github.com/mastercap/backend/internal/modules/governance"
	"github.com/mastercap/backend/internal/modules/vault"
	"github.com/mastercap/backend/internal/modules/compliance"
	"github.com/mastercap/backend/internal/modules/notifications"
	"github.com/mastercap/backend/internal/modules/admin"
)

func main() {
	// Structured logging
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	if os.Getenv("GO_ENV") == "development" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	}

	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	// Connect to PostgreSQL
	ctx := context.Background()
	pool, err := platform.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal().Err(err).Msg("failed to ping database")
	}
	log.Info().Msg("connected to PostgreSQL")

	// Connect to Redis
	redisOpts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to parse Redis URL")
	}
	rdb := redis.NewClient(redisOpts)
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatal().Err(err).Msg("failed to connect to Redis")
	}
	log.Info().Msg("connected to Redis")

	// Initialize Casbin RBAC
	if err := middleware.InitCasbin(
		"internal/middleware/rbac_model.conf",
		"internal/middleware/rbac_policy.csv",
	); err != nil {
		log.Warn().Err(err).Msg("Casbin RBAC initialization failed — running without policy enforcement")
	}

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "MasterCap API",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		BodyLimit:    50 * 1024 * 1024, // 50MB
		ErrorHandler: customErrorHandler,
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, PATCH, DELETE, OPTIONS",
	}))
	app.Use(middleware.RequestLogger())

	// Health check
	app.Get("/api/v1/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "mastercap-api",
			"time":    time.Now().UTC(),
		})
	})

	// API v1 routes
	v1 := app.Group("/api/v1")

	// Auth routes (no auth middleware)
	auth.RegisterRoutes(v1, pool, rdb, cfg)

	// Exchange rate endpoint (public, cached)
	v1.Get("/exchange-rate", func(c *fiber.Ctx) error {
		rate, err := rdb.Get(c.Context(), "exchange_rate:USD_TZS").Result()
		if err != nil {
			rate = "2650.0000" // fallback
		}
		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"usd_tzs":    rate,
				"source":     "BOT",
				"cached":     err == nil,
				"updated_at": time.Now().UTC(),
			},
		})
	})

	// Protected routes
	protected := v1.Use(middleware.AuthRequired(cfg))

	// Organization-scoped routes
	org := protected.Group("/org/:orgId", middleware.TenantContext(pool))

	equity.RegisterRoutes(org, pool, cfg)
	governance.RegisterRoutes(org, pool, cfg)
	vault.RegisterRoutes(org, pool, rdb, cfg)
	compliance.RegisterRoutes(org, pool, rdb, cfg)

	// Notifications (webhooks are public, management is protected)
	notifications.RegisterRoutes(v1, protected, pool, rdb, cfg)

	// Admin routes (internal users only)
	adminGroup := protected.Group("/admin", middleware.InternalOnly())
	admin.RegisterRoutes(adminGroup, pool, rdb, cfg)

	// Partner API routes
	partner := v1.Group("/partner", middleware.PartnerAPIKey(cfg))
	partner.Get("/org/:id/equity-summary", func(c *fiber.Ctx) error {
		orgID := c.Params("id")
		// Delegate to equity service for summary
		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"org_id":  orgID,
				"message": "partner equity summary",
			},
		})
	})

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := app.Listen(fmt.Sprintf(":%s", cfg.Port)); err != nil {
			log.Fatal().Err(err).Msg("failed to start server")
		}
	}()

	log.Info().Str("port", cfg.Port).Msg("MasterCap API server started")

	<-quit
	log.Info().Msg("shutting down server...")
	if err := app.ShutdownWithTimeout(30 * time.Second); err != nil {
		log.Error().Err(err).Msg("server shutdown error")
	}
}

func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal server error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"data":    nil,
		"error": fiber.Map{
			"code":    code,
			"message": message,
		},
	})
}
