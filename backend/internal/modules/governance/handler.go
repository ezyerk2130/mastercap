package governance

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

	// Governance tree
	router.Get("/governance/tree", h.GetGovernanceTree)

	// Directors
	router.Get("/directors", h.ListDirectors)
	router.Post("/directors", h.CreateDirector)
	router.Post("/directors/:id/resign", h.ResignDirector)

	// Committees
	router.Get("/committees", h.ListCommittees)
	router.Post("/committees", h.CreateCommittee)
	router.Get("/committees/:id/members", h.ListCommitteeMembers)
	router.Post("/committees/:id/members", h.AddCommitteeMember)

	// Resolutions
	router.Get("/resolutions", h.ListResolutions)
	router.Post("/resolutions", h.CreateResolution)
	router.Patch("/resolutions/:id/status", h.UpdateResolutionStatus)
}

func (h *Handler) GetGovernanceTree(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)

	tree, appErr := h.service.GetGovernanceTree(c.Context(), tenantID)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, tree)
}

// --- Directors ---

func (h *Handler) ListDirectors(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	activeOnly := c.Query("status") == "active"

	directors, appErr := h.service.ListDirectors(c.Context(), tenantID, activeOnly)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, directors)
}

func (h *Handler) CreateDirector(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	userID := c.Locals("user_id").(string)

	var req CreateDirectorRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	d, appErr := h.service.CreateDirector(c.Context(), tenantID, userID, req)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondCreated(c, d)
}

func (h *Handler) ResignDirector(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	userID := c.Locals("user_id").(string)
	directorID := c.Params("id")

	var req ResignDirectorRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	if appErr := h.service.ResignDirector(c.Context(), tenantID, userID, directorID, req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondNoContent(c)
}

// --- Committees ---

func (h *Handler) ListCommittees(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)

	committees, appErr := h.service.ListCommittees(c.Context(), tenantID)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, committees)
}

func (h *Handler) CreateCommittee(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	userID := c.Locals("user_id").(string)

	var req CreateCommitteeRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	cm, appErr := h.service.CreateCommittee(c.Context(), tenantID, userID, req)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondCreated(c, cm)
}

func (h *Handler) ListCommitteeMembers(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	committeeID := c.Params("id")

	members, appErr := h.service.ListCommitteeMembers(c.Context(), tenantID, committeeID)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, members)
}

func (h *Handler) AddCommitteeMember(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	userID := c.Locals("user_id").(string)
	committeeID := c.Params("id")

	var req AddCommitteeMemberRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	m, appErr := h.service.AddCommitteeMember(c.Context(), tenantID, userID, committeeID, req)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondCreated(c, m)
}

// --- Resolutions ---

func (h *Handler) ListResolutions(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	page := platform.ParsePagination(c)

	resolutions, total, appErr := h.service.ListResolutions(c.Context(), tenantID, page)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	page.Total = total
	return platform.RespondPaginated(c, resolutions, page)
}

func (h *Handler) CreateResolution(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	userID := c.Locals("user_id").(string)

	var req CreateResolutionRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	res, appErr := h.service.CreateResolution(c.Context(), tenantID, userID, req)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondCreated(c, res)
}

func (h *Handler) UpdateResolutionStatus(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	userID := c.Locals("user_id").(string)
	resolutionID := c.Params("id")

	var req UpdateResolutionStatusRequest
	if appErr := platform.ParseAndValidate(c, &req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	res, appErr := h.service.UpdateResolutionStatus(c.Context(), tenantID, userID, resolutionID, req)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, res)
}
