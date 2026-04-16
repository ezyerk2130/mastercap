-- name: GetDocument :one
SELECT * FROM documents WHERE id = $1;

-- name: ListDocumentsByOrg :many
SELECT * FROM documents WHERE org_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: ListDocumentsByType :many
SELECT * FROM documents WHERE org_id = $1 AND document_type = $2 ORDER BY created_at DESC LIMIT $3 OFFSET $4;

-- name: CountDocumentsByOrg :one
SELECT COUNT(*) FROM documents WHERE org_id = $1;

-- name: CreateDocument :one
INSERT INTO documents (org_id, document_type, title, file_path, file_size_bytes, mime_type, linked_entity_type, linked_entity_id, uploaded_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: UpdateDocumentOCR :exec
UPDATE documents SET ocr_text = $2 WHERE id = $1;

-- name: UpdateDocumentVerification :exec
UPDATE documents SET verified_by = $2 WHERE id = $1;

-- name: DeleteDocument :exec
DELETE FROM documents WHERE id = $1;

-- name: ListExpiringDocuments :many
SELECT * FROM documents
WHERE org_id = $1 AND expires_at IS NOT NULL AND expires_at <= $2
ORDER BY expires_at;
