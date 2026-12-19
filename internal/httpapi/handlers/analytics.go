package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/plantops/plantops/db/generated"
	"github.com/plantops/plantops/internal/analytics"
	"github.com/plantops/plantops/internal/httpapi/middleware"
	"github.com/plantops/plantops/internal/httputil"
)

type AnalyticsHandler struct {
	analyticsService *analytics.Service
	queries          *generated.Queries
}

func NewAnalyticsHandler(analyticsService *analytics.Service, q *generated.Queries) *AnalyticsHandler {
	return &AnalyticsHandler{analyticsService: analyticsService, queries: q}
}

func (h *AnalyticsHandler) DowntimeSummary(w http.ResponseWriter, r *http.Request) {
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

	from, to := parseDateRange(r)
	summary, err := h.analyticsService.GetDowntimeSummary(r.Context(), facID, from, to)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Error retrieving downtime summary")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, summary)
}

func (h *AnalyticsHandler) ByCategory(w http.ResponseWriter, r *http.Request) {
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

	from, to := parseDateRange(r)
	rows, err := h.analyticsService.GetDowntimeByCategory(r.Context(), facID, from, to)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Error retrieving downtime categories")
		return
	}

	res := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		res = append(res, map[string]any{
			"category":      r.Category,
			"event_count":   r.EventCount,
			"total_minutes": r.TotalMinutes,
		})
	}

	httputil.WriteJSON(w, http.StatusOK, res)
}

func (h *AnalyticsHandler) TopAssets(w http.ResponseWriter, r *http.Request) {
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

	limit := 10
	if lStr := r.URL.Query().Get("limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 {
			limit = l
		}
	}

	from, to := parseDateRange(r)
	rows, err := h.analyticsService.GetTopDowntimeAssets(r.Context(), facID, limit, from, to)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Error retrieving top downtime assets")
		return
	}

	res := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		res = append(res, map[string]any{
			"asset_id":      uuid.UUID(r.AssetID.Bytes).String(),
			"asset_name":    r.AssetName,
			"asset_code":    r.AssetCode,
			"event_count":   r.EventCount,
			"total_minutes": r.TotalMinutes,
		})
	}

	httputil.WriteJSON(w, http.StatusOK, res)
}

func (h *AnalyticsHandler) WorkOrders(w http.ResponseWriter, r *http.Request) {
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

	from, to := parseDateRange(r)
	metrics, err := h.analyticsService.GetWorkOrderMetrics(r.Context(), facID, from, to)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Error retrieving work order metrics")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"total_work_orders":      metrics.TotalWorkOrders,
		"open_count":             metrics.OpenCount,
		"in_progress_count":      metrics.InProgressCount,
		"on_hold_count":          metrics.OnHoldCount,
		"completed_count":        metrics.CompletedCount,
		"cancelled_count":        metrics.CancelledCount,
		"overdue_count":          metrics.OverdueCount,
		"avg_completion_minutes": metrics.AvgCompletionMinutes,
	})
}

func (h *AnalyticsHandler) ExportCSV(w http.ResponseWriter, r *http.Request) {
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

	from, to := parseDateRange(r)

	filename := fmt.Sprintf("downtime-export-%s-%s.csv", facID.String()[:8], time.Now().Format("20060102-150405"))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))

	if err := h.analyticsService.ExportDowntimeCSV(r.Context(), facID, from, to, w); err != nil {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Error generating CSV export")
		return
	}
}

func parseDateRange(r *http.Request) (from, to *time.Time) {
	if fStr := r.URL.Query().Get("from"); fStr != "" {
		if t, err := time.Parse(time.RFC3339, fStr); err == nil {
			from = &t
		}
	}
	if tStr := r.URL.Query().Get("to"); tStr != "" {
		if t, err := time.Parse(time.RFC3339, tStr); err == nil {
			to = &t
		}
	}
	return from, to
}
