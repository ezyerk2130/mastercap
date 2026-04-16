package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/rs/zerolog/log"

	"github.com/mastercap/backend/config"
	"github.com/mastercap/backend/internal/platform"
)

// ocrSupportedMimeTypes lists MIME types eligible for OCR processing.
// Mirrors vault.SupportedOCRMimeTypes — duplicated here to avoid an import cycle.
var ocrSupportedMimeTypes = map[string]bool{
	"application/pdf": true,
	"image/png":       true,
	"image/jpeg":      true,
	"image/tiff":      true,
	"image/bmp":       true,
}

// OCRPayload is the task payload for an OCR processing job.
type OCRPayload struct {
	DocumentID string `json:"document_id"`
	TenantID   string `json:"tenant_id"`
}

// OCRProcessor downloads a document from MinIO, checks whether it is
// OCR-eligible, and updates the document record with the result.
type OCRProcessor struct {
	pool *pgxpool.Pool
	cfg  *config.Config
}

// NewOCRProcessor creates a new OCRProcessor.
func NewOCRProcessor(pool *pgxpool.Pool, cfg *config.Config) *OCRProcessor {
	return &OCRProcessor{pool: pool, cfg: cfg}
}

// Handle is invoked by Asynq when an ocr:process task fires.
func (p *OCRProcessor) Handle(ctx context.Context, t *asynq.Task) error {
	var payload OCRPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("ocr: unmarshal payload: %w", err)
	}

	lg := log.With().
		Str("document_id", payload.DocumentID).
		Str("tenant_id", payload.TenantID).
		Logger()

	lg.Info().Msg("ocr: job started")

	// 1. Fetch document metadata inside a tenant-scoped transaction.
	type docMeta struct {
		FilePath string
		MimeType *string
	}

	meta, err := platform.WithTxResult(ctx, p.pool, payload.TenantID, func(tx pgx.Tx) (docMeta, error) {
		var m docMeta
		err := tx.QueryRow(ctx,
			`SELECT file_path, mime_type FROM documents WHERE id = $1`,
			payload.DocumentID,
		).Scan(&m.FilePath, &m.MimeType)
		if err != nil {
			return m, fmt.Errorf("ocr: fetch document metadata: %w", err)
		}
		return m, nil
	})
	if err != nil {
		return fmt.Errorf("ocr: get document: %w", err)
	}

	// 2. Check if MIME type is OCR-supported.
	mimeType := ""
	if meta.MimeType != nil {
		mimeType = *meta.MimeType
	}

	if !ocrSupportedMimeTypes[mimeType] {
		lg.Info().Str("mime_type", mimeType).Msg("ocr: unsupported mime type, skipping")
		return nil
	}

	// 3. Initialize MinIO client and download the file.
	minioClient, err := minio.New(p.cfg.MinIOEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(p.cfg.MinIORootUser, p.cfg.MinIORootPass, ""),
		Secure: false,
	})
	if err != nil {
		return fmt.Errorf("ocr: create minio client: %w", err)
	}

	obj, err := minioClient.GetObject(ctx, p.cfg.MinIOBucketDocs, meta.FilePath, minio.GetObjectOptions{})
	if err != nil {
		return fmt.Errorf("ocr: download file %q: %w", meta.FilePath, err)
	}
	defer obj.Close()

	// Verify the object is accessible.
	if _, err := obj.Stat(); err != nil {
		return fmt.Errorf("ocr: stat file %q: %w", meta.FilePath, err)
	}

	// 4. Write to a temp file (Tesseract would consume this in production).
	tmpFile, err := os.CreateTemp("", "ocr-*")
	if err != nil {
		return fmt.Errorf("ocr: create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	if _, err := io.Copy(tmpFile, obj); err != nil {
		tmpFile.Close()
		return fmt.Errorf("ocr: write temp file: %w", err)
	}
	tmpFile.Close()

	lg.Info().
		Str("mime_type", mimeType).
		Str("temp_path", tmpPath).
		Msg("ocr: file downloaded, OCR engine would process here")

	// 5. In production, Tesseract / gosseract would run against tmpPath.
	//    For now, set a placeholder indicating the file was processed.
	ocrText := fmt.Sprintf("[OCR pending] Document %s downloaded and validated. MIME type: %s. Awaiting Tesseract integration.", payload.DocumentID, mimeType)

	// 6. Update the document record with the OCR result.
	if err := platform.WithTx(ctx, p.pool, payload.TenantID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`UPDATE documents SET ocr_text = $2 WHERE id = $1`,
			payload.DocumentID, ocrText,
		)
		if err != nil {
			return fmt.Errorf("ocr: update ocr_text: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("ocr: document %s not found for update", payload.DocumentID)
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      payload.TenantID,
			Action:     "update",
			EntityType: "document",
			EntityID:   payload.DocumentID,
			NewValues:  map[string]interface{}{"ocr_text": "processed"},
		})

		return nil
	}); err != nil {
		return fmt.Errorf("ocr: persist result: %w", err)
	}

	lg.Info().Msg("ocr: job completed successfully")
	return nil
}
