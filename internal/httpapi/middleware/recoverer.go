package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/plantops/plantops/internal/httputil"
	"github.com/plantops/plantops/internal/platform/observability"
)

func Recoverer(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rvr := recover(); rvr != nil {
					if rvr == http.ErrAbortHandler {
						panic(rvr)
					}

					reqID, _ := r.Context().Value(observability.RequestIDKey).(string)
					stack := debug.Stack()

					logger.Error("panic recovered in http handler",
						slog.String("request_id", reqID),
						slog.String("panic", fmt.Sprintf("%v", rvr)),
						slog.String("stack", string(stack)),
						slog.String("method", r.Method),
						slog.String("path", r.URL.Path),
					)

					httputil.WriteProblem(w, r, http.StatusInternalServerError,
						httputil.CodeInternalServerError,
						"An internal server error occurred. Please contact support if the issue persists.",
					)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
