-- name: UpsertFacilityCostRate :one
INSERT INTO facility_cost_rates (
    organization_id, facility_id, asset_id, hourly_downtime_cost, currency_code
)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (facility_id, asset_id)
DO UPDATE SET
    hourly_downtime_cost = EXCLUDED.hourly_downtime_cost,
    currency_code = EXCLUDED.currency_code,
    updated_at = NOW()
RETURNING *;

-- name: GetFacilityCostRateForAsset :one
SELECT * FROM facility_cost_rates
WHERE facility_id = $1 AND asset_id = $2;

-- name: GetFacilityDefaultCostRate :one
SELECT * FROM facility_cost_rates
WHERE facility_id = $1 AND asset_id IS NULL;

-- name: ListFacilityCostRates :many
SELECT r.*, a.name as asset_name, a.asset_code
FROM facility_cost_rates r
LEFT JOIN assets a ON r.asset_id = a.id
WHERE r.facility_id = $1
ORDER BY r.created_at ASC;
