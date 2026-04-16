-- name: GetDirector :one
SELECT * FROM directors WHERE id = $1;

-- name: ListDirectorsByOrg :many
SELECT * FROM directors WHERE org_id = $1 AND resigned_date IS NULL ORDER BY appointed_date;

-- name: ListAllDirectorsByOrg :many
SELECT * FROM directors WHERE org_id = $1 ORDER BY appointed_date;

-- name: CreateDirector :one
INSERT INTO directors (org_id, user_id, full_name, director_type, appointed_date, nationality, id_number, is_chairman)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: UpdateDirectorResignation :exec
UPDATE directors SET resigned_date = $2 WHERE id = $1;

-- name: GetBoardCommittee :one
SELECT * FROM board_committees WHERE id = $1;

-- name: ListCommitteesByOrg :many
SELECT * FROM board_committees WHERE org_id = $1 ORDER BY name;

-- name: CreateBoardCommittee :one
INSERT INTO board_committees (org_id, name) VALUES ($1, $2) RETURNING *;

-- name: AddCommitteeMember :exec
INSERT INTO committee_members (committee_id, director_id, role) VALUES ($1, $2, $3)
ON CONFLICT (committee_id, director_id) DO UPDATE SET role = $3;

-- name: ListCommitteeMembers :many
SELECT cm.*, d.full_name, d.director_type
FROM committee_members cm
JOIN directors d ON cm.director_id = d.id
WHERE cm.committee_id = $1
ORDER BY cm.role, d.full_name;

-- name: GetResolution :one
SELECT * FROM board_resolutions WHERE id = $1;

-- name: ListResolutionsByOrg :many
SELECT * FROM board_resolutions WHERE org_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: CreateResolution :one
INSERT INTO board_resolutions (org_id, resolution_type, title, body_en, body_sw, passed_date, status, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: UpdateResolutionStatus :exec
UPDATE board_resolutions SET status = $2, passed_date = $3 WHERE id = $1;
