package organization

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/plantops/plantops/db/generated"
	"github.com/plantops/plantops/internal/auth"
	"github.com/plantops/plantops/internal/platform/audit"
)

type Service struct {
	queries *generated.Queries
	audit   *audit.Recorder
}

func NewService(q *generated.Queries, a *audit.Recorder) *Service {
	return &Service{queries: q, audit: a}
}

func (s *Service) GetOrganization(ctx context.Context, orgID uuid.UUID) (*generated.Organization, error) {
	org, err := s.queries.GetOrganizationByID(ctx, pgtype.UUID{Bytes: orgID, Valid: true})
	if err != nil {
		return nil, fmt.Errorf("getting organization: %w", err)
	}
	return &org, nil
}

func (s *Service) ListOrganizationsForUser(ctx context.Context, userID uuid.UUID) ([]generated.ListOrganizationsForUserRow, error) {
	return s.queries.ListOrganizationsForUser(ctx, pgtype.UUID{Bytes: userID, Valid: true})
}

func (s *Service) UpdateOrganization(ctx context.Context, orgID uuid.UUID, name, status string, actorID uuid.UUID) (*generated.Organization, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("organization name cannot be empty")
	}
	if status != "active" && status != "suspended" && status != "archived" {
		return nil, fmt.Errorf("invalid organization status")
	}

	org, err := s.queries.UpdateOrganization(ctx, generated.UpdateOrganizationParams{
		ID:     pgtype.UUID{Bytes: orgID, Valid: true},
		Name:   name,
		Status: status,
	})
	if err != nil {
		return nil, fmt.Errorf("updating organization: %w", err)
	}

	_ = s.audit.Record(ctx, orgID, nil, &actorID, "UPDATE", "organization", orgID, map[string]string{
		"name":   name,
		"status": status,
	})

	return &org, nil
}

func (s *Service) AddMember(ctx context.Context, orgID uuid.UUID, email, fullName, role string, actorID uuid.UUID) (*generated.OrganizationMembership, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || !strings.Contains(email, "@") {
		return nil, fmt.Errorf("valid email is required")
	}
	if !auth.IsValidRole(role) {
		return nil, fmt.Errorf("invalid role: %s", role)
	}

	// Find or create user
	user, err := s.queries.GetUserByEmail(ctx, email)
	if err != nil {
		// Create placeholder user with random initial password hash
		randomHash, _ := auth.HashPassword(uuid.NewString())
		user, err = s.queries.CreateUser(ctx, generated.CreateUserParams{
			Email:        email,
			PasswordHash: randomHash,
			FullName:     strings.TrimSpace(fullName),
			Status:       "active",
		})
		if err != nil {
			return nil, fmt.Errorf("creating invited user: %w", err)
		}
	}

	membership, err := s.queries.CreateMembership(ctx, generated.CreateMembershipParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		UserID:         user.ID,
		Role:           role,
		Status:         "active",
	})
	if err != nil {
		return nil, fmt.Errorf("adding member: %w", err)
	}

	_ = s.audit.Record(ctx, orgID, nil, &actorID, "ADD_MEMBER", "membership", uuid.UUID(membership.ID.Bytes), map[string]string{
		"user_email": email,
		"role":       role,
	})

	return &membership, nil
}

func (s *Service) ListMembers(ctx context.Context, orgID uuid.UUID) ([]generated.ListMembershipsForOrgRow, error) {
	return s.queries.ListMembershipsForOrg(ctx, pgtype.UUID{Bytes: orgID, Valid: true})
}

func (s *Service) UpdateMemberRole(ctx context.Context, orgID, targetUserID uuid.UUID, role, status string, actorID uuid.UUID) (*generated.OrganizationMembership, error) {
	if !auth.IsValidRole(role) {
		return nil, fmt.Errorf("invalid role: %s", role)
	}
	if status != "active" && status != "suspended" && status != "archived" {
		return nil, fmt.Errorf("invalid membership status")
	}

	m, err := s.queries.UpdateMembershipRole(ctx, generated.UpdateMembershipRoleParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		UserID:         pgtype.UUID{Bytes: targetUserID, Valid: true},
		Role:           role,
		Status:         status,
	})
	if err != nil {
		return nil, fmt.Errorf("updating membership: %w", err)
	}

	_ = s.audit.Record(ctx, orgID, nil, &actorID, "UPDATE_MEMBER", "membership", uuid.UUID(m.ID.Bytes), map[string]string{
		"target_user": targetUserID.String(),
		"role":        role,
		"status":      status,
	})

	return &m, nil
}
