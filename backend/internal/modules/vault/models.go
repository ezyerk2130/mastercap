package vault

import (
	"time"

	"github.com/google/uuid"
)

// --- Domain entities ---

// Document represents a file stored in the document vault.
type Document struct {
	ID               uuid.UUID  `json:"id"`
	OrgID            uuid.UUID  `json:"org_id"`
	DocumentType     string     `json:"document_type"`
	Title            string     `json:"title"`
	FilePath         string     `json:"file_path"`
	FileSizeBytes    *int64     `json:"file_size_bytes,omitempty"`
	MimeType         *string    `json:"mime_type,omitempty"`
	OCRText          *string    `json:"ocr_text,omitempty"`
	IsStamped        bool       `json:"is_stamped"`
	StampDate        *string    `json:"stamp_date,omitempty"`
	ExpiresAt        *string    `json:"expires_at,omitempty"`
	LinkedEntityType *string    `json:"linked_entity_type,omitempty"`
	LinkedEntityID   *uuid.UUID `json:"linked_entity_id,omitempty"`
	UploadedBy       *uuid.UUID `json:"uploaded_by,omitempty"`
	VerifiedBy       *uuid.UUID `json:"verified_by,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

// --- Request types ---

// UploadDocumentRequest contains the metadata for a document upload.
// The file itself comes via multipart form data.
type UploadDocumentRequest struct {
	DocumentType     string  `json:"document_type" form:"document_type" validate:"required,oneof=memarts certificate resolution share_cert license tax_clearance form_14b other"`
	Title            string  `json:"title" form:"title" validate:"required,min=1,max=500"`
	LinkedEntityType *string `json:"linked_entity_type" form:"linked_entity_type" validate:"omitempty,oneof=shareholder director resolution transaction"`
	LinkedEntityID   *string `json:"linked_entity_id" form:"linked_entity_id" validate:"omitempty,uuid"`
	ExpiresAt        *string `json:"expires_at" form:"expires_at" validate:"omitempty"`
}

// VerifyDocumentRequest marks a document as verified by a user.
type VerifyDocumentRequest struct {
	DocumentID string `json:"document_id" validate:"required,uuid"`
}

// --- Filter types ---

// DocumentFilter holds optional filters for listing documents.
type DocumentFilter struct {
	DocumentType *string `json:"document_type" query:"document_type"`
	Search       *string `json:"search" query:"search"`
}

// --- Response types ---

// DocumentResponse wraps a document with an optional presigned download URL.
type DocumentResponse struct {
	Document
	DownloadURL string `json:"download_url,omitempty"`
}

// DocumentListResponse wraps a list of documents for API responses.
type DocumentListResponse struct {
	Documents []Document `json:"documents"`
}

// ExpiringDocumentAlert represents a document that is approaching or past its expiry date.
type ExpiringDocumentAlert struct {
	DocumentID   uuid.UUID `json:"document_id"`
	Title        string    `json:"title"`
	DocumentType string    `json:"document_type"`
	ExpiresAt    string    `json:"expires_at"`
	DaysUntil    int       `json:"days_until_expiry"`
}
