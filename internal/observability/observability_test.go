package observability

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlerReportsProcessGauges(t *testing.T) {
	reg := NewRegistry()
	rec := httptest.NewRecorder()
	reg.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))

	body := rec.Body.String()
	if !strings.Contains(body, "conclave_goroutines ") {
		t.Fatalf("expected a conclave_goroutines line, got:\n%s", body)
	}
	if !strings.Contains(body, "conclave_heap_alloc_bytes ") {
		t.Fatalf("expected a conclave_heap_alloc_bytes line, got:\n%s", body)
	}
}

func TestHandlerReportsRecordedRequests(t *testing.T) {
	reg := NewRegistry()
	reg.RecordRequest("GET", "/tickets", "200", 0.05)
	reg.RecordRequest("GET", "/tickets", "200", 0.03)
	reg.RecordRequest("POST", "/tickets", "500", 0.10)

	rec := httptest.NewRecorder()
	reg.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	body := rec.Body.String()

	if !strings.Contains(body, `conclave_http_requests_total{method="GET",path="/tickets",status="200"} 2`) {
		t.Fatalf("expected GET /tickets count of 2, got:\n%s", body)
	}
	if !strings.Contains(body, `conclave_http_requests_total{method="POST",path="/tickets",status="500"} 1`) {
		t.Fatalf("expected POST /tickets count of 1, got:\n%s", body)
	}
	if !strings.Contains(body, `conclave_http_request_duration_seconds_sum{method="GET",path="/tickets",status="200"} 0.08`) {
		t.Fatalf("expected GET /tickets duration sum of 0.08, got:\n%s", body)
	}
}
