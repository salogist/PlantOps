package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/plantops/plantops/db/generated"
	"github.com/plantops/plantops/internal/auth"
	"github.com/plantops/plantops/internal/httpapi/middleware"
	"github.com/plantops/plantops/internal/httputil"
	"github.com/plantops/plantops/internal/workorder"
)

type WorkOrderHandler struct {
	woService *workorder.Service
	queries   *generated.Queries
}

func NewWorkOrderHandler(woService *workorder.Service, q *generated.Queries) *WorkOrderHandler {
	return &WorkOrderHandler{woService: woService, queries: q}
}

type CreateWorkOrderReq struct {
	AssetID          *uuid.UUID `json:"asset_id"`
	DowntimeEventID  *uuid.UUID `json:"downtime_event_id"`
	Title            string     `json:"title"`
	Description      string     `json:"description"`
	Priority         string     `json:"priority"`
	AssignedToUserID *uuid.UUID `json:"assigned_to_user_id"`
	DueAt            *time.Time `json:"due_at"`
}

func (h *WorkOrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	fac, membership, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID)
	if err != nil || !auth.Role(membership.Role).CanCreateWorkOrders() {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Insufficient permissions to create work orders")
		return
	}
	authorizedOrgID := uuid.UUID(fac.OrganizationID.Bytes)

	var req CreateWorkOrderReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Malformed JSON request body")
		return
	}

	wo, err := h.woService.CreateWorkOrder(r.Context(), authorizedOrgID, facID, workorder.CreateWorkOrderParams(req), uuid.UUID(authUser.User.ID.Bytes))
	if err != nil {
		if errors.Is(err, workorder.ErrDuplicateDowntimeWorkOrder) {
			httputil.WriteProblem(w, r, http.StatusConflict, httputil.CodeConflict, "An active work order is already linked to this downtime event")
			return
		}
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"id":       uuid.UUID(wo.ID.Bytes).String(),
		"title":    wo.Title,
		"priority": wo.Priority,
		"status":   wo.Status,
	})
}

func (h *WorkOrderHandler) List(w http.ResponseWriter, r *http.Request) {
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

	filter := workorder.ListWorkOrdersFilter{
		Limit:  limit,
		Offset: offset,
	}

	if assetStr := r.URL.Query().Get("asset_id"); assetStr != "" {
		if aID, err := uuid.Parse(assetStr); err == nil {
			filter.AssetID = &aID
		}
	}
	if statusStr := r.URL.Query().Get("status"); statusStr != "" {
		filter.Status = &statusStr
	}
	if prioStr := r.URL.Query().Get("priority"); prioStr != "" {
		filter.Priority = &prioStr
	}
	if assignedStr := r.URL.Query().Get("assigned_to"); assignedStr != "" {
		if uID, err := uuid.Parse(assignedStr); err == nil {
			filter.AssignedTo = &uID
		}
	}

	items, total, err := h.woService.ListWorkOrders(r.Context(), facID, filter)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Error listing work orders")
		return
	}

	res := make([]map[string]any, 0, len(items))
	for _, wo := range items {
		var assetName, assetCode, assignedName, createdName string
		if wo.AssetName.Valid {
			assetName = wo.AssetName.String
		}
		if wo.AssetCode.Valid {
			assetCode = wo.AssetCode.String
		}
		if wo.AssignedToName.Valid {
			assignedName = wo.AssignedToName.String
		}
		if wo.CreatedByName.Valid {
			createdName = wo.CreatedByName.String
		}

		var dueAt, startedAt, completedAt *time.Time
		if wo.DueAt.Valid {
			t := wo.DueAt.Time
			dueAt = &t
		}
		if wo.StartedAt.Valid {
			t := wo.StartedAt.Time
			startedAt = &t
		}
		if wo.CompletedAt.Valid {
			t := wo.CompletedAt.Time
			completedAt = &t
		}

		res = append(res, map[string]any{
			"id":                 uuid.UUID(wo.ID.Bytes).String(),
			"facility_id":        uuid.UUID(wo.FacilityID.Bytes).String(),
			"asset_id":           uuid.UUID(wo.AssetID.Bytes).String(),
			"asset_name":         assetName,
			"asset_code":         assetCode,
			"downtime_event_id":  uuid.UUID(wo.DowntimeEventID.Bytes).String(),
			"title":              wo.Title,
			"description":        wo.Description,
			"priority":           wo.Priority,
			"status":             wo.Status,
			"assigned_to_name":   assignedName,
			"created_by_name":    createdName,
			"due_at":             dueAt,
			"started_at":         startedAt,
			"completed_at":       completedAt,
			"resolution_summary": wo.ResolutionSummary,
			"created_at":         wo.CreatedAt.Time,
		})
	}

	httputil.WriteJSON(w, http.StatusOK, httputil.PaginatedResponse[map[string]any]{
		Items:      res,
		TotalCount: total,
		Limit:      limit,
		Offset:     offset,
	})
}

