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
