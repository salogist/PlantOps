-- name: CreateMembership :one
INSERT INTO organization_memberships (organization_id, user_id, role, facility_scope, status)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetMembership :one
SELECT * FROM organization_memberships
WHERE id = $1;

-- name: GetMembershipByUserAndOrg :one
SELECT * FROM organization_memberships
WHERE organization_id = $1 AND user_id = $2;

-- name: ListMembershipsForUser :many
SELECT * FROM organization_memberships
WHERE user_id = $1 AND status = 'active';

-- name: ListMembershipsForOrg :many
SELECT m.*, u.email, u.full_name
FROM organization_memberships m
JOIN users u ON m.user_id = u.id
WHERE m.organization_id = $1 AND m.status != 'archived'
ORDER BY u.full_name ASC;

-- name: UpdateMembershipRole :one
UPDATE organization_memberships
SET role = $3, facility_scope = $4, status = $5
WHERE organization_id = $1 AND user_id = $2
RETURNING *;

-- name: DeleteMembership :exec
DELETE FROM organization_memberships
WHERE organization_id = $1 AND user_id = $2;
