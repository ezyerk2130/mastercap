-- name: GetOnboardingCase :one
SELECT oc.*, o.name AS org_name
FROM onboarding_cases oc
JOIN organizations o ON oc.org_id = o.id
WHERE oc.id = $1;

-- name: ListOnboardingCases :many
SELECT oc.*, o.name AS org_name, u.full_name AS assigned_name
FROM onboarding_cases oc
JOIN organizations o ON oc.org_id = o.id
LEFT JOIN users u ON oc.assigned_to = u.id
ORDER BY oc.updated_at DESC;

-- name: ListOnboardingCasesByStage :many
SELECT oc.*, o.name AS org_name, u.full_name AS assigned_name
FROM onboarding_cases oc
JOIN organizations o ON oc.org_id = o.id
LEFT JOIN users u ON oc.assigned_to = u.id
WHERE oc.stage = $1
ORDER BY oc.updated_at DESC;

-- name: CreateOnboardingCase :one
INSERT INTO onboarding_cases (org_id, stage, assigned_to, notes)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpdateOnboardingStage :exec
UPDATE onboarding_cases SET stage = $2, updated_at = NOW() WHERE id = $1;

-- name: UpdateOnboardingAssignment :exec
UPDATE onboarding_cases SET assigned_to = $2, updated_at = NOW() WHERE id = $1;
