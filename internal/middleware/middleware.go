// Package middleware provides Conclave's standard HTTP middleware stack,
// applied in this fixed order (outermost first): Recovery, then
// CorrelationID, then Logging. Chain applies all three in that order -
// Recovery must be outermost so it also catches a panic raised inside
// CorrelationID or Logging themselves, not just inside the final handler.
package middleware

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"conclave/internal/cerrors"
	"conclave/internal/clog"
	"conclave/internal/observability"
)

type correlationIDKey struct{}

// CorrelationIDFromContext returns the correlation ID this request's
// CorrelationID middleware attached, or "" if none is present (e.g. a
// context that never went through the middleware, such as in a test).
func CorrelationIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(correlationIDKey{}).(string)
	return id
}

// Recovery recovers a panic anywhere in next, logs it at Error level (a
// panic always needs human attention), and writes a generic 500 instead
// of letting the panic crash the process or leak a stack trace to the
// client.
func Recovery(log *clog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				err, ok := rec.(error)
				if !ok {
					err = fmt.Errorf("%v", rec)
				}
				log.Error("panic recovered", err, "method", r.Method, "path", r.URL.Path)
				cerrors.WriteHTTP(w, err)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// CorrelationID reuses an incoming X-Correlation-ID header if present (so
// a caller's own tracing ID propagates instead of being replaced), or
// generates a new one, and attaches it to the request context and
// response header.
func CorrelationID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Correlation-ID")
		if id == "" {
			id = uuid.NewString()
		}
		w.Header().Set("X-Correlation-ID", id)
		ctx := context.WithValue(r.Context(), correlationIDKey{}, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// statusWriter captures the status code a handler wrote, since
// http.ResponseWriter has no getter for it.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// Logging logs every request's method, path, status, and duration at
// Info level once it completes, tagged with this request's correlation
// ID. Must run after CorrelationID so that ID is in the context.
func Logging(log *clog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(sw, r)

		log.WithCorrelationID(CorrelationIDFromContext(r.Context())).Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

// Metrics records every request's method, path, status, and duration
// into reg (see internal/observability), for Prometheus to scrape. The
// path is normalized first (see normalizeMetricsPath) so the metric
// label never grows one series per distinct resource id requested.
// Optional: include it in a service's stack alongside Logging - order
// relative to Logging doesn't matter, since each only reads what next
// already wrote.
func Metrics(reg *observability.Registry, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(sw, r)

		reg.RecordRequest(r.Method, normalizeMetricsPath(r.URL.Path), strconv.Itoa(sw.status), time.Since(start).Seconds())
	})
}

// idSegment matches a path segment that looks like a UUID - the shape of
// every id in Conclave's schema ("uuid PRIMARY KEY DEFAULT
// gen_random_uuid()" throughout internal/db/migrations).
var idSegment = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// normalizeMetricsPath replaces a path segment that looks like a resource
// id (a UUID, or a run of digits) with a fixed placeholder, so the metric
// label built from it stays bounded no matter how many distinct
// tickets/runs/etc. get requested. Recording the raw path directly would
// give every id its own Prometheus time series, growing without bound as
// more of them are created - unlike Logging, which keeps the real path,
// since a log line is not a persistent, cardinality-bounded series.
func normalizeMetricsPath(path string) string {
	segments := strings.Split(path, "/")
	for i, seg := range segments {
		if seg != "" && (idSegment.MatchString(seg) || isAllDigits(seg)) {
			segments[i] = ":id"
		}
	}
	return strings.Join(segments, "/")
}

func isAllDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// Chain wraps next in Recovery, then CorrelationID, then Logging, in the
// fixed order the package doc describes.
func Chain(log *clog.Logger, next http.Handler) http.Handler {
	return Recovery(log, CorrelationID(Logging(log, next)))
}
