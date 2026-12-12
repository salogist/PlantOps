-- name: CreateDowntimeEvent :one
INSERT INTO downtime_events (
    organization_id, facility_id, asset_id, production_line_id,
    category, description, started_at, ended_at, status, reported_by_user_id
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: GetDowntimeEventByID :one
SELECT d.*, 
       a.name as asset_name, a.asset_code,
       p.name as production_line_name,
       u.full_name as reported_by_name
FROM downtime_events d
LEFT JOIN assets a ON d.asset_id = a.id
LEFT JOIN production_lines p ON d.production_line_id = p.id
LEFT JOIN users u ON d.reported_by_user_id = u.id
WHERE d.id = $1 AND d.facility_id = $2;

-- name: GetOpenDowntimeForAsset :one
SELECT * FROM downtime_events
WHERE facility_id = $1 AND asset_id = $2 AND status = 'open'
LIMIT 1;

-- name: ListDowntimeEvents :many
SELECT d.*, 
       a.name as asset_name, a.asset_code,
       p.name as production_line_name,
       u.full_name as reported_by_name
FROM downtime_events d
LEFT JOIN assets a ON d.asset_id = a.id
LEFT JOIN production_lines p ON d.production_line_id = p.id
LEFT JOIN users u ON d.reported_by_user_id = u.id
WHERE d.facility_id = $1
  AND ($2::uuid IS NULL OR d.asset_id = $2)
  AND ($3::uuid IS NULL OR d.production_line_id = $3)
  AND ($4::varchar IS NULL OR $4 = '' OR d.status = $4)
  AND ($5::varchar IS NULL OR $5 = '' OR d.category = $5)
  AND ($6::timestamptz IS NULL OR d.started_at >= $6)
  AND ($7::timestamptz IS NULL OR d.started_at <= $7)
ORDER BY d.started_at DESC, d.id DESC
LIMIT $8 OFFSET $9;

-- name: CountDowntimeEvents :one
SELECT COUNT(*) FROM downtime_events d
WHERE d.facility_id = $1
  AND ($2::uuid IS NULL OR d.asset_id = $2)
  AND ($3::uuid IS NULL OR d.production_line_id = $3)
  AND ($4::varchar IS NULL OR $4 = '' OR d.status = $4)
  AND ($5::varchar IS NULL OR $5 = '' OR d.category = $5)
  AND ($6::timestamptz IS NULL OR d.started_at >= $6)
  AND ($7::timestamptz IS NULL OR d.started_at <= $7);

-- name: ResolveDowntimeEvent :one
UPDATE downtime_events
SET status = 'resolved',
    ended_at = $3,
    resolved_by_user_id = $4,
    updated_at = NOW()
WHERE id = $1 AND facility_id = $2 AND status = 'open'
RETURNING *;

-- name: CancelDowntimeEvent :one
UPDATE downtime_events
SET status = 'cancelled',
    ended_at = COALESCE(ended_at, NOW()),
    updated_at = NOW()
WHERE id = $1 AND facility_id = $2 AND status != 'cancelled'
RETURNING *;

-- name: ListDowntimeEventsCursor :many
SELECT d.*, a.asset_code, a.name as asset_name, p.name as production_line_name
FROM downtime_events d
LEFT JOIN assets a ON d.asset_id = a.id
LEFT JOIN production_lines p ON d.production_line_id = p.id
WHERE d.facility_id = $1
  AND ($2::timestamptz IS NULL OR (d.started_at, d.id) < ($2, $3))
ORDER BY d.started_at DESC, d.id DESC
LIMIT $4;
