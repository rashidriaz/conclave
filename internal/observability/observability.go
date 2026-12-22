// Package observability exposes Conclave's Prometheus-scrapeable metrics:
// process-level resource gauges, and a small generic registry for request
// counts/latency that internal/middleware.Metrics feeds.
//
// ponytail: a hand-rolled minimal Prometheus text-exposition writer, not
// prometheus/client_golang - that library isn't already a dependency of
// this module, and the handful of metric shapes this phase actually needs
// (a few gauges, one counter+histogram pair keyed by method/path/status)
// don't need its full label-cardinality/registry machinery. Switch to it
// if Conclave's metric surface grows past what this file comfortably
// covers.
package observability

import (
	"fmt"
	"net/http"
	"runtime"
	"sync"
)

// requestKey identifies one (method, path, status) combination's counters.
type requestKey struct {
	method, path, status string
}

// Registry accumulates request counts and total latency per
// (method, path, status), plus whatever process gauges Handler reports
// at scrape time. Safe for concurrent use.
type Registry struct {
	mu       sync.Mutex
	requests map[requestKey]*requestStats
}

type requestStats struct {
	count       int64
	durationSum float64 // seconds
}

// NewRegistry creates an empty Registry.
func NewRegistry() *Registry {
	return &Registry{requests: make(map[requestKey]*requestStats)}
}

// RecordRequest adds one observation for (method, path, status) with the
// given duration. Called by internal/middleware.Metrics once per request.
func (r *Registry) RecordRequest(method, path, status string, durationSeconds float64) {
	key := requestKey{method, path, status}

	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.requests[key]
	if !ok {
		s = &requestStats{}
		r.requests[key] = s
	}
	s.count++
	s.durationSum += durationSeconds
}

// Handler returns an http.Handler serving r's metrics, plus Go process
// gauges (goroutine count, heap bytes allocated), in Prometheus's text
// exposition format at GET /metrics.
func (r *Registry) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")

		var mem runtime.MemStats
		runtime.ReadMemStats(&mem)
		fmt.Fprintf(w, "# HELP conclave_goroutines Number of goroutines running.\n")
		fmt.Fprintf(w, "# TYPE conclave_goroutines gauge\n")
		fmt.Fprintf(w, "conclave_goroutines %d\n", runtime.NumGoroutine())
		fmt.Fprintf(w, "# HELP conclave_heap_alloc_bytes Bytes of allocated heap objects.\n")
		fmt.Fprintf(w, "# TYPE conclave_heap_alloc_bytes gauge\n")
		fmt.Fprintf(w, "conclave_heap_alloc_bytes %d\n", mem.HeapAlloc)

		r.mu.Lock()
		defer r.mu.Unlock()

		fmt.Fprintf(w, "# HELP conclave_http_requests_total Total HTTP requests.\n")
		fmt.Fprintf(w, "# TYPE conclave_http_requests_total counter\n")
		for k, s := range r.requests {
			fmt.Fprintf(w, "conclave_http_requests_total{method=%q,path=%q,status=%q} %d\n",
				k.method, k.path, k.status, s.count)
		}

		fmt.Fprintf(w, "# HELP conclave_http_request_duration_seconds_sum Total HTTP request duration.\n")
		fmt.Fprintf(w, "# TYPE conclave_http_request_duration_seconds_sum counter\n")
		for k, s := range r.requests {
			fmt.Fprintf(w, "conclave_http_request_duration_seconds_sum{method=%q,path=%q,status=%q} %g\n",
				k.method, k.path, k.status, s.durationSum)
		}
	})
}
