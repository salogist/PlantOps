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
	"github.com/plantops/plantops/internal/downtime"
	"github.com/plantops/plantops/internal/httpapi/middleware"
	"github.com/plantops/plantops/internal/httputil"
	"github.com/plantops/plantops/internal/platform/events"
)

type DowntimeHandler struct {
	dtService *downtime.Service
	queries   *generated.Queries
	broker    *events.Broker
}

func NewDowntimeHandler(dtService *downtime.Service, q *generated.Queries, broker *events.Broker) *DowntimeHandler {
	return &DowntimeHandler{dtService: dtService, queries: q, broker: broker}
}

type ReportDowntimeReq struct {
	AssetID          *uuid.UUID `json:"asset_id"`
	ProductionLineID *uuid.UUID `json:"production_line_id"`
	Category         string     `json:"category"`
	Description      string     `json:"description"`
	StartedAt        *time.Time `json:"started_at"`
}

func (h *DowntimeHandler) Report(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	fac, membership, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID)
	if err != nil || !auth.Role(membership.Role).CanReportDowntime() {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Insufficient permissions to report downtime")
		return
	}
	authorizedOrgID := uuid.UUID(fac.OrganizationID.Bytes)

	var req ReportDowntimeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Malformed JSON request body")
		return
	}

	startedAt := time.Now()
	if req.StartedAt != nil && !req.StartedAt.IsZero() {
		startedAt = *req.StartedAt
	}

	event, err := h.dtService.ReportDowntime(r.Context(), authorizedOrgID, facID, downtime.ReportDowntimeParams{
		AssetID:          req.AssetID,
		ProductionLineID: req.ProductionLineID,
		Category:         req.Category,
		Description:      req.Description,
		StartedAt:        startedAt,
	}, uuid.UUID(authUser.User.ID.Bytes))
	if err != nil {
		if errors.Is(err, downtime.ErrDuplicateOpenDowntime) {
			httputil.WriteProblem(w, r, http.StatusConflict, httputil.CodeConflict, "This asset already has an open downtime event")
			return
		}
		if errors.Is(err, downtime.ErrInvalidCategory) {
			httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, "Invalid downtime category")
			return
		}
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	h.broker.Publish(facID.String(), events.Event{
		Type:     "downtime.reported",
		EntityID: uuid.UUID(event.ID.Bytes).String(),
	})

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"id":         uuid.UUID(event.ID.Bytes).String(),
		"category":   event.Category,
		"status":     event.Status,
		"started_at": event.StartedAt.Time,
	})
}

func (h *DowntimeHandler) List(w http.ResponseWriter, r *http.Request) {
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

	filter := downtime.ListDowntimeFilter{
		Limit:  limit,
		Offset: offset,
	}

	if assetStr := r.URL.Query().Get("asset_id"); assetStr != "" {
		if aID, err := uuid.Parse(assetStr); err == nil {
			filter.AssetID = &aID
		}
	}
	if lineStr := r.URL.Query().Get("production_line_id"); lineStr != "" {
		if lID, err := uuid.Parse(lineStr); err == nil {
			filter.ProductionLineID = &lID
		}
	}
	if statusStr := r.URL.Query().Get("status"); statusStr != "" {
		filter.Status = &statusStr
	}
	if catStr := r.URL.Query().Get("category"); catStr != "" {
		filter.Category = &catStr
	}
	if fromStr := r.URL.Query().Get("from"); fromStr != "" {
		if t, err := time.Parse(time.RFC3339, fromStr); err == nil {
			filter.From = &t
		}
	}
	if toStr := r.URL.Query().Get("to"); toStr != "" {
		if t, err := time.Parse(time.RFC3339, toStr); err == nil {
			filter.To = &t
		}
	}

	items, total, err := h.dtService.ListDowntimeEvents(r.Context(), facID, filter)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Error listing downtime events")
		return
	}

	res := make([]map[string]any, 0, len(items))
	for _, e := range items {
		var endedAt *time.Time
		var durationMinutes float64
		if e.EndedAt.Valid {
			t := e.EndedAt.Time
			endedAt = &t
			durationMinutes = t.Sub(e.StartedAt.Time).Minutes()
		} else if e.Status == "open" {
			durationMinutes = time.Since(e.StartedAt.Time).Minutes()
		}

		var assetName, assetCode, lineName, reportedBy string
		if e.AssetName.Valid {
			assetName = e.AssetName.String
		}
		if e.AssetCode.Valid {
			assetCode = e.AssetCode.String
		}
		if e.ProductionLineName.Valid {
			lineName = e.ProductionLineName.String
		}
		if e.ReportedByName.Valid {
			reportedBy = e.ReportedByName.String
		}

		res = append(res, map[string]any{
			"id":                   uuid.UUID(e.ID.Bytes).String(),
			"facility_id":          uuid.UUID(e.FacilityID.Bytes).String(),
			"asset_id":             uuid.UUID(e.AssetID.Bytes).String(),
			"asset_name":           assetName,
			"asset_code":           assetCode,
			"production_line_id":   uuid.UUID(e.ProductionLineID.Bytes).String(),
			"production_line_name": lineName,
			"category":             e.Category,
			"description":          e.Description,
			"started_at":           e.StartedAt.Time,
			"ended_at":             endedAt,
			"duration_minutes":     durationMinutes,
			"status":               e.Status,
			"reported_by_name":     reportedBy,
			"created_at":           e.CreatedAt.Time,
		})
	}

	httputil.WriteJSON(w, http.StatusOK, httputil.PaginatedResponse[map[string]any]{
		Items:      res,
		TotalCount: total,
		Limit:      limit,
		Offset:     offset,
	})
}

