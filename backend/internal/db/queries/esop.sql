-- name: GetESOPGrant :one
SELECT * FROM esop_grants WHERE id = $1;

-- name: ListESOPGrantsByOrg :many
SELECT eg.*, u.full_name AS employee_name, sc.name AS share_class_name
FROM esop_grants eg
JOIN users u ON eg.employee_id = u.id
JOIN share_classes sc ON eg.share_class_id = sc.id
WHERE eg.org_id = $1
ORDER BY eg.grant_date DESC
LIMIT $2 OFFSET $3;

-- name: ListESOPGrantsByEmployee :many
SELECT eg.*, sc.name AS share_class_name
FROM esop_grants eg
JOIN share_classes sc ON eg.share_class_id = sc.id
WHERE eg.employee_id = $1
ORDER BY eg.grant_date DESC;

-- name: CreateESOPGrant :one
INSERT INTO esop_grants (org_id, employee_id, share_class_id, total_options, exercise_price, currency, grant_date, cliff_months, vesting_months, expiry_date, status)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- name: UpdateESOPGrantStatus :exec
UPDATE esop_grants SET status = $2 WHERE id = $1;

-- name: CountESOPGrantsByOrg :one
SELECT COUNT(*) FROM esop_grants WHERE org_id = $1;
