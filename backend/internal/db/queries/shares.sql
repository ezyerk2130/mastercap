-- name: GetShareClass :one
SELECT * FROM share_classes WHERE id = $1;

-- name: ListShareClassesByOrg :many
SELECT * FROM share_classes WHERE org_id = $1 ORDER BY name;

-- name: CreateShareClass :one
INSERT INTO share_classes (org_id, name, votes_per_share, liquidation_preference, par_value, currency)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetShareholder :one
SELECT * FROM shareholders WHERE id = $1;

-- name: ListShareholdersByOrg :many
SELECT * FROM shareholders WHERE org_id = $1 ORDER BY full_name LIMIT $2 OFFSET $3;

-- name: CreateShareholder :one
INSERT INTO shareholders (org_id, user_id, full_name, shareholder_type, id_number, tin_number, nationality, address, email, is_ubo, ubo_percentage)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- name: CountShareholdersByOrg :one
SELECT COUNT(*) FROM shareholders WHERE org_id = $1;

-- name: CreateShareTransaction :one
INSERT INTO share_transactions (org_id, transaction_type, share_class_id, from_shareholder_id, to_shareholder_id, quantity, price_per_share, currency, exchange_rate, transaction_date, resolution_id, stamp_duty_paid, stamp_duty_amount, gepg_control_number, notes, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
RETURNING *;

-- name: ListShareTransactionsByOrg :many
SELECT * FROM share_transactions WHERE org_id = $1 ORDER BY transaction_date DESC, created_at DESC LIMIT $2 OFFSET $3;

-- name: CountShareTransactionsByOrg :one
SELECT COUNT(*) FROM share_transactions WHERE org_id = $1;

-- Cap table computation: derive current shareholdings from the immutable ledger
-- name: GetCapTable :many
SELECT
  sh.id AS shareholder_id,
  sh.full_name,
  sh.shareholder_type,
  sh.is_ubo,
  sc.id AS share_class_id,
  sc.name AS share_class_name,
  COALESCE(SUM(CASE
    WHEN st.to_shareholder_id = sh.id THEN st.quantity
    WHEN st.from_shareholder_id = sh.id THEN -st.quantity
    ELSE 0
  END), 0) AS total_shares,
  sc.par_value,
  sc.currency
FROM shareholders sh
CROSS JOIN share_classes sc
LEFT JOIN share_transactions st ON
  st.share_class_id = sc.id AND
  (st.to_shareholder_id = sh.id OR st.from_shareholder_id = sh.id) AND
  st.org_id = $1
WHERE sh.org_id = $1 AND sc.org_id = $1
GROUP BY sh.id, sh.full_name, sh.shareholder_type, sh.is_ubo, sc.id, sc.name, sc.par_value, sc.currency
HAVING COALESCE(SUM(CASE
    WHEN st.to_shareholder_id = sh.id THEN st.quantity
    WHEN st.from_shareholder_id = sh.id THEN -st.quantity
    ELSE 0
  END), 0) > 0
ORDER BY total_shares DESC;

-- name: GetCapTableHistory :many
SELECT
  st.*,
  from_sh.full_name AS from_name,
  to_sh.full_name AS to_name,
  sc.name AS share_class_name
FROM share_transactions st
LEFT JOIN shareholders from_sh ON st.from_shareholder_id = from_sh.id
LEFT JOIN shareholders to_sh ON st.to_shareholder_id = to_sh.id
LEFT JOIN share_classes sc ON st.share_class_id = sc.id
WHERE st.org_id = $1
ORDER BY st.transaction_date DESC, st.created_at DESC
LIMIT $2 OFFSET $3;
