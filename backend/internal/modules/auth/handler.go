package auth

import (
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mastercap/backend/config"
	"github.com/mastercap/backend/internal/middleware"
	"github.com/mastercap/backend/internal/platform"
)

type Handler struct {
	service *Service
	cfg     *config.Config
}

func RegisterRoutes(router fiber.Router, pool *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) {
	svc := NewService(pool, rdb, cfg)
	h := &Handler{service: svc, cfg: cfg}

	auth := router.Group("/auth")
	auth.Post("/login", middleware.AuthRateLimit(), h.Login)
	auth.Post("/register", middleware.AuthRateLimit(), h.Register)
	auth.Post("/refresh", middleware.AuthRateLimit(), h.RefreshToken)
	auth.Post("/mfa/verify", middleware.AuthRateLimit(), h.VerifyMFA)

	// These require authentication
	authProtected := auth.Use(middleware.AuthRequired(cfg))
	authProtected.Delete("/logout", h.Logout)
	authProtected.Post("/mfa/setup", h.SetupMFA)
	authProtected.Post("/mfa/enable", h.EnableMFA)
	authProtected.Get("/me", h.GetCurrentUser)
}

func (h *Handler) Register(c *fiber.Ctx) error {
	var req RegisterRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	resp, appErr := h.service.Register(c.Context(), req, c.IP(), c.Get("User-Agent"))
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondCreated(c, resp)
}

func (h *Handler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	resp, appErr := h.service.Login(c.Context(), req, c.IP(), c.Get("User-Agent"))
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, resp)
}

func (h *Handler) RefreshToken(c *fiber.Ctx) error {
	var req RefreshRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	resp, appErr := h.service.RefreshToken(c.Context(), req)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, resp)
}

func (h *Handler) VerifyMFA(c *fiber.Ctx) error {
	var req MFAVerifyRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	resp, appErr := h.service.VerifyMFA(c.Context(), req, c.IP(), c.Get("User-Agent"))
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, resp)
}

func (h *Handler) Logout(c *fiber.Ctx) error {
	var body struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = c.BodyParser(&body)

	h.service.Logout(c.Context(), body.RefreshToken)
	return platform.RespondNoContent(c)
}

func (h *Handler) SetupMFA(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	resp, appErr := h.service.SetupMFA(c.Context(), userID)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, resp)
}

func (h *Handler) EnableMFA(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	var req MFAEnableRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	if appErr := h.service.EnableMFA(c.Context(), userID, req.Code); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, fiber.Map{"mfa_enabled": true})
}

func (h *Handler) GetCurrentUser(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	resp, appErr := h.service.GetCurrentUser(c.Context(), userID)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, resp)
}
