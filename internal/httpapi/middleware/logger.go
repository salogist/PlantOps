package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/plantops/plantops/internal/platform/observability"
)

type responseWriterInterceptor struct {
	http.ResponseWriter
	statusCode   int
	bytesWritten int
}

func (w *responseWriterInterceptor) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *responseWriterInterceptor) Write(b []byte) (int, error) {
	if w.statusCode == 0 {
		w.statusCode = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytesWritten += n
	return n, err
}

func Logger(logger *slog.Logger, metrics *observability.Metrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			if metrics != nil {
				metrics.IncActive()
				defer metrics.DecActive()
			}

			ww := &responseWriterInterceptor{ResponseWriter: w}
			next.ServeHTTP(ww, r)

			duration := time.Since(start)
			status := ww.statusCode
			if status == 0 {
				status = http.StatusOK
			}

			if metrics != nil {
				metrics.RecordRequest(r.Method, r.URL.Path, status, duration)
			}

			reqID, _ := r.Context().Value(observability.RequestIDKey).(string)
			logger.Info("http request completed",
				slog.String("request_id", reqID),
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", status),
				slog.Duration("duration", duration),
				slog.String("client_ip", r.RemoteAddr),
				slog.Int("bytes", ww.bytesWritten),
			)
		})
	}
}
