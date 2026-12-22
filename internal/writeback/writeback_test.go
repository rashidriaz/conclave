package writeback

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

type recordingTarget struct {
	called bool
	status string
	note   string
}

func (r *recordingTarget) WriteStatus(ctx context.Context, httpClient *http.Client, ticketRef, status, note string) error {
	r.called = true
	r.status = status
	r.note = note
	return nil
}

func TestWriteBackRefusesWithoutOrchestratorAuthority(t *testing.T) {
	target := &recordingTarget{}
	client := NewClient(target)

	err := client.WriteBack(context.Background(), "PROJ-1", "Done", "finished")
	if err != ErrNotOrchestrator {
		t.Fatalf("got err %v, want ErrNotOrchestrator", err)
	}
	if target.called {
		t.Fatal("target was called despite missing orchestrator authority")
	}
}

func TestWriteBackSucceedsWithOrchestratorAuthority(t *testing.T) {
	target := &recordingTarget{}
	client := NewClient(target)

	ctx := WithOrchestratorAuthority(context.Background())
	if err := client.WriteBack(ctx, "PROJ-1", "Done", "finished"); err != nil {
		t.Fatalf("WriteBack with authority: %v", err)
	}
	if !target.called || target.status != "Done" || target.note != "finished" {
		t.Fatalf("target state = %+v, want called with status=Done note=finished", target)
	}
}

func TestJiraTargetSendsPatchRequest(t *testing.T) {
	var gotMethod, gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := NewClient(JiraTarget{BaseURL: server.URL, Token: "secret"})
	ctx := WithOrchestratorAuthority(context.Background())
	if err := client.WriteBack(ctx, "PROJ-1", "Done", "finished"); err != nil {
		t.Fatalf("WriteBack: %v", err)
	}
	if gotMethod != http.MethodPatch {
		t.Fatalf("method = %q, want PATCH", gotMethod)
	}
	if gotAuth != "Bearer secret" {
		t.Fatalf("auth header = %q, want Bearer secret", gotAuth)
	}
}

func TestAzureDevOpsTargetSendsPatchRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(AzureDevOpsTarget{BaseURL: server.URL, Token: "secret"})
	ctx := WithOrchestratorAuthority(context.Background())
	if err := client.WriteBack(ctx, "42", "Done", "finished"); err != nil {
		t.Fatalf("WriteBack: %v", err)
	}
}

func TestWriteBackPropagatesTargetHTTPFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient(JiraTarget{BaseURL: server.URL, Token: "secret"})
	ctx := WithOrchestratorAuthority(context.Background())
	if err := client.WriteBack(ctx, "PROJ-1", "Done", "finished"); err == nil {
		t.Fatal("expected an error for a 500 response, got nil")
	}
}
