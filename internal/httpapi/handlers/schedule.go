package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/plantops/plantops/internal/auth"
	"github.com/plantops/plantops/internal/httpapi/middleware"
	"github.com/plantops/plantops/internal/httputil"
	"github.com/plantops/plantops/internal/workorder"
)

type CreateScheduleReq struct {
	AssetID       uuid.UUID `json:"asset_id"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	IntervalType  string    `json:"interval_type"`
	IntervalValue int       `json:"interval_value"`
	NextDueAt     time.Time `json:"next_due_at"`
}

func (h *WorkOrderHandler) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	fac, membership, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID)
	if err != nil || !auth.Role(membership.Role).CanManageSchedules() {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Insufficient permissions to create maintenance schedules")
		return
	}
	authorizedOrgID := uuid.UUID(fac.OrganizationID.Bytes)

	var req CreateScheduleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Malformed JSON request body")
		return
	}

	sched, err := h.woService.CreateSchedule(r.Context(), authorizedOrgID, facID, workorder.CreateScheduleParams(req), uuid.UUID(authUser.User.ID.Bytes))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"id":             uuid.UUID(sched.ID.Bytes).String(),
		"title":          sched.Title,
		"interval_type":  sched.IntervalType,
		"interval_value": sched.IntervalValue,
		"next_due_at":    sched.NextDueAt.Time,
		"status":         sched.Status,
	})
}

func (h *WorkOrderHandler) ListSchedules(w http.ResponseWriter, r *http.Request) {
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

	var assetID *uuid.UUID
	if aStr := r.URL.Query().Get("asset_id"); aStr != "" {
		if parsed, err := uuid.Parse(aStr); err == nil {
			assetID = &parsed
		}
	}

	var status *string
	if sStr := r.URL.Query().Get("status"); sStr != "" {
		status = &sStr
	}

	items, err := h.woService.ListSchedules(r.Context(), facID, assetID, status, limit, offset)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Error listing schedules")
		return
	}

	res := make([]map[string]any, 0, len(items))
	for _, s := range items {
		res = append(res, map[string]any{
			"id":             uuid.UUID(s.ID.Bytes).String(),
			"asset_id":       uuid.UUID(s.AssetID.Bytes).String(),
			"asset_name":     s.AssetName,
			"asset_code":     s.AssetCode,
			"title":          s.Title,
			"description":    s.Description,
			"interval_type":  s.IntervalType,
			"interval_value": s.IntervalValue,
			"next_due_at":    s.NextDueAt.Time,
			"status":         s.Status,
		})
	}

	httputil.WriteJSON(w, http.StatusOK, res)
}
