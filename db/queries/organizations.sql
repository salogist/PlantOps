-- name: CreateOrganization :one
INSERT INTO organizations (name, status)
VALUES ($1, $2)
RETURNING *;

-- name: GetOrganizationByID :one
SELECT * FROM organizations
WHERE id = $1;

-- name: UpdateOrganization :one
UPDATE organizations
SET name = $2, status = $3, updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: ListOrganizationsForUser :many
SELECT o.*, m.role, m.facility_scope
FROM organizations o
JOIN organization_memberships m ON o.id = m.organization_id
WHERE m.user_id = $1 AND o.status != 'archived' AND m.status = 'active'
ORDER BY o.name ASC;
