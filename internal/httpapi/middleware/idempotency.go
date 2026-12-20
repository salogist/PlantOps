package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/plantops/plantops/internal/httputil"
	"github.com/plantops/plantops/internal/platform/cache"
)

const maxIdempotencyKeyLen = 255

type cachedHTTPResponse struct {
	StatusCode  int    `json:"status_code"`
	ContentType string `json:"content_type"`
	Body        []byte `json:"body"`
}

type responseRecorder struct {
	http.ResponseWriter
	statusCode int
	body       bytes.Buffer
}

func (r *responseRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	if r.statusCode == 0 {
		r.statusCode = http.StatusOK
	}
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}

// Idempotency replays cached responses for retried POST requests carrying an Idempotency-Key header.
// Only non-4xx/5xx responses are cached so validation and transient errors remain retryable.
func Idempotency(store cache.Cache, ttl time.Duration) func(http.Handler) http.Handler {
	// ponytail: in-process in-flight map; use Redis SET NX if multi-replica duplicate races matter.
	var inflightMu sync.Mutex
	inflight := make(map[string]struct{})

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if store == nil || r.Method != http.MethodPost {
				next.ServeHTTP(w, r)
				return
			}

			idemKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
			if idemKey == "" {
				next.ServeHTTP(w, r)
				return
			}
			if len(idemKey) > maxIdempotencyKeyLen {
				httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Idempotency-Key header too long")
				return
			}

			actor := "anon"
			if authUser := GetAuthUser(r.Context()); authUser != nil {
				actor = uuid.UUID(authUser.User.ID.Bytes).String()
			}
			cacheKey := "idem:" + actor + ":" + r.Method + ":" + r.URL.Path + ":" + idemKey

			if raw, ok := store.Get(r.Context(), cacheKey); ok {
				var saved cachedHTTPResponse
				if err := json.Unmarshal(raw, &saved); err == nil {
					if saved.ContentType != "" {
						w.Header().Set("Content-Type", saved.ContentType)
					}
					w.Header().Set("Idempotent-Replayed", "true")
					w.WriteHeader(saved.StatusCode)
					_, _ = w.Write(saved.Body)
					return
				}
			}

			inflightMu.Lock()
			if _, busy := inflight[cacheKey]; busy {
				inflightMu.Unlock()
				httputil.WriteProblem(w, r, http.StatusConflict, httputil.CodeConflict, "Duplicate request with same Idempotency-Key is currently in progress")
				return
			}
			inflight[cacheKey] = struct{}{}
			inflightMu.Unlock()
			defer func() {
				inflightMu.Lock()
				delete(inflight, cacheKey)
				inflightMu.Unlock()
			}()

			rec := &responseRecorder{ResponseWriter: w}
			next.ServeHTTP(rec, r)

			status := rec.statusCode
			if status == 0 {
				status = http.StatusOK
			}
			if status >= 200 && status < 400 {
				payload, err := json.Marshal(cachedHTTPResponse{
					StatusCode:  status,
					ContentType: w.Header().Get("Content-Type"),
					Body:        rec.body.Bytes(),
				})
				if err == nil {
					store.Set(r.Context(), cacheKey, payload, ttl)
				}
			}
		})
	}
}
