package clog

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func decodeLine(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()
	var rec map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &rec); err != nil {
		t.Fatalf("decode JSON log line %q: %v", buf.String(), err)
	}
	return rec
}

func TestInfoWritesJSONWithServiceField(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, "orchestrator")

	l.Info("run started", "run_id", "abc123")

	rec := decodeLine(t, &buf)
	if rec["service"] != "orchestrator" {
		t.Fatalf("service = %v, want orchestrator", rec["service"])
	}
	if rec["msg"] != "run started" {
		t.Fatalf("msg = %v, want \"run started\"", rec["msg"])
	}
	if rec["run_id"] != "abc123" {
		t.Fatalf("run_id = %v, want abc123", rec["run_id"])
	}
}

func TestWithCorrelationIDAttachesToEveryRecord(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, "api").WithCorrelationID("req-42")

	l.Warn("retrying after transient failure")

	rec := decodeLine(t, &buf)
	if rec["correlation_id"] != "req-42" {
		t.Fatalf("correlation_id = %v, want req-42", rec["correlation_id"])
	}
	if rec["level"] != "WARN" {
		t.Fatalf("level = %v, want WARN", rec["level"])
	}
}

func TestErrorCarriesStructuredErrorAndStack(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, "db")

	l.Error("migration failed", errors.New("boom"), "migration", "0007")

	rec := decodeLine(t, &buf)
	if rec["error"] != "boom" {
		t.Fatalf("error = %v, want boom", rec["error"])
	}
	stack, ok := rec["stack"].(string)
	if !ok || !strings.Contains(stack, "goroutine") {
		t.Fatalf("stack = %v, want a captured goroutine stack trace", rec["stack"])
	}
	if rec["migration"] != "0007" {
		t.Fatalf("migration = %v, want 0007", rec["migration"])
	}
}
