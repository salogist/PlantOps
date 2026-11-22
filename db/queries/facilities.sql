-- name: CreateFacility :one
INSERT INTO facilities (organization_id, name, code, time_zone, status)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetFacilityByID :one
SELECT * FROM facilities
WHERE id = $1 AND organization_id = $2;

-- name: GetFacilityByIDOnly :one
SELECT * FROM facilities
WHERE id = $1;

-- name: GetFacilityByCode :one
SELECT * FROM facilities
WHERE organization_id = $1 AND code = $2;

-- name: ListFacilitiesByOrg :many
SELECT * FROM facilities
WHERE organization_id = $1 AND status != 'archived'
ORDER BY name ASC;

-- name: UpdateFacility :one
UPDATE facilities
SET name = $3, code = $4, time_zone = $5, status = $6, updated_at = NOW()
WHERE id = $1 AND organization_id = $2
RETURNING *;
