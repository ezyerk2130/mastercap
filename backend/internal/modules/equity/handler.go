package equity

import (
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mastercap/backend/config"
	"github.com/mastercap/backend/internal/platform"
)

type Handler struct {
	service *Service
	cfg     *config.Config
}

func RegisterRoutes(router fiber.Router, pool *pgxpool.Pool, cfg *config.Config) {
	svc := NewService(pool, cfg)
	h := &Handler{service: svc, cfg: cfg}

	router.Get("/share-classes", h.ListShareClasses)
	router.Post("/share-classes", h.CreateShareClass)
	router.Get("/shareholders", h.ListShareholders)
	router.Post("/shareholders", h.CreateShareholder)
	router.Get("/cap-table", h.GetCapTable)
	router.Get("/cap-table/history", h.GetCapTableHistory)
	router.Post("/shares/issue", h.IssueShares)
	router.Post("/shares/transfer", h.TransferShares)

	// ESOP routes (placeholder for future implementation)
	router.Get("/esop/grants", h.ListESOPGrants)
	router.Post("/esop/grants", h.CreateESOPGrant)
	router.Get("/esop/vesting/:grantId", h.GetVestingSchedule)
}

func (h *Handler) ListShareClasses(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)

	classes, appErr := h.service.ListShareClasses(c.Context(), tenantID)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, classes)
}

func (h *Handler) CreateShareClass(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	userID := c.Locals("user_id").(string)

	var req CreateShareClassRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	sc, appErr := h.service.CreateShareClass(c.Context(), tenantID, userID, req)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondCreated(c, sc)
}

func (h *Handler) ListShareholders(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	page := platform.ParsePagination(c)

	shareholders, total, appErr := h.service.ListShareholders(c.Context(), tenantID, page)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	page.Total = total
	return platform.RespondPaginated(c, shareholders, page)
}

func (h *Handler) CreateShareholder(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	userID := c.Locals("user_id").(string)

	var req CreateShareholderRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	sh, appErr := h.service.CreateShareholder(c.Context(), tenantID, userID, req)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondCreated(c, sh)
}

func (h *Handler) GetCapTable(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)

	capTable, appErr := h.service.GetCapTable(c.Context(), tenantID)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, capTable)
}

func (h *Handler) GetCapTableHistory(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	page := platform.ParsePagination(c)

	transactions, total, appErr := h.service.GetCapTableHistory(c.Context(), tenantID, page)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	page.Total = total
	return platform.RespondPaginated(c, transactions, page)
}

func (h *Handler) IssueShares(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	userID := c.Locals("user_id").(string)

	var req IssueSharesRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	txn, appErr := h.service.IssueShares(c.Context(), tenantID, userID, req)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondCreated(c, txn)
}

func (h *Handler) TransferShares(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	userID := c.Locals("user_id").(string)

	var req TransferSharesRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	txn, appErr := h.service.TransferShares(c.Context(), tenantID, userID, req)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondCreated(c, txn)
}

// --- ESOP handlers ---

func (h *Handler) ListESOPGrants(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	page := platform.ParsePagination(c)

	grants, total, appErr := h.service.ListESOPGrants(c.Context(), tenantID, page)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	page.Total = total
	return platform.RespondPaginated(c, grants, page)
}

func (h *Handler) CreateESOPGrant(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	userID := c.Locals("user_id").(string)

	var req CreateESOPGrantRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	grant, appErr := h.service.CreateESOPGrant(c.Context(), tenantID, userID, req)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondCreated(c, grant)
}

func (h *Handler) GetVestingSchedule(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	grantID := c.Params("grantId")

	schedule, appErr := h.service.GetVestingSchedule(c.Context(), tenantID, grantID)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, schedule)
}
