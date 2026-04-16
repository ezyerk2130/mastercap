-- name: CreateAuditLog :exec
INSERT INTO audit_log (org_id, user_id, action, entity_type, entity_id, old_values, new_values, ip_address, user_agent)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: ListAuditLogByOrg :many
SELECT * FROM audit_log WHERE org_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: ListAuditLogByEntity :many
SELECT * FROM audit_log WHERE entity_type = $1 AND entity_id = $2 ORDER BY created_at DESC LIMIT $3 OFFSET $4;

-- name: CountAuditLogByOrg :one
SELECT COUNT(*) FROM audit_log WHERE org_id = $1;
