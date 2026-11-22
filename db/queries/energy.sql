-- name: CreateEnergyAvailabilityWindow :one
INSERT INTO energy_availability_windows (
    organization_id, facility_id, window_type, starts_at, ends_at, description, source, created_by_user_id
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetEnergyAvailabilityWindowByID :one
SELECT e.*, u.full_name as created_by_name
FROM energy_availability_windows e
LEFT JOIN users u ON e.created_by_user_id = u.id
WHERE e.id = $1 AND e.facility_id = $2;

-- name: ListEnergyAvailabilityWindows :many
SELECT e.*, u.full_name as created_by_name
FROM energy_availability_windows e
LEFT JOIN users u ON e.created_by_user_id = u.id
WHERE e.facility_id = $1
  AND ($2::varchar IS NULL OR e.window_type = $2)
  AND ($3::timestamptz IS NULL OR e.ends_at >= $3)
  AND ($4::timestamptz IS NULL OR e.starts_at <= $4)
ORDER BY e.starts_at ASC
LIMIT $5 OFFSET $6;

-- name: DeleteEnergyAvailabilityWindow :exec
DELETE FROM energy_availability_windows
WHERE id = $1 AND facility_id = $2;
