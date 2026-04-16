package vault

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"

	"github.com/mastercap/backend/config"
	"github.com/mastercap/backend/internal/jobs"
	"github.com/mastercap/backend/internal/platform"
)

// presignedURLExpiry is the default expiry for document download URLs.
const presignedURLExpiry = 15 * time.Minute

// maxUploadSize is the maximum allowed file size (50 MB).
const maxUploadSize = 50 * 1024 * 1024

// Service implements the business logic for the document vault.
type Service struct {
	repo    *Repository
	storage *StorageClient
	search  *SearchClient
	pool    *pgxpool.Pool
	rdb     *redis.Client
	asynq   *asynq.Client
	cfg     *config.Config
}

// NewService creates a new vault service.
// If MinIO credentials are configured, the storage client is initialised eagerly.
// If not, storage operations will fail gracefully with an error.
func NewService(pool *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) *Service {
	svc := &Service{
		repo: NewRepository(pool),
		pool: pool,
		rdb:  rdb,
		cfg:  cfg,
	}

	// Initialise MinIO storage client if credentials are available.
	if cfg.MinIOEndpoint != "" && cfg.MinIORootUser != "" {
		sc, err := NewStorageClient(cfg.MinIOEndpoint, cfg.MinIORootUser, cfg.MinIORootPass, cfg.MinIOBucketDocs)
		if err != nil {
			log.Error().Err(err).Msg("vault: failed to initialise MinIO storage client — file operations will be unavailable")
		} else {
			svc.storage = sc
		}
	}

	// Initialise Typesense search client if configured.
	if cfg.TypesenseHost != "" && cfg.TypesenseAPIKey != "" {
		sc := NewSearchClient(cfg.TypesenseHost, cfg.TypesenseAPIKey)
		if err := sc.EnsureCollection(context.Background()); err != nil {
			log.Error().Err(err).Msg("vault: failed to ensure Typesense collection — search will be unavailable")
		} else {
			svc.search = sc
		}
	}

	// Initialise Asynq client for background job dispatch.
	if cfg.RedisURL != "" {
		opt, err := asynq.ParseRedisURI(cfg.RedisURL)
		if err != nil {
			log.Error().Err(err).Msg("vault: failed to parse Redis URL for Asynq client")
		} else {
			svc.asynq = asynq.NewClient(opt)
		}
	}

	return svc
}

// UploadDocument handles multipart file upload, stores the file in MinIO,
// creates a database record, and enqueues an OCR processing job.
func (s *Service) UploadDocument(
	ctx context.Context,
	tenantID, userID string,
	req UploadDocumentRequest,
	fileHeader *multipart.FileHeader,
) (*Document, *platform.AppError) {
	// Validate file size
	if fileHeader.Size > maxUploadSize {
		return nil, platform.NewValidationError("file size exceeds maximum of 50 MB")
	}

	if s.storage == nil {
		return nil, platform.NewInternalError("file storage is not configured")
	}

	// Open the uploaded file
	file, err := fileHeader.Open()
	if err != nil {
		return nil, platform.NewBadRequestError("failed to read uploaded file")
	}
	defer file.Close()

	// Determine MIME type and file extension
	mimeType := fileHeader.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	ext := strings.TrimPrefix(filepath.Ext(fileHeader.Filename), ".")
	if ext == "" {
		ext = "bin"
	}

	// Generate unique object key
	fileUUID := uuid.New().String()
	objectKey := ObjectKey(tenantID, req.DocumentType, fileUUID, ext)

	// Upload to MinIO
	if err := s.storage.Upload(ctx, objectKey, file, fileHeader.Size, mimeType); err != nil {
		log.Error().Err(err).Str("object_key", objectKey).Msg("vault: MinIO upload failed")
		return nil, platform.NewInternalError("failed to store file")
	}

	// Parse optional linked entity ID
	var linkedEntityID *uuid.UUID
	if req.LinkedEntityID != nil {
		parsed, err := uuid.Parse(*req.LinkedEntityID)
		if err != nil {
			return nil, platform.NewValidationError("invalid linked_entity_id")
		}
		linkedEntityID = &parsed
	}

	uploaderID, _ := uuid.Parse(userID)
	fileSizeBytes := fileHeader.Size

	doc := Document{
		DocumentType:     req.DocumentType,
		Title:            req.Title,
		FilePath:         objectKey,
		FileSizeBytes:    &fileSizeBytes,
		MimeType:         &mimeType,
		ExpiresAt:        req.ExpiresAt,
		LinkedEntityType: req.LinkedEntityType,
		LinkedEntityID:   linkedEntityID,
		UploadedBy:       &uploaderID,
	}

	// Create database record inside a tenant-scoped transaction
	created, txErr := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*Document, error) {
		result, err := s.repo.CreateDocument(ctx, tx, tenantID, doc)
		if err != nil {
			return nil, err
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      tenantID,
			UserID:     userID,
			Action:     "create",
			EntityType: "document",
			EntityID:   result.ID.String(),
			NewValues: map[string]interface{}{
				"document_type": req.DocumentType,
				"title":         req.Title,
				"file_path":     objectKey,
				"file_size":     fileHeader.Size,
			},
		})

		return result, nil
	})
	if txErr != nil {
		// Clean up the uploaded file on DB failure
		if delErr := s.storage.Delete(ctx, objectKey); delErr != nil {
			log.Error().Err(delErr).Str("object_key", objectKey).Msg("vault: failed to clean up orphaned MinIO object")
		}
		log.Error().Err(txErr).Str("tenant_id", tenantID).Msg("vault: create document record failed")
		return nil, platform.ErrInternal
	}

	// Index document in Typesense (non-blocking)
	if s.search != nil {
		go func() {
			if err := s.search.IndexDocument(context.Background(), *created); err != nil {
				log.Error().Err(err).Str("document_id", created.ID.String()).Msg("vault: failed to index document in Typesense")
			}
		}()
	}

	// Enqueue OCR job if the file type is supported
	if IsOCRSupported(mimeType) {
		s.enqueueOCRJob(created.ID.String(), tenantID)
	}

	return created, nil
}

