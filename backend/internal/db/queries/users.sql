-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: ListUsersByOrg :many
SELECT * FROM users WHERE org_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: CreateUser :one
INSERT INTO users (org_id, email, password_hash, full_name, phone, nida_number, role, is_internal)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: UpdateUserLastLogin :exec
UPDATE users SET last_login = NOW() WHERE id = $1;

-- name: UpdateUserMFA :exec
UPDATE users SET mfa_secret = $2, mfa_enabled = $3 WHERE id = $1;
