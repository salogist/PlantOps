package middleware

import (
	"net/http"

	"github.com/plantops/plantops/internal/httputil"
)

func BodyLimit(maxBytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.ContentLength > maxBytes {
				httputil.WriteProblem(w, r, http.StatusRequestEntityTooLarge,
					httputil.CodePayloadTooLarge,
					"Request entity exceeds allowed maximum size limit",
				)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			next.ServeHTTP(w, r)
		})
	}
}
