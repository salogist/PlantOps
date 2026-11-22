-- name: CreateFacilityShift :one
INSERT INTO facility_shifts (
    organization_id, facility_id, name, starts_at_local, ends_at_local, time_zone, status
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetFacilityShiftByID :one
SELECT * FROM facility_shifts
WHERE id = $1 AND facility_id = $2;

-- name: ListFacilityShifts :many
SELECT * FROM facility_shifts
WHERE facility_id = $1 AND status != 'inactive'
ORDER BY starts_at_local ASC;

-- name: UpdateFacilityShift :one
UPDATE facility_shifts
SET name = $3, starts_at_local = $4, ends_at_local = $5, time_zone = $6, status = $7, updated_at = NOW()
WHERE id = $1 AND facility_id = $2
RETURNING *;

-- name: DeleteFacilityShift :exec
DELETE FROM facility_shifts
WHERE id = $1 AND facility_id = $2;