func (h *WorkOrderHandler) Get(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}
	workOrderID, err := uuid.Parse(chi.URLParam(r, "workOrderID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid work order ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	if _, _, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID); err != nil {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Access to facility denied")
		return
	}

	wo, err := h.woService.GetWorkOrder(r.Context(), facID, workOrderID)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusNotFound, httputil.CodeNotFound, "Work order not found")
		return
	}

	var assetName, assetCode, assignedName, createdName string
	if wo.AssetName.Valid {
		assetName = wo.AssetName.String
	}
	if wo.AssetCode.Valid {
		assetCode = wo.AssetCode.String
	}
	if wo.AssignedToName.Valid {
		assignedName = wo.AssignedToName.String
	}
	if wo.CreatedByName.Valid {
		createdName = wo.CreatedByName.String
	}

	var dueAt, startedAt, completedAt *time.Time
	if wo.DueAt.Valid {
		t := wo.DueAt.Time
		dueAt = &t
	}
	if wo.StartedAt.Valid {
		t := wo.StartedAt.Time
		startedAt = &t
	}
	if wo.CompletedAt.Valid {
		t := wo.CompletedAt.Time
		completedAt = &t
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":                 uuid.UUID(wo.ID.Bytes).String(),
		"facility_id":        uuid.UUID(wo.FacilityID.Bytes).String(),
		"asset_id":           uuid.UUID(wo.AssetID.Bytes).String(),
		"asset_name":         assetName,
		"asset_code":         assetCode,
		"downtime_event_id":  uuid.UUID(wo.DowntimeEventID.Bytes).String(),
		"title":              wo.Title,
		"description":        wo.Description,
		"priority":           wo.Priority,
		"status":             wo.Status,
		"assigned_to_name":   assignedName,
		"created_by_name":    createdName,
		"due_at":             dueAt,
		"started_at":         startedAt,
		"completed_at":       completedAt,
		"resolution_summary": wo.ResolutionSummary,
		"created_at":         wo.CreatedAt.Time,
	})
}

type UpdateStatusReq struct {
	Status string `json:"status"`
}

func (h *WorkOrderHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}
	workOrderID, err := uuid.Parse(chi.URLParam(r, "workOrderID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid work order ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	fac, membership, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID)
	if err != nil || !auth.Role(membership.Role).CanUpdateWorkOrders() {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Insufficient permissions to update work orders")
		return
	}
	authorizedOrgID := uuid.UUID(fac.OrganizationID.Bytes)

	var req UpdateStatusReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Malformed JSON request body")
		return
	}

	updated, err := h.woService.UpdateStatus(r.Context(), authorizedOrgID, facID, workOrderID, req.Status, uuid.UUID(authUser.User.ID.Bytes))
	if err != nil {
		if errors.Is(err, workorder.ErrInvalidStatusTransition) {
			httputil.WriteProblem(w, r, http.StatusConflict, httputil.CodeConflict, err.Error())
			return
		}
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":     uuid.UUID(updated.ID.Bytes).String(),
		"status": updated.Status,
	})
}

type AssignReq struct {
	TechnicianID uuid.UUID `json:"technician_id"`
}

