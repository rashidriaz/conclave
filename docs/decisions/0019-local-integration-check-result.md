# 0019 — Local integration check: backend + frontend stacks merge, build, and boot cleanly

## Context

Nothing from either session had landed on `develop` yet, so the backend (native Postgres,
config, logging, cerrors, middleware, observability, Phases 6-10) and frontend (full component
library + all 9 screens) had never actually run together. Per the user's instruction, this
session merged both stacks' current tips into a scratch worktree (`chore/CV-47-local-integration-check`,
never pushed) to verify the app builds and boots end-to-end before reporting anything wrong.

Merged: `origin/feat/35-pr-reviews-screens` (frontend tip, PR #100) and
`origin/docs/CV-46-repo-review-rag-plan` (backend tip, PR #96), off `develop`.

## Result: no real integration bugs

- Merge itself: clean, no conflicts.
- `go build ./internal/...`, `go vet ./internal/...`: clean.
- `go test ./internal/...`: all 14 packages pass.
- `npm run build` (`tsc && vite build`): clean, no missing-module errors.
- `npx vitest run`: all 239 frontend tests pass.
- `go build -o ... .` (the real Wails root package, embedding the just-built `frontend/dist`):
  succeeds.
- Running the built binary: boots without a panic or crash. With `CONCLAVE_DATABASE_URL` unset,
  `App.Startup` logs via `clog` and returns early, exactly as CV-37/CV-38/CV-39's error handling
  was designed to - it doesn't crash the process for a missing config.
- No frontend code calls any backend API path yet (`grep` for `fetch(`/`axios`/`EventSource`/
  `/api/` across `frontend/src` found nothing) - there is no live data-flow integration surface
  to test yet, consistent with the already-documented Phase 2/3 (`internal/orchestrator`/
  `internal/api`) wiring gap. This isn't a new finding; it's the expected state.

## One real finding: a decision-number collision, not a code bug

Backend's `docs/decisions/0008-pgvector-gate-blocker.md` and
`0009-pgvector-bundle-verification.md` (superseded by [0015](0015-native-postgres-required-dependency.md)
but still on record) share their numbers with frontend's new
`0008-frontend-pr-ticket-consolidation.md` and `0009-frontend-docs-bundle.md` (CV-43, PR #81).
Different filenames, so `git merge` applies both with no conflict - but once both land on
`develop`, two unrelated topics occupy decision numbers 0008 and 0009. Tracked as its own ticket
(CV-49); not fixed here, since it's the frontend session's own file to renumber, not this
session's to edit.

## Consequences

- Confidence that landing both stacks on `develop` won't break the build or crash the app on
  first boot.
- The decision-number collision (CV-49) should be resolved (frontend renumbers 0008/0009 to the
  next free number) before either stack's docs/decisions PRs merge to `develop`.
- Revisit integration testing once Phase 2/3 wiring exists and the frontend starts calling real
  API endpoints - this check only validated that the two stacks coexist, not that data flows
  between them, since nothing wires them together yet.
