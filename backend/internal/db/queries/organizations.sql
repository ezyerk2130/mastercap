-- name: GetOrganization :one
SELECT * FROM organizations WHERE id = $1;

-- name: ListOrganizations :many
SELECT * FROM organizations ORDER BY created_at DESC LIMIT $1 OFFSET $2;

-- name: CreateOrganization :one
INSERT INTO organizations (name, brela_number, tin_number, incorporation_date, share_capital, currency, status, plan)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: UpdateOrganization :one
UPDATE organizations
SET name = $2, brela_number = $3, tin_number = $4, share_capital = $5, currency = $6, status = $7, plan = $8, updated_at = NOW()
WHERE id = $1
RETURNING *;
