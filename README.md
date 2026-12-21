# Conclave

A local, single-user control plane that centralizes a ticket's requirements, decisions, tests,
tasks and agent runs in one database — so Claude Code and Codex CLI agents work from shared
context instead of re-derived prose, repetitive mechanical work runs as deterministic scripts
instead of model calls, and a cross-agent review council gates every merge.

Architecture plan and dashboard design exports are reference material at `D:\conclave`
(architecture-plan/, design/, codex-outputs/), not part of this repo.

## Building and running

Requires Go 1.26+, Node 20+, and the [Wails v2 CLI](https://wails.io) (`go install
github.com/wailsapp/wails/v2/cmd/wails@latest`).

```powershell
wails dev    # live-reload dev window
wails build  # production binary -> build/bin/conclave.exe
.\scripts\check.ps1   # go vet + go build
```

`main.go` and `frontend/` must stay at the repository root — Wails v2's binding generator
(`wails build`/`wails dev`) hardcodes the main package's location to the same directory as
`wails.json` and has no flag to point it elsewhere (confirmed by trying a `cmd/conclave/`
layout during Phase 0: binding generation fails with "no Go files in <root>"). App logic lives
in `internal/`, imported by the root `main.go`.

## Status

Phase 0 (repo & tooling bootstrap) is done: Go module + Wails v2 scaffold at the repo root,
`internal/app` for app logic, `frontend/` is the React+Vite+TS template (not yet rebuilt to
match the design canvas — that's a later phase), `scripts/check.ps1` for go vet/build. The
window builds and opens on Windows.
