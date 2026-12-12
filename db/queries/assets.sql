-- name: CreateAsset :one
INSERT INTO assets (
    organization_id, facility_id, production_line_id, asset_code, name,
    asset_type, manufacturer, model, serial_number, commissioning_date, status
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- name: GetAssetByID :one
SELECT a.*, p.name as production_line_name
FROM assets a
LEFT JOIN production_lines p ON a.production_line_id = p.id
WHERE a.id = $1 AND a.facility_id = $2;

-- name: GetAssetByCode :one
SELECT * FROM assets
WHERE facility_id = $1 AND asset_code = $2;

-- name: ListAssets :many
SELECT a.*, p.name as production_line_name
FROM assets a
LEFT JOIN production_lines p ON a.production_line_id = p.id
WHERE a.facility_id = $1
  AND ($2::uuid IS NULL OR a.production_line_id = $2)
  AND ($3::varchar IS NULL OR $3 = '' OR a.status = $3)
  AND ($4::varchar IS NULL OR $4 = '' OR a.asset_type = $4)
  AND ($5::varchar IS NULL OR $5 = '' OR a.name ILIKE '%' || $5 || '%' OR a.asset_code ILIKE '%' || $5 || '%')
ORDER BY a.asset_code ASC
LIMIT $6 OFFSET $7;

-- name: CountAssets :one
SELECT COUNT(*) FROM assets a
WHERE a.facility_id = $1
  AND ($2::uuid IS NULL OR a.production_line_id = $2)
  AND ($3::varchar IS NULL OR $3 = '' OR a.status = $3)
  AND ($4::varchar IS NULL OR $4 = '' OR a.asset_type = $4)
  AND ($5::varchar IS NULL OR $5 = '' OR a.name ILIKE '%' || $5 || '%' OR a.asset_code ILIKE '%' || $5 || '%');

-- name: UpdateAsset :one
UPDATE assets
SET production_line_id = $3,
    asset_code = $4,
    name = $5,
    asset_type = $6,
    manufacturer = $7,
    model = $8,
    serial_number = $9,
    commissioning_date = $10,
    status = $11,
    updated_at = NOW()
WHERE id = $1 AND facility_id = $2
RETURNING *;

-- name: RetireAsset :one
UPDATE assets
SET status = 'retired', updated_at = NOW()
WHERE id = $1 AND facility_id = $2
RETURNING *;
