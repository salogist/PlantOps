package middleware

import (
	"net"
	"net/http"
	"strings"

	"github.com/plantops/plantops/internal/httputil"
	"github.com/plantops/plantops/internal/platform/ratelimit"
)

func RateLimit(limiter ratelimit.RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := getClientIP(r)
			if !limiter.Allow(ip) {
				w.Header().Set("Retry-After", "60")
				httputil.WriteProblem(w, r, http.StatusTooManyRequests,
					httputil.CodeRateLimited,
					"Rate limit exceeded. Please wait before making more requests.",
				)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func getClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	if xrip := r.Header.Get("X-Real-IP"); xrip != "" {
		return strings.TrimSpace(xrip)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}
