package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/plantops/plantops/internal/auth"
	"github.com/plantops/plantops/internal/config"
	"github.com/plantops/plantops/internal/httpapi/middleware"
	"github.com/plantops/plantops/internal/httputil"
)

type AuthHandler struct {
	authService *auth.Service
	cfg         *config.Config
}

func NewAuthHandler(authService *auth.Service, cfg *config.Config) *AuthHandler {
	return &AuthHandler{authService: authService, cfg: cfg}
}

type RegisterRequest struct {
	Email            string `json:"email"`
	Password         string `json:"password"`
	FullName         string `json:"full_name"`
	OrganizationName string `json:"organization_name"`
	FacilityName     string `json:"facility_name"`
	FacilityCode     string `json:"facility_code"`
	FacilityTimeZone string `json:"facility_time_zone"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Malformed JSON request body")
		return
	}

	res, err := h.authService.Register(r.Context(), auth.RegisterParams(req), r.RemoteAddr, r.UserAgent())
	if err != nil {
		if errors.Is(err, auth.ErrUserAlreadyExists) {
			httputil.WriteProblem(w, r, http.StatusConflict, httputil.CodeConflict, "A user with this email already exists")
			return
		}
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	h.setSessionCookie(w, res.Token)

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"user": map[string]any{
			"id":        uuid.UUID(res.User.ID.Bytes).String(),
			"email":     res.User.Email,
			"full_name": res.User.FullName,
		},
		"organization": map[string]any{
			"id":   uuid.UUID(res.Organization.ID.Bytes).String(),
			"name": res.Organization.Name,
		},
		"facility": map[string]any{
			"id":        uuid.UUID(res.Facility.ID.Bytes).String(),
			"name":      res.Facility.Name,
			"code":      res.Facility.Code,
			"time_zone": res.Facility.TimeZone,
		},
		"token": res.Token,
	})
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Malformed JSON request body")
		return
	}

	user, token, err := h.authService.Login(r.Context(), req.Email, req.Password, r.RemoteAddr, r.UserAgent())
	if err != nil {
		// Generic login failure message to prevent account enumeration
		httputil.WriteProblem(w, r, http.StatusUnauthorized, httputil.CodeUnauthorized, "Invalid email or password")
		return
	}

	h.setSessionCookie(w, token)

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"user": map[string]any{
			"id":        uuid.UUID(user.ID.Bytes).String(),
			"email":     user.Email,
			"full_name": user.FullName,
			"status":    user.Status,
		},
		"token": token,
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	var token string
	if authHeader := r.Header.Get("Authorization"); len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		token = authHeader[7:]
	} else if cookie, err := r.Cookie(h.cfg.SessionCookieName); err == nil && cookie != nil {
		token = cookie.Value
	}

	if token != "" {
		_ = h.authService.Logout(r.Context(), token)
	}

	h.clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r.Context())
	if authUser == nil {
		httputil.WriteProblem(w, r, http.StatusUnauthorized, httputil.CodeUnauthorized, "Unauthorized")
		return
	}

	memberships := make([]map[string]any, 0, len(authUser.Memberships))
	for _, m := range authUser.Memberships {
		scopes := make([]string, 0, len(m.FacilityScope))
		for _, s := range m.FacilityScope {
			scopes = append(scopes, uuid.UUID(s.Bytes).String())
		}

		memberships = append(memberships, map[string]any{
			"organization_id": uuid.UUID(m.OrganizationID.Bytes).String(),
			"role":            m.Role,
			"facility_scope":  scopes,
			"status":          m.Status,
		})
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"user": map[string]any{
			"id":        uuid.UUID(authUser.User.ID.Bytes).String(),
			"email":     authUser.User.Email,
			"full_name": authUser.User.FullName,
			"status":    authUser.User.Status,
		},
		"memberships": memberships,
	})
}

func (h *AuthHandler) setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     h.cfg.SessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  time.Now().Add(h.cfg.SessionTTL),
		MaxAge:   int(h.cfg.SessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   h.cfg.SessionCookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *AuthHandler) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     h.cfg.SessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cfg.SessionCookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}
