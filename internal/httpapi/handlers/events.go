package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/plantops/plantops/db/generated"
	"github.com/plantops/plantops/internal/httpapi/middleware"
	"github.com/plantops/plantops/internal/httputil"
	"github.com/plantops/plantops/internal/platform/events"
)

type EventsHandler struct {
	broker  *events.Broker
	queries *generated.Queries
}

func NewEventsHandler(broker *events.Broker, q *generated.Queries) *EventsHandler {
	return &EventsHandler{broker: broker, queries: q}
}

// Stream provides a real-time Server-Sent Events (SSE) feed for facility downtime & work order updates.
func (h *EventsHandler) Stream(w http.ResponseWriter, r *http.Request) {
	facilityID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	if _, _, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facilityID); err != nil {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Access to facility denied")
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Streaming unsupported")
		return
	}

	// Clear server write deadline for long-lived SSE connections
	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{})

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	_, _ = fmt.Fprintf(w, "event: connected\ndata: {\"facility_id\":%q}\n\n", facilityID.String())
	flusher.Flush()

	ch, cancel := h.broker.Subscribe(facilityID.String())
	defer cancel()

	keepalive := time.NewTicker(25 * time.Second)
	defer keepalive.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-keepalive.C:
			_, _ = fmt.Fprint(w, ": keepalive\n\n")
			flusher.Flush()
		case ev, open := <-ch:
			if !open {
				return
			}
			payload, err := json.Marshal(ev)
			if err != nil {
				continue
			}
			_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Type, payload)
			flusher.Flush()
		}
	}
}
