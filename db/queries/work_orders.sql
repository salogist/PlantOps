-- name: CreateWorkOrder :one
INSERT INTO work_orders (
    organization_id, facility_id, asset_id, downtime_event_id,
    title, description, priority, status, assigned_to_user_id,
    due_at, started_at, completed_at, resolution_summary, created_by_user_id
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
RETURNING *;

-- name: GetWorkOrderByID :one
SELECT w.*,
       a.name as asset_name, a.asset_code,
       u_assigned.full_name as assigned_to_name,
       u_created.full_name as created_by_name
FROM work_orders w
LEFT JOIN assets a ON w.asset_id = a.id
LEFT JOIN users u_assigned ON w.assigned_to_user_id = u_assigned.id
LEFT JOIN users u_created ON w.created_by_user_id = u_created.id
WHERE w.id = $1 AND w.facility_id = $2;

-- name: GetWorkOrderByDowntimeID :one
SELECT * FROM work_orders
WHERE downtime_event_id = $1 AND status != 'cancelled'
LIMIT 1;

-- name: ListWorkOrders :many
SELECT w.*,
       a.name as asset_name, a.asset_code,
       u_assigned.full_name as assigned_to_name,
       u_created.full_name as created_by_name
FROM work_orders w
LEFT JOIN assets a ON w.asset_id = a.id
LEFT JOIN users u_assigned ON w.assigned_to_user_id = u_assigned.id
LEFT JOIN users u_created ON w.created_by_user_id = u_created.id
WHERE w.facility_id = $1
  AND ($2::uuid IS NULL OR w.asset_id = $2)
  AND ($3::varchar IS NULL OR $3 = '' OR w.status = $3)
  AND ($4::varchar IS NULL OR $4 = '' OR w.priority = $4)
  AND ($5::uuid IS NULL OR w.assigned_to_user_id = $5)
ORDER BY w.created_at DESC, w.id DESC
LIMIT $6 OFFSET $7;

-- name: CountWorkOrders :one
SELECT COUNT(*) FROM work_orders w
WHERE w.facility_id = $1
  AND ($2::uuid IS NULL OR w.asset_id = $2)
  AND ($3::varchar IS NULL OR $3 = '' OR w.status = $3)
  AND ($4::varchar IS NULL OR $4 = '' OR w.priority = $4)
  AND ($5::uuid IS NULL OR w.assigned_to_user_id = $5);

-- name: UpdateWorkOrderStatus :one
UPDATE work_orders
SET status = $3,
    started_at = CASE WHEN $3::varchar = 'in_progress' AND started_at IS NULL THEN NOW() ELSE started_at END,
    updated_at = NOW()
WHERE id = $1 AND facility_id = $2
RETURNING *;

-- name: AssignWorkOrder :one
UPDATE work_orders
SET assigned_to_user_id = $3,
    updated_at = NOW()
WHERE id = $1 AND facility_id = $2
RETURNING *;

-- name: CompleteWorkOrder :one
UPDATE work_orders
SET status = 'completed',
    completed_at = $3,
    resolution_summary = $4,
    updated_at = NOW()
WHERE id = $1 AND facility_id = $2 AND status IN ('open', 'in_progress', 'on_hold')
RETURNING *;

-- name: CreateWorkOrderNote :one
INSERT INTO work_order_notes (organization_id, work_order_id, author_user_id, note)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ListWorkOrderNotes :many
SELECT n.*, u.full_name as author_name
FROM work_order_notes n
JOIN users u ON n.author_user_id = u.id
WHERE n.work_order_id = $1
ORDER BY n.created_at ASC;