func (h *DowntimeHandler) Get(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}
	eventID, err := uuid.Parse(chi.URLParam(r, "eventID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid downtime event ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	if _, _, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID); err != nil {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Access to facility denied")
		return
	}

	e, err := h.dtService.GetDowntimeEvent(r.Context(), facID, eventID)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusNotFound, httputil.CodeNotFound, "Downtime event not found")
		return
	}

	var endedAt *time.Time
	var durationMinutes float64
	if e.EndedAt.Valid {
		t := e.EndedAt.Time
		endedAt = &t
		durationMinutes = t.Sub(e.StartedAt.Time).Minutes()
	} else if e.Status == "open" {
		durationMinutes = time.Since(e.StartedAt.Time).Minutes()
	}

	var assetName, assetCode, lineName, reportedBy string
	if e.AssetName.Valid {
		assetName = e.AssetName.String
	}
	if e.AssetCode.Valid {
		assetCode = e.AssetCode.String
	}
	if e.ProductionLineName.Valid {
		lineName = e.ProductionLineName.String
	}
	if e.ReportedByName.Valid {
		reportedBy = e.ReportedByName.String
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":                   uuid.UUID(e.ID.Bytes).String(),
		"facility_id":          uuid.UUID(e.FacilityID.Bytes).String(),
		"asset_id":             uuid.UUID(e.AssetID.Bytes).String(),
		"asset_name":           assetName,
		"asset_code":           assetCode,
		"production_line_id":   uuid.UUID(e.ProductionLineID.Bytes).String(),
		"production_line_name": lineName,
		"category":             e.Category,
		"description":          e.Description,
		"started_at":           e.StartedAt.Time,
		"ended_at":             endedAt,
		"duration_minutes":     durationMinutes,
		"status":               e.Status,
		"reported_by_name":     reportedBy,
		"created_at":           e.CreatedAt.Time,
	})
}

type ResolveDowntimeReq struct {
	EndedAt *time.Time `json:"ended_at"`
}

func (h *DowntimeHandler) Resolve(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}
	eventID, err := uuid.Parse(chi.URLParam(r, "eventID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid downtime event ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	fac, membership, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID)
	if err != nil || !auth.Role(membership.Role).CanResolveDowntime() {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Insufficient permissions to resolve downtime")
		return
	}
	authorizedOrgID := uuid.UUID(fac.OrganizationID.Bytes)

	var req ResolveDowntimeReq
	_ = json.NewDecoder(r.Body).Decode(&req)

	endedAt := time.Now()
	if req.EndedAt != nil && !req.EndedAt.IsZero() {
		endedAt = *req.EndedAt
	}

	resolved, err := h.dtService.ResolveDowntime(r.Context(), authorizedOrgID, facID, eventID, endedAt, uuid.UUID(authUser.User.ID.Bytes))
	if err != nil {
		if errors.Is(err, downtime.ErrEventNotFound) {
			httputil.WriteProblem(w, r, http.StatusNotFound, httputil.CodeNotFound, "Downtime event not found")
			return
		}
		if errors.Is(err, downtime.ErrEventNotOpen) {
			httputil.WriteProblem(w, r, http.StatusConflict, httputil.CodeConflict, "Downtime event is not open")
			return
		}
		if errors.Is(err, downtime.ErrInvalidTimeRange) {
			httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, "ended_at must be after started_at")
			return
		}
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	h.broker.Publish(facID.String(), events.Event{
		Type:     "downtime.resolved",
		EntityID: uuid.UUID(resolved.ID.Bytes).String(),
	})

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":       uuid.UUID(resolved.ID.Bytes).String(),
		"status":   resolved.Status,
		"ended_at": resolved.EndedAt.Time,
	})
}

func (h *DowntimeHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}
	eventID, err := uuid.Parse(chi.URLParam(r, "eventID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid downtime event ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	fac, membership, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID)
	if err != nil || !auth.Role(membership.Role).CanResolveDowntime() {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Insufficient permissions to cancel downtime")
		return
	}
	authorizedOrgID := uuid.UUID(fac.OrganizationID.Bytes)

	cancelled, err := h.dtService.CancelDowntime(r.Context(), authorizedOrgID, facID, eventID, uuid.UUID(authUser.User.ID.Bytes))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	h.broker.Publish(facID.String(), events.Event{
		Type:     "downtime.cancelled",
		EntityID: uuid.UUID(cancelled.ID.Bytes).String(),
	})

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":     uuid.UUID(cancelled.ID.Bytes).String(),
		"status": cancelled.Status,
	})
}
