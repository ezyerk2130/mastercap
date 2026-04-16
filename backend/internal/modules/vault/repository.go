package vault

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrDocumentNotFound = errors.New("document not found")
)

// Repository handles all database operations for the vault module.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates a new vault repository.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// documentColumns is the standard SELECT column list for the documents table.
const documentColumns = `id, org_id, document_type, title, file_path, file_size_bytes, mime_type,
	ocr_text, is_stamped, stamp_date, expires_at, linked_entity_type, linked_entity_id,
	uploaded_by, verified_by, created_at`

// scanDocument scans a single row into a Document struct.
func scanDocument(row pgx.Row) (*Document, error) {
	var doc Document
	err := row.Scan(
		&doc.ID, &doc.OrgID, &doc.DocumentType, &doc.Title, &doc.FilePath,
		&doc.FileSizeBytes, &doc.MimeType, &doc.OCRText, &doc.IsStamped,
		&doc.StampDate, &doc.ExpiresAt, &doc.LinkedEntityType, &doc.LinkedEntityID,
		&doc.UploadedBy, &doc.VerifiedBy, &doc.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

// scanDocuments scans multiple rows into a slice of Document structs.
func scanDocuments(rows pgx.Rows) ([]Document, error) {
	var docs []Document
	for rows.Next() {
		var doc Document
		if err := rows.Scan(
			&doc.ID, &doc.OrgID, &doc.DocumentType, &doc.Title, &doc.FilePath,
			&doc.FileSizeBytes, &doc.MimeType, &doc.OCRText, &doc.IsStamped,
			&doc.StampDate, &doc.ExpiresAt, &doc.LinkedEntityType, &doc.LinkedEntityID,
			&doc.UploadedBy, &doc.VerifiedBy, &doc.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan document: %w", err)
		}
		docs = append(docs, doc)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate documents: %w", err)
	}
	return docs, nil
}

// ListDocuments returns a paginated list of all documents for the organisation.
func (r *Repository) ListDocuments(ctx context.Context, tx pgx.Tx, orgID string, limit, offset int) ([]Document, error) {
	rows, err := tx.Query(ctx,
		fmt.Sprintf(`SELECT %s FROM documents WHERE org_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, documentColumns),
		orgID, limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}
	defer rows.Close()

	return scanDocuments(rows)
}

// ListDocumentsByType returns a paginated list of documents filtered by document_type.
func (r *Repository) ListDocumentsByType(ctx context.Context, tx pgx.Tx, orgID, docType string, limit, offset int) ([]Document, error) {
	rows, err := tx.Query(ctx,
		fmt.Sprintf(`SELECT %s FROM documents WHERE org_id = $1 AND document_type = $2 ORDER BY created_at DESC LIMIT $3 OFFSET $4`, documentColumns),
		orgID, docType, limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("list documents by type: %w", err)
	}
	defer rows.Close()

	return scanDocuments(rows)
}

// CountDocuments returns the total number of documents for an organisation.
func (r *Repository) CountDocuments(ctx context.Context, tx pgx.Tx, orgID string) (int, error) {
	var count int
	err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM documents WHERE org_id = $1`, orgID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count documents: %w", err)
	}
	return count, nil
}

// CountDocumentsByType returns the total number of documents of a specific type for an organisation.
func (r *Repository) CountDocumentsByType(ctx context.Context, tx pgx.Tx, orgID, docType string) (int, error) {
	var count int
	err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM documents WHERE org_id = $1 AND document_type = $2`, orgID, docType,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count documents by type: %w", err)
	}
	return count, nil
}

// GetDocument returns a single document by ID.
func (r *Repository) GetDocument(ctx context.Context, tx pgx.Tx, id string) (*Document, error) {
	row := tx.QueryRow(ctx,
		fmt.Sprintf(`SELECT %s FROM documents WHERE id = $1`, documentColumns), id,
	)

	doc, err := scanDocument(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrDocumentNotFound
		}
		return nil, fmt.Errorf("get document: %w", err)
	}
	return doc, nil
}

// CreateDocument inserts a new document record and returns the created document.
func (r *Repository) CreateDocument(ctx context.Context, tx pgx.Tx, orgID string, doc Document) (*Document, error) {
	var result Document
	err := tx.QueryRow(ctx,
		`INSERT INTO documents (org_id, document_type, title, file_path, file_size_bytes, mime_type,
			expires_at, linked_entity_type, linked_entity_id, uploaded_by)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		 RETURNING `+documentColumns,
		orgID, doc.DocumentType, doc.Title, doc.FilePath, doc.FileSizeBytes, doc.MimeType,
		doc.ExpiresAt, doc.LinkedEntityType, doc.LinkedEntityID, doc.UploadedBy,
	).Scan(
		&result.ID, &result.OrgID, &result.DocumentType, &result.Title, &result.FilePath,
		&result.FileSizeBytes, &result.MimeType, &result.OCRText, &result.IsStamped,
		&result.StampDate, &result.ExpiresAt, &result.LinkedEntityType, &result.LinkedEntityID,
		&result.UploadedBy, &result.VerifiedBy, &result.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create document: %w", err)
	}
	return &result, nil
}

// UpdateDocumentOCR sets the OCR-extracted text for a document.
func (r *Repository) UpdateDocumentOCR(ctx context.Context, tx pgx.Tx, docID, ocrText string) error {
	tag, err := tx.Exec(ctx,
		`UPDATE documents SET ocr_text = $2 WHERE id = $1`, docID, ocrText,
	)
	if err != nil {
		return fmt.Errorf("update document OCR: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrDocumentNotFound
	}
	return nil
}

// UpdateDocumentVerification marks a document as verified by the given user.
func (r *Repository) UpdateDocumentVerification(ctx context.Context, tx pgx.Tx, docID, verifiedBy string) error {
	tag, err := tx.Exec(ctx,
		`UPDATE documents SET verified_by = $2 WHERE id = $1`, docID, verifiedBy,
	)
	if err != nil {
		return fmt.Errorf("update document verification: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrDocumentNotFound
	}
	return nil
}

// DeleteDocument removes a document record from the database.
func (r *Repository) DeleteDocument(ctx context.Context, tx pgx.Tx, id string) error {
	tag, err := tx.Exec(ctx,
		`DELETE FROM documents WHERE id = $1`, id,
	)
	if err != nil {
		return fmt.Errorf("delete document: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrDocumentNotFound
	}
	return nil
}

// ListExpiringDocuments returns all documents expiring before the given date.
func (r *Repository) ListExpiringDocuments(ctx context.Context, tx pgx.Tx, orgID string, beforeDate time.Time) ([]Document, error) {
	rows, err := tx.Query(ctx,
		fmt.Sprintf(`SELECT %s FROM documents
		 WHERE org_id = $1 AND expires_at IS NOT NULL AND expires_at <= $2
		 ORDER BY expires_at ASC`, documentColumns),
		orgID, beforeDate,
	)
	if err != nil {
		return nil, fmt.Errorf("list expiring documents: %w", err)
	}
	defer rows.Close()

	return scanDocuments(rows)
}
