# 0009 — `docs/frontend/` documentation bundle

**Status: proposed — pending user approval.** Made overnight under an
explicit directive to not block on user confirmation; logged here for
review.

## Context

As part of the same overnight process overhaul as decision 0008, frontend
conventions existed only implicitly (in CONTEXT.md's running log and in
the code itself), with no single reference a new contributor or session
could read. The backend side already has `docs/backend/README.md`; the
frontend side had nothing equivalent.

## Decision

Added `docs/frontend/`, one file per topic, mirroring the request:
`theme.md`, `components.md`, `layout.md`, `hooks-and-state.md`,
`folder-structure.md`, `pages.md`, `wails-integration.md`, plus a
`README.md` index. Each file documents conventions already followed by
the existing code (components.md, theme.md, folder-structure.md,
pages.md, wails-integration.md) or sets a convention for code not yet
written (hooks-and-state.md — no hook exists yet; layout.md's
no-router-yet stance).

## Alternatives considered

- **One combined `docs/frontend/README.md`** (matching the backend's
  single-file approach). Rejected because the instruction explicitly
  asked for one file per topic, and the frontend has enough distinct
  topics (7) that a single file would be long enough to make any one
  topic hard to find.

## Consequences

- Easier: a new session can read one short file instead of
  reverse-engineering a convention from existing code or digging through
  CONTEXT.md's chronological log.
- The hooks-and-state.md and layout.md "no router yet" stances are
  forward-looking conventions, not yet exercised by real code — flagged
  as such in each file so a future session doesn't mistake them for
  already-battle-tested patterns.
- Revisit if: the user wants frontend docs organized differently (e.g.
  matching backend's single-file shape after all), once they review this.
