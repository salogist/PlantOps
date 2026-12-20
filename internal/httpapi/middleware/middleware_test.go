package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/plantops/plantops/internal/platform/cache"
)

type spyLimiter struct {
	mu    sync.Mutex
	keys  []string
	allow bool
}

func (s *spyLimiter) Allow(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.keys = append(s.keys, key)
	return s.allow
}

func TestLoggerInterceptorSupportsFlusherAndUnwrap(t *testing.T) {
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

	var sawFlusher bool
	var unwrappedMatch bool
	base := httptest.NewRecorder()

	h := Logger(logger, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f, ok := w.(http.Flusher)
		sawFlusher = ok
		if ok {
			f.Flush()
		}
		if u, ok := w.(interface{ Unwrap() http.ResponseWriter }); ok {
			unwrappedMatch = u.Unwrap() == base
		}
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/does/not/exist/123", nil)
	h.ServeHTTP(base, req)

	if !sawFlusher {
		t.Fatal("expected wrapped ResponseWriter to implement http.Flusher")
	}
	if !unwrappedMatch {
		t.Fatal("expected Unwrap() to return underlying ResponseWriter")
	}
	if !base.Flushed {
		t.Fatal("expected Flush() to delegate to underlying ResponseWriter")
	}
	if !strings.Contains(logBuf.String(), `"route":"unmatched"`) {
		t.Fatalf("expected unmatched route label in log, got: %s", logBuf.String())
	}
}

func TestCORSCredentialsAndHeaders(t *testing.T) {
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	t.Run("wildcard never allows credentials", func(t *testing.T) {
		h := CORS([]string{"*"})(okHandler)
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/test", nil)
		req.Header.Set("Origin", "https://evil.example")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Fatalf("expected *, got %q", got)
		}
		if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "" {
			t.Fatalf("expected empty Allow-Credentials with wildcard, got %q", got)
		}
		if !strings.Contains(rec.Header().Get("Access-Control-Allow-Headers"), "Idempotency-Key") {
			t.Fatalf("expected Idempotency-Key in Allow-Headers, got %q", rec.Header().Get("Access-Control-Allow-Headers"))
		}
	})

	t.Run("explicit origin allows credentials and sets Vary", func(t *testing.T) {
		h := CORS([]string{"http://localhost:5173"})(okHandler)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
		req.Header.Set("Origin", "http://localhost:5173")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
			t.Fatalf("expected echoed origin, got %q", got)
		}
		if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
			t.Fatalf("expected true, got %q", got)
		}
		if got := rec.Header().Get("Vary"); got != "Origin" {
			t.Fatalf("expected Vary: Origin, got %q", got)
		}
		if !strings.Contains(rec.Header().Get("Access-Control-Expose-Headers"), "Idempotent-Replayed") {
			t.Fatalf("expected Idempotent-Replayed in Expose-Headers, got %q", rec.Header().Get("Access-Control-Expose-Headers"))
		}
	})
}

func TestIdempotencyHardening(t *testing.T) {
	store := cache.NewMemoryCache()

	t.Run("rejects overly long key", func(t *testing.T) {
		h := Idempotency(store, time.Minute)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
		}))
		req := httptest.NewRequest(http.MethodPost, "/api/v1/items", nil)
		req.Header.Set("Idempotency-Key", strings.Repeat("a", maxIdempotencyKeyLen+1))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("does not cache 4xx responses", func(t *testing.T) {
		calls := 0
		h := Idempotency(store, time.Minute)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls++
			if calls == 1 {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"bad"}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"ok":true}`))
		}))

		req1 := httptest.NewRequest(http.MethodPost, "/api/v1/items", nil)
		req1.Header.Set("Idempotency-Key", "retry-after-400")
		rec1 := httptest.NewRecorder()
		h.ServeHTTP(rec1, req1)
		if rec1.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec1.Code)
		}

		req2 := httptest.NewRequest(http.MethodPost, "/api/v1/items", nil)
		req2.Header.Set("Idempotency-Key", "retry-after-400")
		rec2 := httptest.NewRecorder()
		h.ServeHTTP(rec2, req2)
		if rec2.Code != http.StatusCreated {
			t.Fatalf("expected 201 after retry, got %d", rec2.Code)
		}

		req3 := httptest.NewRequest(http.MethodPost, "/api/v1/items", nil)
		req3.Header.Set("Idempotency-Key", "retry-after-400")
		rec3 := httptest.NewRecorder()
		h.ServeHTTP(rec3, req3)
		if rec3.Code != http.StatusCreated || rec3.Header().Get("Idempotent-Replayed") != "true" {
			t.Fatalf("expected replayed 201, got code=%d replayed=%q", rec3.Code, rec3.Header().Get("Idempotent-Replayed"))
		}
		if calls != 2 {
			t.Fatalf("expected handler called twice, got %d", calls)
		}
	})

	t.Run("rejects concurrent duplicate in-flight key", func(t *testing.T) {
		started := make(chan struct{})
		release := make(chan struct{})
		h := Idempotency(store, time.Minute)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			close(started)
			<-release
			w.WriteHeader(http.StatusCreated)
		}))

		var wg sync.WaitGroup
		wg.Add(1)
		rec1 := httptest.NewRecorder()
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodPost, "/api/v1/items", nil)
			req.Header.Set("Idempotency-Key", "inflight-key")
			h.ServeHTTP(rec1, req)
		}()

		<-started
		req2 := httptest.NewRequest(http.MethodPost, "/api/v1/items", nil)
		req2.Header.Set("Idempotency-Key", "inflight-key")
		rec2 := httptest.NewRecorder()
		h.ServeHTTP(rec2, req2)

		close(release)
		wg.Wait()

		if rec2.Code != http.StatusConflict {
			t.Fatalf("expected 409 for concurrent duplicate, got %d", rec2.Code)
		}
		if rec1.Code != http.StatusCreated {
			t.Fatalf("expected 201 for first request, got %d", rec1.Code)
		}
	})
}

func TestRateLimitIgnoresSpoofedProxyHeaders(t *testing.T) {
	limiter := &spyLimiter{allow: true}
	h := RateLimit(limiter)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	req.RemoteAddr = "198.51.100.10:54321"
	req.Header.Set("X-Forwarded-For", "203.0.113.1")
	req.Header.Set("X-Real-IP", "203.0.113.2")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if len(limiter.keys) != 1 || limiter.keys[0] != "198.51.100.10" {
		t.Fatalf("expected rate limit key 198.51.100.10, got %v", limiter.keys)
	}
}
