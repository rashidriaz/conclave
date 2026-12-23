package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"conclave/internal/clog"
	"conclave/internal/observability"
)

func decodeLines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var recs []map[string]any
	for _, line := range bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		var rec map[string]any
		if err := json.Unmarshal(line, &rec); err != nil {
			t.Fatalf("decode JSON log line %q: %v", line, err)
		}
		recs = append(recs, rec)
	}
	return recs
}

func TestCorrelationIDGeneratesWhenMissing(t *testing.T) {
	var gotID string
	handler := CorrelationID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotID = CorrelationIDFromContext(r.Context())
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if gotID == "" {
		t.Fatal("expected a generated correlation ID in the request context")
	}
	if rec.Header().Get("X-Correlation-ID") != gotID {
		t.Fatalf("response header = %q, want it to match context ID %q", rec.Header().Get("X-Correlation-ID"), gotID)
	}
}

func TestCorrelationIDReusesIncomingHeader(t *testing.T) {
	var gotID string
	handler := CorrelationID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotID = CorrelationIDFromContext(r.Context())
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Correlation-ID", "caller-supplied-id")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if gotID != "caller-supplied-id" {
		t.Fatalf("context ID = %q, want caller-supplied-id (should be reused, not replaced)", gotID)
	}
}

func TestRecoveryCatchesPanicAndReturns500(t *testing.T) {
	var buf bytes.Buffer
	log := clog.New(&buf, "test")
	handler := Recovery(log, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	recs := decodeLines(t, &buf)
	if len(recs) != 1 || recs[0]["level"] != "ERROR" {
		t.Fatalf("log records = %+v, want exactly one ERROR record", recs)
	}
}

func TestLoggingRecordsMethodPathStatusDuration(t *testing.T) {
	var buf bytes.Buffer
	log := clog.New(&buf, "test")
	handler := Logging(log, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	}))

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/tickets", nil))

	recs := decodeLines(t, &buf)
	if len(recs) != 1 {
		t.Fatalf("log records = %+v, want exactly one", recs)
	}
	rec := recs[0]
	if rec["method"] != "POST" || rec["path"] != "/tickets" {
		t.Fatalf("method/path = %v/%v, want POST//tickets", rec["method"], rec["path"])
	}
	if rec["status"] != float64(http.StatusCreated) {
		t.Fatalf("status = %v, want 201", rec["status"])
	}
	if _, ok := rec["duration_ms"]; !ok {
		t.Fatal("expected a duration_ms field")
	}
}

func TestMetricsRecordsRequestIntoRegistry(t *testing.T) {
	reg := observability.NewRegistry()
	handler := Metrics(reg, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/brew", nil))

	rec := httptest.NewRecorder()
	reg.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if !bytes.Contains(rec.Body.Bytes(), []byte(`method="GET",path="/brew",status="418"`)) {
		t.Fatalf("expected a recorded GET /brew 418 request, got:\n%s", rec.Body.String())
	}
}

func TestChainSetsCorrelationIDEvenWhenHandlerPanics(t *testing.T) {
	var buf bytes.Buffer
	log := clog.New(&buf, "test")
	handler := Chain(log, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if rec.Header().Get("X-Correlation-ID") == "" {
		t.Fatal("expected a correlation ID header even though the handler panicked")
	}
}

func TestChainLogsRequestOnSuccess(t *testing.T) {
	var buf bytes.Buffer
	log := clog.New(&buf, "test")
	handler := Chain(log, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/health", nil))

	recs := decodeLines(t, &buf)
	if len(recs) != 1 || recs[0]["path"] != "/health" || recs[0]["correlation_id"] == "" {
		t.Fatalf("log records = %+v, want one request-log record with a correlation_id", recs)
	}
}

func TestNormalizeMetricsPathReplacesUUIDAndNumericSegments(t *testing.T) {
	cases := map[string]string{
		"/tickets/3fa85f64-5717-4562-b3fc-2c963f66afa6":           "/tickets/:id",
		"/tickets/3fa85f64-5717-4562-b3fc-2c963f66afa6/sub-tasks": "/tickets/:id/sub-tasks",
		"/runs/42/status": "/runs/:id/status",
		"/health":         "/health",
		"/":               "/",
	}
	for in, want := range cases {
		if got := normalizeMetricsPath(in); got != want {
			t.Errorf("normalizeMetricsPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMetricsCollapsesDistinctResourceIDsIntoOneSeries(t *testing.T) {
	reg := observability.NewRegistry()
	handler := Metrics(reg, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	ids := []string{
		"3fa85f64-5717-4562-b3fc-2c963f66afa6",
		"7c9e6679-7425-40de-944b-e07fc1f90ae7",
		"a1b2c3d4-e5f6-4789-a123-456789abcdef",
	}
	for _, id := range ids {
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/tickets/"+id, nil))
	}

	rec := httptest.NewRecorder()
	reg.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := rec.Body.String()

	if !bytes.Contains([]byte(body), []byte(`conclave_http_requests_total{method="GET",path="/tickets/:id",status="200"} 3`)) {
		t.Fatalf("expected the 3 distinct ticket ids to collapse into one series with count 3, got:\n%s", body)
	}
	for _, id := range ids {
		if bytes.Contains([]byte(body), []byte(id)) {
			t.Fatalf("raw ticket id %q leaked into a metric label - would grow one series per id, got:\n%s", id, body)
		}
	}
}
