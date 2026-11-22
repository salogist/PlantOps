package observability

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

type Metrics struct {
	mu              sync.RWMutex
	requestsTotal   map[string]uint64
	activeRequests  int64
	durationBuckets map[string]map[float64]uint64
	durationSum     map[string]float64
	durationCount   map[string]uint64
}

var defaultBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0, 10.0}

func NewMetrics() *Metrics {
	return &Metrics{
		requestsTotal:   make(map[string]uint64),
		durationBuckets: make(map[string]map[float64]uint64),
		durationSum:     make(map[string]float64),
		durationCount:   make(map[string]uint64),
	}
}

func (m *Metrics) IncActive() {
	atomic.AddInt64(&m.activeRequests, 1)
}

func (m *Metrics) DecActive() {
	atomic.AddInt64(&m.activeRequests, -1)
}

func (m *Metrics) RecordRequest(method, path string, status int, duration time.Duration) {
	key := fmt.Sprintf(`method="%s",path="%s",status="%d"`, method, path, status)
	durationSec := duration.Seconds()

	m.mu.Lock()
	defer m.mu.Unlock()

	m.requestsTotal[key]++
	m.durationSum[key] += durationSec
	m.durationCount[key]++

	if _, ok := m.durationBuckets[key]; !ok {
		m.durationBuckets[key] = make(map[float64]uint64)
	}
	for _, b := range defaultBuckets {
		if durationSec <= b {
			m.durationBuckets[key][b]++
		}
	}
}

func (m *Metrics) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		m.WritePrometheus(w)
	}
}

func (m *Metrics) WritePrometheus(w io.Writer) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	fmt.Fprintf(w, "# HELP http_requests_active Current number of active HTTP requests\n")
	fmt.Fprintf(w, "# TYPE http_requests_active gauge\n")
	fmt.Fprintf(w, "http_requests_active %d\n\n", atomic.LoadInt64(&m.activeRequests))

	fmt.Fprintf(w, "# HELP http_requests_total Total number of HTTP requests\n")
	fmt.Fprintf(w, "# TYPE http_requests_total counter\n")
	for key, count := range m.requestsTotal {
		fmt.Fprintf(w, "http_requests_total{%s} %d\n", key, count)
	}
	fmt.Fprintln(w)

	fmt.Fprintf(w, "# HELP http_request_duration_seconds HTTP request duration in seconds\n")
	fmt.Fprintf(w, "# TYPE http_request_duration_seconds histogram\n")
	for key, buckets := range m.durationBuckets {
		var cumulative uint64
		for _, b := range defaultBuckets {
			cumulative += buckets[b]
			fmt.Fprintf(w, "http_request_duration_seconds_bucket{%s,le=\"%g\"} %d\n", key, b, cumulative)
		}
		fmt.Fprintf(w, "http_request_duration_seconds_bucket{%s,le=\"+Inf\"} %d\n", key, m.durationCount[key])
		fmt.Fprintf(w, "http_request_duration_seconds_sum{%s} %g\n", key, m.durationSum[key])
		fmt.Fprintf(w, "http_request_duration_seconds_count{%s} %d\n", key, m.durationCount[key])
	}
}
