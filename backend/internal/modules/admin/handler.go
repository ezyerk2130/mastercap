package admin

import (
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mastercap/backend/config"
	"github.com/mastercap/backend/internal/platform"
)

// Handler exposes admin HTTP endpoints.
type Handler struct {
	service *Service
	cfg     *config.Config
}

// RegisterRoutes mounts all admin routes on the given router.
func RegisterRoutes(router fiber.Router, pool *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) {
	svc := NewService(pool, rdb, cfg)
	h := &Handler{service: svc, cfg: cfg}

	router.Get("/pipeline", h.GetPipeline)
	router.Patch("/pipeline/:caseId/stage", h.UpdateStage)
	router.Get("/verify/:orgId", h.GetVerificationData)
	router.Post("/verify/:orgId/approve", h.ApproveVerification)
	router.Get("/config/tax-rates", h.GetTaxRates)
	router.Patch("/config/tax-rates", h.UpdateTaxRates)
	router.Post("/whatsapp/send", h.SendWhatsApp)
}

// GetPipeline returns the full kanban board with cases grouped by stage.
func (h *Handler) GetPipeline(c *fiber.Ctx) error {
	board, appErr := h.service.GetPipelineBoard(c.Context())
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}
	return platform.RespondOK(c, board)
}

// UpdateStage moves an onboarding case to a new pipeline stage.
func (h *Handler) UpdateStage(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	caseID := c.Params("caseId")

	var req UpdateStageRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	updated, appErr := h.service.UpdateCaseStage(c.Context(), userID, caseID, req.Stage)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, updated)
}

// GetVerificationData returns org details, documents, and BRELA data for verification.
func (h *Handler) GetVerificationData(c *fiber.Ctx) error {
	orgID := c.Params("orgId")

	data, appErr := h.service.GetVerificationData(c.Context(), orgID)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, data)
}

// ApproveVerification approves an organization and moves its case to "live".
func (h *Handler) ApproveVerification(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	orgID := c.Params("orgId")

	appErr := h.service.ApproveVerification(c.Context(), userID, orgID)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, fiber.Map{"approved": true, "org_id": orgID})
}

// GetTaxRates returns the current tax rate configuration.
func (h *Handler) GetTaxRates(c *fiber.Ctx) error {
	rates, appErr := h.service.GetTaxRates(c.Context())
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}
	return platform.RespondOK(c, rates)
}

// UpdateTaxRates patches the tax rate configuration.
func (h *Handler) UpdateTaxRates(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	var req UpdateTaxRatesRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	rates, appErr := h.service.UpdateTaxRates(c.Context(), userID, req)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, rates)
}

// SendWhatsApp sends a WhatsApp notification. Currently a stub that validates input
// and returns a success placeholder — the actual WhatsApp integration will be
// wired in when the Africa's Talking / WhatsApp Business API keys are provisioned.
func (h *Handler) SendWhatsApp(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	var req SendWhatsAppRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	// Audit the attempt even though we do not send yet.
	_ = platform.WithUnscoped(c.Context(), h.service.pool, func(tx pgx.Tx) error {
		platform.WriteAuditLog(c.Context(), tx, platform.AuditEntry{
			UserID:     userID,
			Action:     "create",
			EntityType: "whatsapp_message",
			NewValues:  map[string]string{"phone": req.Phone},
		})
		return nil
	})

	return platform.RespondOK(c, fiber.Map{
		"sent":    false,
		"message": "WhatsApp integration pending — message logged for audit",
	})
}
