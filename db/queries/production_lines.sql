-- name: CreateProductionLine :one
INSERT INTO production_lines (organization_id, facility_id, name, code, status)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetProductionLineByID :one
SELECT * FROM production_lines
WHERE id = $1 AND facility_id = $2;

-- name: ListProductionLinesByFacility :many
SELECT * FROM production_lines
WHERE facility_id = $1 AND status != 'archived'
ORDER BY name ASC;

-- name: UpdateProductionLine :one
UPDATE production_lines
SET name = $3, code = $4, status = $5, updated_at = NOW()
WHERE id = $1 AND facility_id = $2
RETURNING *;
