package vault

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mastercap/backend/config"
	"github.com/mastercap/backend/internal/platform"
)

// Handler exposes HTTP endpoints for the document vault.
type Handler struct {
	service *Service
	cfg     *config.Config
}

// RegisterRoutes wires up all vault HTTP routes on the given router group.
func RegisterRoutes(router fiber.Router, pool *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) {
	svc := NewService(pool, rdb, cfg)
	h := &Handler{service: svc, cfg: cfg}

	router.Get("/vault/documents", h.ListDocuments)
	router.Get("/vault/search", h.SearchDocuments)
	router.Post("/vault/upload", h.UploadDocument)
	router.Get("/vault/documents/:docId", h.GetDocument)
	router.Delete("/vault/documents/:docId", h.DeleteDocument)
	router.Post("/vault/documents/:docId/verify", h.VerifyDocument)
	router.Get("/vault/expiring", h.ListExpiringDocuments)
}

// ListDocuments returns a paginated list of documents, with optional type filter.
func (h *Handler) ListDocuments(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	page := platform.ParsePagination(c)

	var filter DocumentFilter
	if dt := c.Query("document_type"); dt != "" {
		filter.DocumentType = &dt
	}
	if q := c.Query("search"); q != "" {
		filter.Search = &q
	}

	docs, total, appErr := h.service.ListDocuments(c.Context(), tenantID, filter, page)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	page.Total = total
	return platform.RespondPaginated(c, docs, page)
}

// UploadDocument handles multipart file upload with metadata.
func (h *Handler) UploadDocument(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	userID := c.Locals("user_id").(string)

	// Parse multipart form fields into the request struct
	var req UploadDocumentRequest
	req.DocumentType = c.FormValue("document_type")
	req.Title = c.FormValue("title")

	if let := c.FormValue("linked_entity_type"); let != "" {
		req.LinkedEntityType = &let
	}
	if lei := c.FormValue("linked_entity_id"); lei != "" {
		req.LinkedEntityID = &lei
	}
	if ea := c.FormValue("expires_at"); ea != "" {
		req.ExpiresAt = &ea
	}

	// Validate the parsed request
	if appErr := platform.ValidateStruct(&req); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	// Extract the uploaded file
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return platform.RespondError(c, platform.NewBadRequestError("file is required"))
	}

	doc, appErr := h.service.UploadDocument(c.Context(), tenantID, userID, req, fileHeader)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondCreated(c, doc)
}

// GetDocument returns a single document with a presigned download URL.
func (h *Handler) GetDocument(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	docID := c.Params("docId")

	doc, appErr := h.service.GetDocument(c.Context(), tenantID, docID)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, doc)
}

// DeleteDocument removes a document from storage and the database.
func (h *Handler) DeleteDocument(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	userID := c.Locals("user_id").(string)
	docID := c.Params("docId")

	if appErr := h.service.DeleteDocument(c.Context(), tenantID, userID, docID); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondNoContent(c)
}

// VerifyDocument marks a document as verified by the current user.
func (h *Handler) VerifyDocument(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	userID := c.Locals("user_id").(string)
	docID := c.Params("docId")

	if appErr := h.service.VerifyDocument(c.Context(), tenantID, userID, docID); appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, fiber.Map{"verified": true})
}

// SearchDocuments performs a full-text search across indexed vault documents.
func (h *Handler) SearchDocuments(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	page := platform.ParsePagination(c)

	query := c.Query("q")
	if query == "" {
		return platform.RespondError(c, platform.NewValidationError("query parameter 'q' is required"))
	}

	filters := make(map[string]string)
	if dt := c.Query("document_type"); dt != "" {
		filters["document_type"] = dt
	}

	result, appErr := h.service.SearchDocuments(c.Context(), tenantID, query, filters, page)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, result)
}

// ListExpiringDocuments returns documents expiring within the specified number of days.
func (h *Handler) ListExpiringDocuments(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)

	daysAhead := 30 // default: 30 days
	if d := c.Query("days"); d != "" {
		parsed, err := strconv.Atoi(d)
		if err != nil || parsed < 1 || parsed > 365 {
			return platform.RespondError(c, platform.NewValidationError("days must be between 1 and 365"))
		}
		daysAhead = parsed
	}

	docs, appErr := h.service.ListExpiringDocuments(c.Context(), tenantID, daysAhead)
	if appErr != nil {
		return platform.RespondError(c, appErr)
	}

	return platform.RespondOK(c, docs)
}
