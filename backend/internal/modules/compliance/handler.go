package compliance

import (
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mastercap/backend/config"
	"github.com/mastercap/backend/internal/platform"
)

// Handler exposes HTTP endpoints for the compliance module.
type Handler struct {
	service *Service
	cfg     *config.Config
}

// RegisterRoutes wires up all compliance HTTP routes on the given router group.
func RegisterRoutes(router fiber.Router, pool *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) {
	svc := NewService(pool, rdb, cfg)
	h := &Handler{service: svc, cfg: cfg}

	router.Get("/compliance/status", h.GetComplianceStatus)
	router.Post("/compliance/items", h.CreateComplianceItem)
	router.Put("/compliance/items/:itemId/status", h.UpdateComplianceItemStatus)
	router.Post("/compliance/stamp-duty/calculate", h.CalculateStampDuty)
	router.Post("/compliance/stamp-duty/pay", h.PayStampDuty)
	router.Get("/compliance/ubo/generate", h.GenerateUBOReport)
	router.Post("/compliance/annual-return/draft", h.DraftAnnualReturn)
	router.Get("/export/due-diligence", h.ExportDueDiligence)
}

// GetComplianceStatus returns the compliance posture summary for the organisation.
func (h *Handler) GetComplianceStatus(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)

	status, appErr := h.service.GetComplianceStatus(c.Context(), tenantID)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, status)
}

// CreateComplianceItem creates a new compliance calendar entry.
func (h *Handler) CreateComplianceItem(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	userID := c.Locals("user_id").(string)

	var req CreateComplianceItemRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	item, appErr := h.service.CreateComplianceItem(c.Context(), tenantID, userID, req)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondCreated(c, item)
}

// UpdateComplianceItemStatus updates the status of a compliance item.
func (h *Handler) UpdateComplianceItemStatus(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	userID := c.Locals("user_id").(string)
	itemID := c.Params("itemId")

	var req UpdateComplianceItemRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	if appErr := h.service.UpdateComplianceItemStatus(c.Context(), tenantID, userID, itemID, req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, fiber.Map{"updated": true})
}

// CalculateStampDuty computes stamp duty for a share transfer.
func (h *Handler) CalculateStampDuty(c *fiber.Ctx) error {
	var req CalculateStampDutyRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	result, appErr := h.service.CalculateStampDuty(req)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, result)
}

// PayStampDuty initiates a stamp duty payment via GePG.
func (h *Handler) PayStampDuty(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	userID := c.Locals("user_id").(string)

	var req PayStampDutyRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	payment, appErr := h.service.PayStampDuty(c.Context(), tenantID, userID, req)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondCreated(c, payment)
}

// GenerateUBOReport generates a report of Ultimate Beneficial Owners.
func (h *Handler) GenerateUBOReport(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)

	report, appErr := h.service.GenerateUBOReport(c.Context(), tenantID)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, report)
}

// DraftAnnualReturn gathers data for an annual return filing.
func (h *Handler) DraftAnnualReturn(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)

	data, appErr := h.service.DraftAnnualReturn(c.Context(), tenantID)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, data)
}

// ExportDueDiligence gathers all compliance documents for export.
func (h *Handler) ExportDueDiligence(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)

	export, appErr := h.service.ExportDueDiligence(c.Context(), tenantID)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, export)
}
