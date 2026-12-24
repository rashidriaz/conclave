// Package writeback is the only code path allowed to write ticket
// status back to Jira or Azure DevOps. Issue #8 requires this be a hard
// structural rule, not a role-permission check a sub-agent could ever
// be granted: WriteBack refuses to run unless its context carries the
// orchestrator-authority marker WithOrchestratorAuthority sets.
//
// ponytail/honesty note: Go has no caller-identity enforcement, so this
// is not unforgeable - anything that imports this package can call
// WithOrchestratorAuthority. The real backstop is architectural, not
// cryptographic: a sub-agent's dispatch code is never handed a
// *writeback.Client* reference at all, so the only way it could reach
// WriteBack is by deliberately importing this package itself, which is
// an auditable, single-choke-point thing to grep for in review. The
// marker exists to catch an accidental call (e.g. orchestrator code
// threading its already-authorized ctx somewhere it shouldn't), not a
// malicious one. Because context.Context values propagate downward
// through every call a context is passed into, WithOrchestratorAuthority
// must be called on a context derived fresh from context.Background()
// immediately before the WriteBack call - never on (or propagated from)
// the ambient ctx that also flows into sub-agent dispatch, or every
// downstream call would inherit the authority too.
package writeback

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type authorityKey struct{}

// WithOrchestratorAuthority returns a context carrying the
// orchestrator-authority marker. Call it only on a context derived fresh
// from context.Background(), immediately before the WriteBack call it
// authorizes - see the package doc for why.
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

// JiraTarget writes back via Jira's REST API. Jira models a status
// change as a workflow transition, not a direct field edit - the
// "status" field itself is normally read-only - so this looks up the
// transition whose name matches status (case-insensitively) and applies
// that, carrying note as the transition's comment.
type JiraTarget struct {
	BaseURL string
	Token   string
}

type jiraTransition struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (j JiraTarget) WriteStatus(ctx context.Context, httpClient *http.Client, ticketRef, status, note string) error {
	transitionsURL := j.BaseURL + "/rest/api/2/issue/" + url.PathEscape(ticketRef) + "/transitions"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, transitionsURL, nil)
	if err != nil {
		return fmt.Errorf("build jira list-transitions request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+j.Token)
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("list jira transitions: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("list jira transitions for %s failed: %s", ticketRef, resp.Status)
	}
	var listed struct {
		Transitions []jiraTransition `json:"transitions"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&listed); err != nil {
		return fmt.Errorf("decode jira transitions: %w", err)
	}

	var transitionID string
	for _, t := range listed.Transitions {
		if strings.EqualFold(t.Name, status) {
			transitionID = t.ID
			break
		}
	}
	if transitionID == "" {
		return fmt.Errorf("jira issue %s has no transition named %q", ticketRef, status)
	}

	body, err := json.Marshal(map[string]any{
		"transition": map[string]string{"id": transitionID},
		"update":     map[string]any{"comment": []map[string]any{{"add": map[string]string{"body": note}}}},
	})
	if err != nil {
		return fmt.Errorf("marshal jira write-back body: %w", err)
	}
	return doPost(ctx, httpClient, http.MethodPost, transitionsURL, "application/json", j.Token, body)
}

// AzureDevOpsTarget writes back via Azure DevOps's work item update API.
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
	// Azure DevOps's work item update API requires the JSON Patch media
	// type specifically - a plain application/json PATCH is rejected.
	return doPost(ctx, httpClient, http.MethodPatch, a.BaseURL+"/_apis/wit/workitems/"+url.PathEscape(ticketRef)+"?api-version=7.1", "application/json-patch+json", a.Token, body)
}

func doPost(ctx context.Context, httpClient *http.Client, method, url, contentType, token string, body []byte) error {
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build write-back request: %w", err)
	}
	req.Header.Set("Content-Type", contentType)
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
