// Package writeback is the only code path allowed to write ticket
// status back to Jira or Azure DevOps. Issue #8 requires this be a hard
// structural rule, not a role-permission check a sub-agent could ever
// be granted: WriteBack refuses to run unless its context carries the
// orchestrator-authority marker only WithOrchestratorAuthority sets, and
// that function must only ever be called from the orchestrator's own
// top-level run loop - never from inside a sub-agent's dispatch path.
package writeback

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type authorityKey struct{}

// WithOrchestratorAuthority marks ctx as coming from the orchestrator's
// top-level run loop. Call this exactly once, at the one place in the
// codebase that constructs a run's top-level context - never inside
// code that dispatches a sub-agent's tool calls, or every sub-agent
// inherits the authority to write back too.
func WithOrchestratorAuthority(ctx context.Context) context.Context {
	return context.WithValue(ctx, authorityKey{}, true)
}

func hasOrchestratorAuthority(ctx context.Context) bool {
	v, _ := ctx.Value(authorityKey{}).(bool)
	return v
}

// ErrNotOrchestrator is returned when WriteBack is called without
// orchestrator authority on the context.
var ErrNotOrchestrator = fmt.Errorf("writeback: ctx lacks orchestrator authority - WriteBack may only be called from the orchestrator's top-level run loop")

// Target is one external tracker Conclave can write ticket status back
// to.
type Target interface {
	WriteStatus(ctx context.Context, httpClient *http.Client, ticketRef, status, note string) error
}

// Client is the single entry point for writing ticket status back to an
// external tracker.
type Client struct {
	target Target
	http   *http.Client
}

// NewClient returns a Client for the given Target.
func NewClient(target Target) *Client {
	return &Client{target: target, http: &http.Client{}}
}

// WriteBack writes ticketRef's status back to the configured Target. It
// is the only function in this package (or anywhere else in the
// codebase) that performs this write, and it refuses unless ctx carries
// orchestrator authority (see WithOrchestratorAuthority).
func (c *Client) WriteBack(ctx context.Context, ticketRef, status, note string) error {
	if !hasOrchestratorAuthority(ctx) {
		return ErrNotOrchestrator
	}
	return c.target.WriteStatus(ctx, c.http, ticketRef, status, note)
}

// JiraTarget writes back via Jira's REST API.
type JiraTarget struct {
	BaseURL string
	Token   string
}

func (j JiraTarget) WriteStatus(ctx context.Context, httpClient *http.Client, ticketRef, status, note string) error {
	body, err := json.Marshal(map[string]any{
		"fields": map[string]any{"status": status},
		"update": map[string]any{"comment": []map[string]any{{"add": map[string]string{"body": note}}}},
	})
	if err != nil {
		return fmt.Errorf("marshal jira write-back body: %w", err)
	}
	return doPost(ctx, httpClient, j.BaseURL+"/rest/api/2/issue/"+ticketRef, j.Token, body)
}

// AzureDevOpsTarget writes back via Azure DevOps's REST API.
type AzureDevOpsTarget struct {
	BaseURL string
	Token   string
}

func (a AzureDevOpsTarget) WriteStatus(ctx context.Context, httpClient *http.Client, ticketRef, status, note string) error {
	body, err := json.Marshal([]map[string]any{
		{"op": "add", "path": "/fields/System.State", "value": status},
		{"op": "add", "path": "/fields/System.History", "value": note},
	})
	if err != nil {
		return fmt.Errorf("marshal azure devops write-back body: %w", err)
	}
	return doPost(ctx, httpClient, a.BaseURL+"/_apis/wit/workitems/"+ticketRef+"?api-version=7.1", a.Token, body)
}

func doPost(ctx context.Context, httpClient *http.Client, url, token string, body []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build write-back request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send write-back request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("write-back request to %s failed: %s", url, resp.Status)
	}
	return nil
}