func (h *WorkOrderHandler) Assign(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}
	workOrderID, err := uuid.Parse(chi.URLParam(r, "workOrderID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid work order ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	fac, membership, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID)
	if err != nil || !auth.Role(membership.Role).CanAssignWorkOrders() {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Insufficient permissions to assign work orders")
		return
	}
	authorizedOrgID := uuid.UUID(fac.OrganizationID.Bytes)

	var req AssignReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Malformed JSON request body")
		return
	}

	assigned, err := h.woService.AssignWorkOrder(r.Context(), authorizedOrgID, facID, workOrderID, req.TechnicianID, uuid.UUID(authUser.User.ID.Bytes))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":          uuid.UUID(assigned.ID.Bytes).String(),
		"assigned_to": req.TechnicianID.String(),
	})
}

type CompleteReq struct {
	ResolutionSummary string     `json:"resolution_summary"`
	CompletedAt       *time.Time `json:"completed_at"`
}

func (h *WorkOrderHandler) Complete(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}
	workOrderID, err := uuid.Parse(chi.URLParam(r, "workOrderID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid work order ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	fac, membership, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID)
	if err != nil || !auth.Role(membership.Role).CanUpdateWorkOrders() {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Insufficient permissions to complete work orders")
		return
	}
	authorizedOrgID := uuid.UUID(fac.OrganizationID.Bytes)

	var req CompleteReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Malformed JSON request body")
		return
	}

	completedAt := time.Now()
	if req.CompletedAt != nil && !req.CompletedAt.IsZero() {
		completedAt = *req.CompletedAt
	}

	completed, err := h.woService.CompleteWorkOrder(r.Context(), authorizedOrgID, facID, workOrderID, req.ResolutionSummary, completedAt, uuid.UUID(authUser.User.ID.Bytes))
	if err != nil {
		if errors.Is(err, workorder.ErrCompletionSummaryRequired) {
			httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, "Resolution summary is required to complete work order")
			return
		}
		if errors.Is(err, workorder.ErrInvalidStatusTransition) {
			httputil.WriteProblem(w, r, http.StatusConflict, httputil.CodeConflict, err.Error())
			return
		}
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":                 uuid.UUID(completed.ID.Bytes).String(),
		"status":             completed.Status,
		"completed_at":       completed.CompletedAt.Time,
		"resolution_summary": completed.ResolutionSummary,
	})
}

type AddNoteReq struct {
	Note string `json:"note"`
}

func (h *WorkOrderHandler) AddNote(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}
	workOrderID, err := uuid.Parse(chi.URLParam(r, "workOrderID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid work order ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	fac, _, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Access to facility denied")
		return
	}
	if _, err := h.woService.GetWorkOrder(r.Context(), facID, workOrderID); err != nil {
		httputil.WriteProblem(w, r, http.StatusNotFound, httputil.CodeNotFound, "Work order not found")
		return
	}
	orgID := uuid.UUID(fac.OrganizationID.Bytes)

	var req AddNoteReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Malformed JSON request body")
		return
	}

	note, err := h.woService.AddNote(r.Context(), orgID, workOrderID, uuid.UUID(authUser.User.ID.Bytes), req.Note)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"id":         uuid.UUID(note.ID.Bytes).String(),
		"note":       note.Note,
		"created_at": note.CreatedAt.Time,
	})
}

func (h *WorkOrderHandler) ListNotes(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}
	workOrderID, err := uuid.Parse(chi.URLParam(r, "workOrderID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid work order ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	if _, _, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID); err != nil {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Access to facility denied")
		return
	}
	if _, err := h.woService.GetWorkOrder(r.Context(), facID, workOrderID); err != nil {
		httputil.WriteProblem(w, r, http.StatusNotFound, httputil.CodeNotFound, "Work order not found")
		return
	}

	notes, err := h.woService.ListNotes(r.Context(), workOrderID)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Error listing work order notes")
		return
	}

	res := make([]map[string]any, 0, len(notes))
	for _, n := range notes {
		res = append(res, map[string]any{
			"id":          uuid.UUID(n.ID.Bytes).String(),
			"author_name": n.AuthorName,
			"note":        n.Note,
			"created_at":  n.CreatedAt.Time,
		})
	}

	httputil.WriteJSON(w, http.StatusOK, res)
}

// Schedules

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
