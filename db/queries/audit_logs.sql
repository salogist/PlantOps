-- name: CreateAuditLog :one
INSERT INTO audit_logs (
    organization_id, facility_id, actor_user_id, action, entity_type, entity_id, metadata
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: ListAuditLogs :many
SELECT a.*, u.email as actor_email, u.full_name as actor_name
FROM audit_logs a
LEFT JOIN users u ON a.actor_user_id = u.id
WHERE a.organization_id = $1
  AND ($2::uuid IS NULL OR a.facility_id = $2)
  AND ($3::varchar IS NULL OR $3 = '' OR a.entity_type = $3)
  AND ($4::uuid IS NULL OR a.entity_id = $4)
ORDER BY a.occurred_at DESC, a.id DESC
LIMIT $5 OFFSET $6;

-- name: ListAuditLogsCursor :many
SELECT a.*, u.email as actor_email, u.full_name as actor_name
FROM audit_logs a
LEFT JOIN users u ON a.actor_user_id = u.id
WHERE a.organization_id = $1
  AND ($2::timestamptz IS NULL OR (a.occurred_at, a.id) < ($2, $3))
ORDER BY a.occurred_at DESC, a.id DESC
LIMIT $4;
