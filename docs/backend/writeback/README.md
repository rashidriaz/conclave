# writeback

The one code path allowed to write ticket status to an external tracker (Jira/Azure DevOps) -
gated structurally, not by a role-permission check (Issue #8: "hard-coded structurally").

## What it does

- `WithOrchestratorAuthority(ctx)` marks a context as carrying write-back authority. **Not**
  cryptographically unforgeable (Go has no caller-identity enforcement) - real enforcement is
  architectural: the sub-agent dispatch path is never handed a `*writeback.Client` reference.
  The marker must be derived fresh from `context.Background()` immediately before each
  `WriteBack` call, never propagated from an ambient context that also flows into sub-agent
  dispatch.
- `Client.WriteBack` refuses without that marker (`ErrNotOrchestrator`).
- `JiraTarget`: looks up the issue's available transitions, matches by name, then posts the
  transition - not a direct field PATCH (real Jira's `status` field is read-only).
- `AzureDevOpsTarget`: sends `application/json-patch+json`, which Azure DevOps actually requires.

## API

- `WithOrchestratorAuthority(ctx) context.Context`
- `NewClient(target Target) *Client`
- `(*Client).WriteBack(ctx, ticketRef, status, note string) error`

## Usage

Not yet wired into a running orchestrator (same Phase 2/3 gap noted across these modules - see
CONTEXT.md "Stack ancestry").
