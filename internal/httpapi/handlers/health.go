package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/plantops/plantops/internal/httputil"
	"github.com/plantops/plantops/internal/platform/database"
)

type HealthHandler struct {
	db *database.DB
}

func NewHealthHandler(db *database.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC(),
	})
}

func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := h.db.Ping(ctx); err != nil {
		httputil.WriteProblem(w, r, http.StatusServiceUnavailable,
			"SERVICE_UNAVAILABLE",
			"Database connection check failed",
		)
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"status":   "ready",
		"database": "connected",
		"time":     time.Now().UTC(),
	})
}
