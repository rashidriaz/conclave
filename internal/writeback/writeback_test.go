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

func TestJiraTargetLooksUpTransitionAndPosts(t *testing.T) {
	var gotMethods []string
	var gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethods = append(gotMethods, r.Method)
		gotAuth = r.Header.Get("Authorization")
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"transitions":[{"id":"11","name":"In Progress"},{"id":"31","name":"Done"}]}`))
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := NewClient(JiraTarget{BaseURL: server.URL, Token: "secret"})
	ctx := WithOrchestratorAuthority(context.Background())
	if err := client.WriteBack(ctx, "PROJ-1", "Done", "finished"); err != nil {
		t.Fatalf("WriteBack: %v", err)
	}
	if len(gotMethods) != 2 || gotMethods[0] != http.MethodGet || gotMethods[1] != http.MethodPost {
		t.Fatalf("request methods = %v, want [GET POST]", gotMethods)
	}
	if gotAuth != "Bearer secret" {
		t.Fatalf("auth header = %q, want Bearer secret", gotAuth)
	}
}

func TestJiraTargetErrorsWhenNoMatchingTransition(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"transitions":[{"id":"11","name":"In Progress"}]}`))
	}))
	defer server.Close()

	client := NewClient(JiraTarget{BaseURL: server.URL, Token: "secret"})
	ctx := WithOrchestratorAuthority(context.Background())
	if err := client.WriteBack(ctx, "PROJ-1", "Done", "finished"); err == nil {
		t.Fatal("expected an error when no transition matches the requested status")
	}
}

func TestAzureDevOpsTargetSendsJSONPatchContentType(t *testing.T) {
	var gotContentType, gotMethod string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		gotMethod = r.Method
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(AzureDevOpsTarget{BaseURL: server.URL, Token: "secret"})
	ctx := WithOrchestratorAuthority(context.Background())
	if err := client.WriteBack(ctx, "42", "Done", "finished"); err != nil {
		t.Fatalf("WriteBack: %v", err)
	}
	if gotMethod != http.MethodPatch {
		t.Fatalf("method = %q, want PATCH", gotMethod)
	}
	if gotContentType != "application/json-patch+json" {
		t.Fatalf("content-type = %q, want application/json-patch+json", gotContentType)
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

func TestJiraTargetEscapesTicketRefInURLPath(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"transitions":[{"id":"31","name":"Done"}]}`))
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := NewClient(JiraTarget{BaseURL: server.URL, Token: "secret"})
	ctx := WithOrchestratorAuthority(context.Background())
	if err := client.WriteBack(ctx, "PROJ/1", "Done", "finished"); err != nil {
		t.Fatalf("WriteBack: %v", err)
	}
	const want = "/rest/api/2/issue/PROJ%2F1/transitions"
	if gotPath != want {
		t.Fatalf("request path = %q, want %q (ticketRef's slash must stay inside one escaped path segment)", gotPath, want)
	}
}

func TestAzureDevOpsTargetEscapesTicketRefInURLPath(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(AzureDevOpsTarget{BaseURL: server.URL, Token: "secret"})
	ctx := WithOrchestratorAuthority(context.Background())
	if err := client.WriteBack(ctx, "team/42", "Done", "finished"); err != nil {
		t.Fatalf("WriteBack: %v", err)
	}
	const want = "/_apis/wit/workitems/team%2F42"
	if gotPath != want {
		t.Fatalf("request path = %q, want %q (ticketRef's slash must stay inside one escaped path segment)", gotPath, want)
	}
}
