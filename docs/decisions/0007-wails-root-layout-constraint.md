# 0007 — main.go and frontend/ stay at the repo root, not under cmd/

## Context

The original Phase 0 plan called for a `cmd/`, `internal/`, `frontend/`
module layout (Go convention: `cmd/<binary>/main.go`). This was attempted
during Phase 0.

## Hypothesis

If Wails v2's CLI (`wails build`/`wails dev`) locates the main Go package
independently of `wails.json`'s own directory, a `cmd/conclave/` layout
would work like any other Go `cmd/` convention.

## Decision

Tested directly: moving `main.go` and `frontend/` into `cmd/conclave/`
(with `wails.json`'s `frontend:dir` pointed at the new path) made binding
generation fail with `no Go files in <project root>` — the Wails v2 CLI
hardcodes the main package's location to the same directory as
`wails.json`, with no flag or config key to redirect it. The hypothesis
was false. `main.go` and `frontend/` moved back to the repo root;
`internal/app/` holds the bound `App` struct and startup logic, imported
by the root `main.go`, as the closest available approximation of the
`cmd/`/`internal/` split.

## Alternatives considered

- **Vendor/patch the Wails CLI** to accept a configurable main-package
  path: possible but adds a maintenance burden (tracking a forked/patched
  tool) for a layout preference, not a functional requirement.
- **Symlink `cmd/conclave/main.go` to the root**: fragile across the three
  target OSes (Windows symlinks need elevated permissions or developer
  mode) and still wouldn't satisfy `go:embed`, which cannot traverse `..`
  — `frontend/` would still need to be a literal subdirectory of wherever
  `main.go` lives.

## Consequences

- Easier: `wails build`/`wails dev` work exactly as documented, no CLI
  patching.
- Harder: the Go side doesn't get the full `cmd/`/`internal/` convention;
  `main.go` at the root is a small deviation from the originally planned
  layout, confined to the Wails-binding entrypoint itself.
- Revisit if: a future Wails version adds a configurable main-package
  path.
