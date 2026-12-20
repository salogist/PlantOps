package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/plantops/plantops/db/generated"
	"github.com/plantops/plantops/internal/auth"
	"github.com/plantops/plantops/internal/httputil"
)

type userContextKey string

const (
	AuthUserKey         userContextKey = "auth_user"
	ActiveOrgIDKey      userContextKey = "active_org_id"
	ActiveFacilityIDKey userContextKey = "active_facility_id"
)

type AuthMiddleware struct {
	authService *auth.Service
	cookieName  string
}

func NewAuthMiddleware(authService *auth.Service, cookieName string) *AuthMiddleware {
	return &AuthMiddleware{
		authService: authService,
		cookieName:  cookieName,
	}
}

func (m *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := ExtractToken(r, m.cookieName)
		if token == "" {
			httputil.WriteProblem(w, r, http.StatusUnauthorized,
				httputil.CodeUnauthorized,
				"Authentication required. Missing session cookie or Bearer token.",
			)
			return
		}

		authUser, err := m.authService.ValidateSession(r.Context(), token)
		if err != nil {
			httputil.WriteProblem(w, r, http.StatusUnauthorized,
				httputil.CodeUnauthorized,
				"Invalid or expired session. Please log in again.",
			)
			return
		}

		ctx := context.WithValue(r.Context(), AuthUserKey, authUser)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ExtractToken reads a session token from the Authorization Bearer header or session cookie.
func ExtractToken(r *http.Request, cookieName string) string {
	// 1. Authorization: Bearer <token>
	authHeader := r.Header.Get("Authorization")
	if strings.HasPrefix(authHeader, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	}

	// 2. Cookie
	cookie, err := r.Cookie(cookieName)
	if err == nil && cookie != nil && cookie.Value != "" {
		return strings.TrimSpace(cookie.Value)
	}

	return ""
}

func GetAuthUser(ctx context.Context) *auth.AuthenticatedUser {
	if val, ok := ctx.Value(AuthUserKey).(*auth.AuthenticatedUser); ok {
		return val
	}
	return nil
}

// GetMembershipForOrg retrieves membership for specified organization ID.
func GetMembershipForOrg(user *auth.AuthenticatedUser, orgID uuid.UUID) *generated.OrganizationMembership {
	if user == nil {
		return nil
	}
	for _, m := range user.Memberships {
		if uuid.UUID(m.OrganizationID.Bytes) == orgID && m.Status == "active" {
			return &m
		}
	}
	return nil
}

// HasFacilityAccess checks whether user's membership permits access to this facility.
func HasFacilityAccess(m *generated.OrganizationMembership, facilityID uuid.UUID) bool {
	if m == nil {
		return false
	}
	// Owner and admin have org-wide access
	if m.Role == string(auth.RoleOwner) || m.Role == string(auth.RoleAdministrator) {
		return true
	}
	// If facility_scope is empty/null, has org-wide access
	if len(m.FacilityScope) == 0 {
		return true
	}
	// Check specific facility UUID in slice
	for _, f := range m.FacilityScope {
		if uuid.UUID(f.Bytes) == facilityID {
			return true
		}
	}
	return false
}

// AuthorizeFacilityAccess verifies that the facility exists, belongs to an organization where the user has an active membership, and that the user's role/scope permits facility access.
func AuthorizeFacilityAccess(ctx context.Context, q generated.Querier, user *auth.AuthenticatedUser, facilityID uuid.UUID) (*generated.Facility, *generated.OrganizationMembership, error) {
	if user == nil {
		return nil, nil, auth.ErrUnauthorized
	}

	fac, err := q.GetFacilityByIDOnly(ctx, pgtype.UUID{Bytes: facilityID, Valid: true})
	if err != nil {
		return nil, nil, auth.ErrForbidden
	}

	facOrgID := uuid.UUID(fac.OrganizationID.Bytes)
	membership := GetMembershipForOrg(user, facOrgID)
	if membership == nil {
		return nil, nil, auth.ErrForbidden
	}

	if !HasFacilityAccess(membership, facilityID) {
		return nil, nil, auth.ErrForbidden
	}

	return &fac, membership, nil
}

// RequireRole enforces specific roles for organization operations.
func RequireRole(roles ...auth.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := GetAuthUser(r.Context())
			if user == nil {
				httputil.WriteProblem(w, r, http.StatusUnauthorized, httputil.CodeUnauthorized, "Authentication required")
				return
			}

			// Check if user has any of the required roles in any active membership
			hasRole := false
			for _, m := range user.Memberships {
				for _, reqRole := range roles {
					if auth.Role(m.Role) == reqRole {
						hasRole = true
						break
					}
				}
				if hasRole {
					break
				}
			}

			if !hasRole {
				httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "You do not have permission to perform this action")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func UUIDFromPG(u pgtype.UUID) uuid.UUID {
	return uuid.UUID(u.Bytes)
}
