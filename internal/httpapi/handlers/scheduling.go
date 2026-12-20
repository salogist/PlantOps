package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/plantops/plantops/db/generated"
	"github.com/plantops/plantops/internal/auth"
	"github.com/plantops/plantops/internal/httpapi/middleware"
	"github.com/plantops/plantops/internal/httputil"
	"github.com/plantops/plantops/internal/scheduling"
)

type SchedulingHandler struct {
	schedService *scheduling.Service
	queries      *generated.Queries
}

func NewSchedulingHandler(schedService *scheduling.Service, q *generated.Queries) *SchedulingHandler {
	return &SchedulingHandler{schedService: schedService, queries: q}
}

type CreateShiftReq struct {
	Name         string `json:"name"`
	StartsAtTime string `json:"starts_at_local"`
	EndsAtTime   string `json:"ends_at_local"`
	TimeZone     string `json:"time_zone"`
}

func (h *SchedulingHandler) CreateShift(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	fac, membership, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID)
	if err != nil || !auth.Role(membership.Role).CanManageFacilities() {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Insufficient permissions to manage shifts")
		return
	}
	authorizedOrgID := uuid.UUID(fac.OrganizationID.Bytes)

	var req CreateShiftReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Malformed JSON request body")
		return
	}

	shift, err := h.schedService.CreateShift(r.Context(), authorizedOrgID, facID, scheduling.CreateShiftParams(req), uuid.UUID(authUser.User.ID.Bytes))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	startMicro := shift.StartsAtLocal.Microseconds
	endMicro := shift.EndsAtLocal.Microseconds
	startStr := fmtDuration(startMicro)
	endStr := fmtDuration(endMicro)

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"id":              uuid.UUID(shift.ID.Bytes).String(),
		"name":            shift.Name,
		"starts_at_local": startStr,
		"ends_at_local":   endStr,
		"time_zone":       shift.TimeZone,
		"status":          shift.Status,
	})
}

func (h *SchedulingHandler) ListShifts(w http.ResponseWriter, r *http.Request) {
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

	shifts, err := h.schedService.ListShifts(r.Context(), facID)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Error listing shifts")
		return
	}

	res := make([]map[string]any, 0, len(shifts))
	for _, s := range shifts {
		startStr := fmtDuration(s.StartsAtLocal.Microseconds)
		endStr := fmtDuration(s.EndsAtLocal.Microseconds)

		res = append(res, map[string]any{
			"id":              uuid.UUID(s.ID.Bytes).String(),
			"name":            s.Name,
			"starts_at_local": startStr,
			"ends_at_local":   endStr,
			"time_zone":       s.TimeZone,
			"status":          s.Status,
		})
	}

	httputil.WriteJSON(w, http.StatusOK, res)
}

type CreateEnergyWindowReq struct {
	WindowType  string    `json:"window_type"`
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	Description string    `json:"description"`
	Source      string    `json:"source"`
}

func (h *SchedulingHandler) CreateEnergyWindow(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	fac, membership, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID)
	if err != nil || !auth.Role(membership.Role).CanManageEnergyWindows() {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Insufficient permissions to manage energy availability windows")
		return
	}
	authorizedOrgID := uuid.UUID(fac.OrganizationID.Bytes)

	var req CreateEnergyWindowReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Malformed JSON request body")
		return
	}

	ew, err := h.schedService.CreateEnergyWindow(r.Context(), authorizedOrgID, facID, scheduling.CreateEnergyWindowParams(req), uuid.UUID(authUser.User.ID.Bytes))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"id":          uuid.UUID(ew.ID.Bytes).String(),
		"window_type": ew.WindowType,
		"starts_at":   ew.StartsAt.Time,
		"ends_at":     ew.EndsAt.Time,
		"description": ew.Description,
		"source":      ew.Source,
	})
}

func (h *SchedulingHandler) ListEnergyWindows(w http.ResponseWriter, r *http.Request) {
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

	limit, offset := httputil.ParsePagination(r, 25, 100)

	var wType *string
	if wt := r.URL.Query().Get("window_type"); wt != "" {
		wType = &wt
	}
	var from *time.Time
	if fromStr := r.URL.Query().Get("from"); fromStr != "" {
		if t, err := time.Parse(time.RFC3339, fromStr); err == nil {
			from = &t
		}
	}
	var to *time.Time
	if toStr := r.URL.Query().Get("to"); toStr != "" {
		if t, err := time.Parse(time.RFC3339, toStr); err == nil {
			to = &t
		}
	}

	items, err := h.schedService.ListEnergyWindows(r.Context(), facID, wType, from, to, limit, offset)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Error listing energy availability windows")
		return
	}

	res := make([]map[string]any, 0, len(items))
	for _, ew := range items {
		var createdBy string
		if ew.CreatedByName.Valid {
			createdBy = ew.CreatedByName.String
		}

		res = append(res, map[string]any{
			"id":              uuid.UUID(ew.ID.Bytes).String(),
			"window_type":     ew.WindowType,
			"starts_at":       ew.StartsAt.Time,
			"ends_at":         ew.EndsAt.Time,
			"description":     ew.Description,
			"source":          ew.Source,
			"created_by_name": createdBy,
			"created_at":      ew.CreatedAt.Time,
		})
	}

	httputil.WriteJSON(w, http.StatusOK, res)
}

func (h *SchedulingHandler) DeleteEnergyWindow(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}
	windowID, err := uuid.Parse(chi.URLParam(r, "windowID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid window ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	fac, membership, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID)
	if err != nil || !auth.Role(membership.Role).CanManageEnergyWindows() {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Insufficient permissions to manage energy availability windows")
		return
	}
	authorizedOrgID := uuid.UUID(fac.OrganizationID.Bytes)

	if err := h.schedService.DeleteEnergyWindow(r.Context(), authorizedOrgID, facID, windowID, uuid.UUID(authUser.User.ID.Bytes)); err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *SchedulingHandler) GetCalendar(w http.ResponseWriter, r *http.Request) {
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

	var from, to time.Time
	if fromStr := r.URL.Query().Get("from"); fromStr != "" {
		if t, err := time.Parse(time.RFC3339, fromStr); err == nil {
			from = t
		}
	}
	if toStr := r.URL.Query().Get("to"); toStr != "" {
		if t, err := time.Parse(time.RFC3339, toStr); err == nil {
			to = t
		}
	}

	cal, err := h.schedService.GetCalendar(r.Context(), facID, from, to)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusOK, cal)
}

func fmtDuration(micro int64) string {
	seconds := micro / 1000000
	hours := seconds / 3600
	mins := (seconds % 3600) / 60
	return time.Date(0, 1, 1, int(hours), int(mins), 0, 0, time.UTC).Format("15:04")
}