// enqueueOCRJob dispatches an async OCR processing job via Asynq.
func (s *Service) enqueueOCRJob(docID, tenantID string) {
	if s.asynq == nil {
		log.Warn().Msg("vault: Asynq client not configured, skipping OCR job")
		return
	}

	payload, err := json.Marshal(map[string]string{
		"document_id": docID,
		"tenant_id":   tenantID,
	})
	if err != nil {
		log.Error().Err(err).Msg("vault: failed to marshal OCR job payload")
		return
	}

	task := asynq.NewTask(jobs.TypeOCRProcess, payload)
	info, err := s.asynq.Enqueue(task, asynq.MaxRetry(3), asynq.Queue("default"))
	if err != nil {
		log.Error().Err(err).Msg("vault: failed to enqueue OCR job")
		return
	}

	log.Info().
		Str("task_id", info.ID).
		Str("document_id", docID).
		Msg("vault: enqueued OCR processing job")
}

// GetDocument fetches a document by ID and generates a presigned download URL.
func (s *Service) GetDocument(ctx context.Context, tenantID, docID string) (*DocumentResponse, *platform.AppError) {
	resp, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (*DocumentResponse, error) {
		doc, err := s.repo.GetDocument(ctx, tx, docID)
		if err != nil {
			return nil, err
		}

		response := &DocumentResponse{Document: *doc}

		// Generate presigned URL for download
		if s.storage != nil {
			url, err := s.storage.GetPresignedURL(ctx, doc.FilePath, presignedURLExpiry)
			if err != nil {
				log.Error().Err(err).Str("file_path", doc.FilePath).Msg("vault: failed to generate presigned URL")
				// Non-fatal: return document without download URL
			} else {
				response.DownloadURL = url
			}
		}

		return response, nil
	})
	if err != nil {
		if errors.Is(err, ErrDocumentNotFound) {
			return nil, platform.NewNotFoundError("document")
		}
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("vault: get document failed")
		return nil, platform.ErrInternal
	}
	return resp, nil
}

// DeleteDocument removes a document from both MinIO storage and the database.
func (s *Service) DeleteDocument(ctx context.Context, tenantID, userID, docID string) *platform.AppError {
	// First, fetch the document to get its file path
	var filePath string
	err := platform.WithTx(ctx, s.pool, tenantID, func(tx pgx.Tx) error {
		doc, err := s.repo.GetDocument(ctx, tx, docID)
		if err != nil {
			return err
		}
		filePath = doc.FilePath

		// Delete from database
		if err := s.repo.DeleteDocument(ctx, tx, docID); err != nil {
			return err
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      tenantID,
			UserID:     userID,
			Action:     "delete",
			EntityType: "document",
			EntityID:   docID,
			OldValues: map[string]interface{}{
				"document_type": doc.DocumentType,
				"title":         doc.Title,
				"file_path":     doc.FilePath,
			},
		})

		return nil
	})
	if err != nil {
		if errors.Is(err, ErrDocumentNotFound) {
			return platform.NewNotFoundError("document")
		}
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("vault: delete document failed")
		return platform.ErrInternal
	}

	// Delete from MinIO (best-effort; DB record is already removed)
	if s.storage != nil && filePath != "" {
		if err := s.storage.Delete(ctx, filePath); err != nil {
			log.Error().Err(err).
				Str("file_path", filePath).
				Msg("vault: failed to delete file from MinIO — orphaned object")
		}
	}

	// Remove from Typesense index (best-effort)
	if s.search != nil {
		go func() {
			if err := s.search.DeleteDocument(context.Background(), docID); err != nil {
				log.Error().Err(err).Str("document_id", docID).Msg("vault: failed to delete document from Typesense index")
			}
		}()
	}

	return nil
}

