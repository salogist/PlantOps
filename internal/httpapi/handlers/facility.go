package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/plantops/plantops/db/generated"
	"github.com/plantops/plantops/internal/auth"
	"github.com/plantops/plantops/internal/facility"
	"github.com/plantops/plantops/internal/httpapi/middleware"
	"github.com/plantops/plantops/internal/httputil"
)

type FacilityHandler struct {
	facService *facility.Service
	queries    *generated.Queries
}

func NewFacilityHandler(facService *facility.Service, q *generated.Queries) *FacilityHandler {
	return &FacilityHandler{facService: facService, queries: q}
}

func (h *FacilityHandler) List(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid organization ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	membership := middleware.GetMembershipForOrg(authUser, orgID)
	if membership == nil {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Access to organization denied")
		return
	}

	facilities, err := h.facService.ListFacilities(r.Context(), orgID)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Error listing facilities")
		return
	}

	res := make([]map[string]any, 0, len(facilities))
	for _, f := range facilities {
		facUUID := uuid.UUID(f.ID.Bytes)
		if !middleware.HasFacilityAccess(membership, facUUID) {
			continue
		}
		res = append(res, map[string]any{
			"id":         facUUID.String(),
			"name":       f.Name,
			"code":       f.Code,
			"time_zone":  f.TimeZone,
			"status":     f.Status,
			"created_at": f.CreatedAt.Time,
		})
	}

	httputil.WriteJSON(w, http.StatusOK, res)
}

type CreateFacilityReq struct {
	Name     string `json:"name"`
	Code     string `json:"code"`
	TimeZone string `json:"time_zone"`
}

func (h *FacilityHandler) Create(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid organization ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	membership := middleware.GetMembershipForOrg(authUser, orgID)
	if membership == nil || !auth.Role(membership.Role).CanManageFacilities() {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Insufficient permissions to create facility")
		return
	}

	var req CreateFacilityReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Malformed JSON request body")
		return
	}

	fac, err := h.facService.CreateFacility(r.Context(), orgID, facility.CreateFacilityParams(req), uuid.UUID(authUser.User.ID.Bytes))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"id":        uuid.UUID(fac.ID.Bytes).String(),
		"name":      fac.Name,
		"code":      fac.Code,
		"time_zone": fac.TimeZone,
		"status":    fac.Status,
	})
}

func (h *FacilityHandler) Get(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	fac, _, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Access to facility denied")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":         uuid.UUID(fac.ID.Bytes).String(),
		"name":       fac.Name,
		"code":       fac.Code,
		"time_zone":  fac.TimeZone,
		"status":     fac.Status,
		"created_at": fac.CreatedAt.Time,
	})
}

func (h *FacilityHandler) ListProductionLines(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	if _, _, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID); err != nil {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Access to facility denied")
		return
	}

	lines, err := h.facService.ListProductionLines(r.Context(), facID)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Error listing production lines")
		return
	}

	res := make([]map[string]any, 0, len(lines))
	for _, l := range lines {
		res = append(res, map[string]any{
			"id":         uuid.UUID(l.ID.Bytes).String(),
			"name":       l.Name,
			"code":       l.Code,
			"status":     l.Status,
			"created_at": l.CreatedAt.Time,
		})
	}

	httputil.WriteJSON(w, http.StatusOK, res)
}

type CreateLineReq struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

func (h *FacilityHandler) CreateProductionLine(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	fac, membership, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID)
	if err != nil || !auth.Role(membership.Role).CanManageFacilities() {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Insufficient permissions to create production lines")
		return
	}
	authorizedOrgID := uuid.UUID(fac.OrganizationID.Bytes)

	var req CreateLineReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Malformed JSON request body")
		return
	}

	line, err := h.facService.CreateProductionLine(r.Context(), authorizedOrgID, facID, req.Name, req.Code, uuid.UUID(authUser.User.ID.Bytes))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"id":     uuid.UUID(line.ID.Bytes).String(),
		"name":   line.Name,
		"code":   line.Code,
		"status": line.Status,
	})
}
