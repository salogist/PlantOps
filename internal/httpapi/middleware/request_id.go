package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/plantops/plantops/internal/platform/observability"
)

const HeaderXRequestID = "X-Request-Id"

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := r.Header.Get(HeaderXRequestID)
		if reqID == "" {
			reqID = uuid.NewString()
		}

		w.Header().Set(HeaderXRequestID, reqID)
		ctx := context.WithValue(r.Context(), observability.RequestIDKey, reqID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
