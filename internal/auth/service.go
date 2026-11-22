package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/plantops/plantops/db/generated"
	"github.com/plantops/plantops/internal/config"
	"github.com/plantops/plantops/internal/platform/audit"
	"github.com/plantops/plantops/internal/platform/database"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrAccountInactive    = errors.New("user account is suspended or archived")
	ErrUserAlreadyExists  = errors.New("a user with this email already exists")
	ErrSessionExpired     = errors.New("session has expired or is invalid")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrForbidden          = errors.New("forbidden")
)

type AuthenticatedUser struct {
	User        generated.User
	Memberships []generated.OrganizationMembership
	SessionID   uuid.UUID
}

type Service struct {
	db      *database.DB
	queries *generated.Queries
	audit   *audit.Recorder
	cfg     *config.Config
}

func NewService(db *database.DB, q *generated.Queries, a *audit.Recorder, cfg *config.Config) *Service {
	return &Service{
		db:      db,
		queries: q,
		audit:   a,
		cfg:     cfg,
	}
}

type RegisterParams struct {
	Email            string `json:"email"`
	Password         string `json:"password"`
	FullName         string `json:"full_name"`
	OrganizationName string `json:"organization_name"`
	FacilityName     string `json:"facility_name"`
	FacilityCode     string `json:"facility_code"`
	FacilityTimeZone string `json:"facility_time_zone"`
}

type RegisterResult struct {
	User         generated.User
	Organization generated.Organization
	Facility     generated.Facility
	Token        string
}

func (s *Service) Register(ctx context.Context, p RegisterParams, ip, userAgent string) (*RegisterResult, error) {
	email := strings.ToLower(strings.TrimSpace(p.Email))
	if email == "" || !strings.Contains(email, "@") {
		return nil, fmt.Errorf("valid email is required")
	}
	if len(p.Password) < 8 {
		return nil, fmt.Errorf("password must be at least 8 characters")
	}
	if strings.TrimSpace(p.OrganizationName) == "" {
		return nil, fmt.Errorf("organization name is required")
	}

	facilityName := strings.TrimSpace(p.FacilityName)
	if facilityName == "" {
		facilityName = "Main Plant"
	}
	facilityCode := strings.TrimSpace(p.FacilityCode)
	if facilityCode == "" {
		facilityCode = "PLANT-01"
	}
	facilityTZ := strings.TrimSpace(p.FacilityTimeZone)
	if facilityTZ == "" {
		facilityTZ = "Asia/Tehran"
	}
	if _, err := time.LoadLocation(facilityTZ); err != nil {
		return nil, fmt.Errorf("invalid IANA time zone: %w", err)
	}

	pwHash, err := HashPassword(p.Password)
	if err != nil {
		return nil, fmt.Errorf("hashing password: %w", err)
	}

	var res RegisterResult
	var token string

	err = s.db.RunInTx(ctx, func(tx pgx.Tx) error {
		qtx := s.queries.WithTx(tx)

		// Check if user already exists
		existing, err := qtx.GetUserByEmail(ctx, email)
		if err == nil && existing.ID.Valid {
			return ErrUserAlreadyExists
		}

		// Create user
		user, err := qtx.CreateUser(ctx, generated.CreateUserParams{
			Email:        email,
			PasswordHash: pwHash,
			FullName:     strings.TrimSpace(p.FullName),
			Status:       "active",
		})
		if err != nil {
			return fmt.Errorf("creating user: %w", err)
		}
		res.User = user

		// Create organization
		org, err := qtx.CreateOrganization(ctx, generated.CreateOrganizationParams{
			Name:   strings.TrimSpace(p.OrganizationName),
			Status: "active",
		})
		if err != nil {
			return fmt.Errorf("creating organization: %w", err)
		}
		res.Organization = org

		// Create owner membership
		_, err = qtx.CreateMembership(ctx, generated.CreateMembershipParams{
			OrganizationID: org.ID,
			UserID:         user.ID,
			Role:           string(RoleOwner),
			Status:         "active",
		})
		if err != nil {
			return fmt.Errorf("creating membership: %w", err)
		}

		// Create initial facility
		fac, err := qtx.CreateFacility(ctx, generated.CreateFacilityParams{
			OrganizationID: org.ID,
			Name:           facilityName,
			Code:           facilityCode,
			TimeZone:       facilityTZ,
			Status:         "active",
		})
		if err != nil {
			return fmt.Errorf("creating facility: %w", err)
		}
		res.Facility = fac

		// Create session
		tok, tokHash, err := GenerateSessionToken()
		if err != nil {
			return fmt.Errorf("generating session: %w", err)
		}
		token = tok

		expiresAt := time.Now().Add(s.cfg.SessionTTL)
		_, err = qtx.CreateSession(ctx, generated.CreateSessionParams{
			UserID:    user.ID,
			TokenHash: tokHash,
			ExpiresAt: pgtype.Timestamptz{Time: expiresAt, Valid: true},
			IpAddress: ip,
			UserAgent: userAgent,
		})
		if err != nil {
			return fmt.Errorf("creating session: %w", err)
		}

		// Record audit
		orgUUID := uuid.UUID(org.ID.Bytes)
		facUUID := uuid.UUID(fac.ID.Bytes)
		userUUID := uuid.UUID(user.ID.Bytes)
		_ = s.audit.Record(ctx, orgUUID, &facUUID, &userUUID, "REGISTER", "user", userUUID, map[string]string{
			"email": email,
			"org":   org.Name,
		})

		return nil
	})

	if err != nil {
		return nil, err
	}

	res.Token = token
	return &res, nil
}

