-- name: GetComplianceItem :one
SELECT * FROM compliance_items WHERE id = $1;

-- name: ListComplianceItemsByOrg :many
SELECT * FROM compliance_items WHERE org_id = $1 ORDER BY due_date;

-- name: ListUpcomingCompliance :many
SELECT * FROM compliance_items
WHERE org_id = $1 AND due_date <= $2 AND status IN ('pending', 'overdue')
ORDER BY due_date;

-- name: CreateComplianceItem :one
INSERT INTO compliance_items (org_id, item_type, due_date, status)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpdateComplianceStatus :exec
UPDATE compliance_items SET status = $2 WHERE id = $1;

-- name: UpdateComplianceAlertSent :exec
UPDATE compliance_items SET last_alert_sent = NOW() WHERE id = $1;

-- name: ListOverdueCompliance :many
SELECT ci.*, o.name AS org_name
FROM compliance_items ci
JOIN organizations o ON ci.org_id = o.id
WHERE ci.status = 'pending' AND ci.due_date < NOW()
ORDER BY ci.due_date;