// ListDocuments returns a paginated list of documents, optionally filtered by type.
func (s *Service) ListDocuments(ctx context.Context, tenantID string, filter DocumentFilter, page platform.Pagination) ([]Document, int, *platform.AppError) {
	type result struct {
		documents []Document
		total     int
	}

	r, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) (result, error) {
		var docs []Document
		var total int
		var err error

		if filter.DocumentType != nil && *filter.DocumentType != "" {
			docs, err = s.repo.ListDocumentsByType(ctx, tx, tenantID, *filter.DocumentType, page.PerPage, page.Offset())
			if err != nil {
				return result{}, err
			}
			total, err = s.repo.CountDocumentsByType(ctx, tx, tenantID, *filter.DocumentType)
		} else {
			docs, err = s.repo.ListDocuments(ctx, tx, tenantID, page.PerPage, page.Offset())
			if err != nil {
				return result{}, err
			}
			total, err = s.repo.CountDocuments(ctx, tx, tenantID)
		}
		if err != nil {
			return result{}, err
		}

		return result{documents: docs, total: total}, nil
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("vault: list documents failed")
		return nil, 0, platform.ErrInternal
	}
	return r.documents, r.total, nil
}

// ListExpiringDocuments returns documents expiring within the specified number of days.
func (s *Service) ListExpiringDocuments(ctx context.Context, tenantID string, daysAhead int) ([]Document, *platform.AppError) {
	beforeDate := time.Now().AddDate(0, 0, daysAhead)

	docs, err := platform.WithTxResult(ctx, s.pool, tenantID, func(tx pgx.Tx) ([]Document, error) {
		return s.repo.ListExpiringDocuments(ctx, tx, tenantID, beforeDate)
	})
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("vault: list expiring documents failed")
		return nil, platform.ErrInternal
	}
	return docs, nil
}

// VerifyDocument marks a document as verified by the given user.
func (s *Service) VerifyDocument(ctx context.Context, tenantID, userID, docID string) *platform.AppError {
	err := platform.WithTx(ctx, s.pool, tenantID, func(tx pgx.Tx) error {
		if err := s.repo.UpdateDocumentVerification(ctx, tx, docID, userID); err != nil {
			return err
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      tenantID,
			UserID:     userID,
			Action:     "approve",
			EntityType: "document",
			EntityID:   docID,
			NewValues: map[string]interface{}{
				"verified_by": userID,
			},
		})

		return nil
	})
	if err != nil {
		if errors.Is(err, ErrDocumentNotFound) {
			return platform.NewNotFoundError("document")
		}
		log.Error().Err(err).Str("tenant_id", tenantID).Msg("vault: verify document failed")
		return platform.ErrInternal
	}
	return nil
}

// SearchDocuments performs a full-text search across indexed documents.
func (s *Service) SearchDocuments(ctx context.Context, tenantID, query string, filters map[string]string, page platform.Pagination) (*SearchResult, *platform.AppError) {
	if s.search == nil {
		return nil, platform.NewInternalError("search is not configured")
	}

	if query == "" {
		return &SearchResult{
			Hits:       []SearchHit{},
			Found:      0,
			Page:       page.Page,
			TotalPages: 0,
		}, nil
	}

	result, err := s.search.Search(ctx, query, tenantID, filters, page.Page, page.PerPage)
	if err != nil {
		log.Error().Err(err).Str("tenant_id", tenantID).Str("query", query).Msg("vault: search failed")
		return nil, platform.ErrInternal
	}

	return result, nil
}

// Close releases resources held by the service.
func (s *Service) Close() error {
	if s.asynq != nil {
		return s.asynq.Close()
	}
	return nil
}

// formatError wraps an error with additional context for vault operations.
func formatError(op string, err error) error {
	return fmt.Errorf("vault.%s: %w", op, err)
}