func (s *Service) Login(ctx context.Context, email, password, ip, userAgent string) (*generated.User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := s.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, "", ErrInvalidCredentials
	}

	if user.Status != "active" {
		return nil, "", ErrAccountInactive
	}

	match, err := ComparePasswordAndHash(password, user.PasswordHash)
	if err != nil || !match {
		return nil, "", ErrInvalidCredentials
	}

	tok, tokHash, err := GenerateSessionToken()
	if err != nil {
		return nil, "", fmt.Errorf("generating session: %w", err)
	}

	expiresAt := time.Now().Add(s.cfg.SessionTTL)
	_, err = s.queries.CreateSession(ctx, generated.CreateSessionParams{
		UserID:    user.ID,
		TokenHash: tokHash,
		ExpiresAt: pgtype.Timestamptz{Time: expiresAt, Valid: true},
		IpAddress: ip,
		UserAgent: userAgent,
	})
	if err != nil {
		return nil, "", fmt.Errorf("persisting session: %w", err)
	}

	return &user, tok, nil
}

func (s *Service) ValidateSession(ctx context.Context, token string) (*AuthenticatedUser, error) {
	tokHash := HashSessionToken(token)
	session, err := s.queries.GetSessionByTokenHash(ctx, tokHash)
	if err != nil {
		return nil, ErrSessionExpired
	}

	if session.UserStatus != "active" {
		return nil, ErrAccountInactive
	}

	// Update last active in background/non-blocking
	go func() {
		_ = s.queries.UpdateSessionActivity(context.Background(), session.ID)
	}()

	user, err := s.queries.GetUserByID(ctx, session.UserID)
	if err != nil {
		return nil, ErrSessionExpired
	}

	memberships, err := s.queries.ListMembershipsForUser(ctx, session.UserID)
	if err != nil {
		return nil, fmt.Errorf("listing memberships: %w", err)
	}

	return &AuthenticatedUser{
		User:        user,
		Memberships: memberships,
		SessionID:   uuid.UUID(session.ID.Bytes),
	}, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	tokHash := HashSessionToken(token)
	return s.queries.DeleteSessionByTokenHash(ctx, tokHash)
}

func (s *Service) RevokeAllSessions(ctx context.Context, userID uuid.UUID) error {
	return s.queries.DeleteSessionsForUser(ctx, pgtype.UUID{Bytes: userID, Valid: true})
}
