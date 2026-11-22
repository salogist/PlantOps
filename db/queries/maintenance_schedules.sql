-- name: CreateMaintenanceSchedule :one
INSERT INTO maintenance_schedules (
    organization_id, facility_id, asset_id, title, description,
    interval_type, interval_value, next_due_at, status
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetMaintenanceScheduleByID :one
SELECT s.*, a.name as asset_name, a.asset_code
FROM maintenance_schedules s
JOIN assets a ON s.asset_id = a.id
WHERE s.id = $1 AND s.facility_id = $2;

-- name: ListMaintenanceSchedules :many
SELECT s.*, a.name as asset_name, a.asset_code
FROM maintenance_schedules s
JOIN assets a ON s.asset_id = a.id
WHERE s.facility_id = $1
  AND ($2::uuid IS NULL OR s.asset_id = $2)
  AND ($3::varchar IS NULL OR s.status = $3)
ORDER BY s.next_due_at ASC
LIMIT $4 OFFSET $5;

-- name: UpdateMaintenanceScheduleNextDue :one
UPDATE maintenance_schedules
SET next_due_at = $3, updated_at = NOW()
WHERE id = $1 AND facility_id = $2
RETURNING *;

-- name: UpdateMaintenanceScheduleStatus :one
UPDATE maintenance_schedules
SET status = $3, updated_at = NOW()
WHERE id = $1 AND facility_id = $2
RETURNING *;
