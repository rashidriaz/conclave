# Conclave — whole-system architecture

This document is written for an agent with zero prior context. Per-app detail
lives one level down: [`docs/backend/`](backend/README.md) for the Go side,
[`frontend/docs/`](../frontend/docs/README.md) for the React/Wails side.
Cross-cutting decisions are recorded individually in
[`docs/decisions/`](decisions/).

## What Conclave is

A local, single-user control plane that centralizes a ticket's requirements,
decisions, tests, tasks and agent runs in one database, so Claude Code and
Codex CLI agents work from shared context instead of re-derived prose,
mechanical work runs as deterministic scripts instead of model calls, and a
cross-agent review council gates every merge.

## How the pieces fit together

```
┌─────────────────────────────┐     loopback HTTP+SSE     ┌──────────────────────┐
│  Wails native window         │ ─────────────────────────▶│  Go backend process   │
│  (webview, points at the     │◀───────────────────────── │  (this binary)        │
│  local HTTP URL)             │                            │                      │
└─────────────────────────────┘                            │  - HTTP+SSE API      │
          ▲                                                  │  - CLI subprocess    │
          │ embeds + serves                                  │    supervisor       │
┌─────────────────────────────┐                             │  - embedded Postgres │
│  frontend/ (React + Vite,    │                             │    + pgvector        │
│  built to frontend/dist,     │                             └──────────────────────┘
│  go:embed'd into the binary) │
└─────────────────────────────┘
```

- **Go backend** owns everything: the HTTP+SSE API, the `claude`/`codex exec`
  subprocess supervisor, and the embedded Postgres instance it manages as a
  child process. See [0001](decisions/0001-go-backend.md) and
  [0004](decisions/0004-embedded-postgres.md).
- **Internal API** is a real HTTP+SSE server on loopback, not routed through
  Wails' own asset handler (which buffers and can't do live SSE on Windows).
  The Wails webview just points at `http://127.0.0.1:<port>`. The same binary
  becomes the server-hosted version later by binding `0.0.0.0` instead of
  `localhost` and skipping the window launch. See
  [0003](decisions/0003-internal-http-sse-api.md).
- **Packaging** is Wails (Go backend + native OS webview), not Electron — see
  [0002](decisions/0002-wails-packaging.md). The `.dc.html` mockup this UI is
  rebuilt from is Artifacts-only tooling and never ships.
- **Document relationships** ("the graph need") are plain relational tables +
  foreign keys + recursive CTEs, not a graph database — see
  [0006](decisions/0006-relational-graph-no-graphdb.md).
- **Vector search** is `pgvector`, native similarity search — see
  [0005](decisions/0005-pgvector-vector-search.md).

## Phase plan

| # | Phase | Status |
|---|---|---|
| 0 | Repo & tooling bootstrap | Done |
| 1 | Embedded Postgres + schema foundation | Not started |
| 2 | CLI subprocess orchestration core | Not started |
| 3 | Internal HTTP+SSE API | Not started |
| 4 | Frontend rebuild (pixel-for-pixel from the design canvas) | Not started |
| 5 | Worktree + Git integration | Not started |
| 6 | Context assembly + RAG | Not started |
| 7 | HITL, decision log, cross-agent review council | Not started |
| 8 | Installer & CLI provisioning | Not started |
| 9 | Project/ticket lifecycle & archiving | Not started |
| 10 | Observability dashboard | Not started |

Full phase detail (what each phase actually builds) is in the architecture
plan artifact referenced from `D:\conclave\README.md` — that folder holds the
original planning docs and design exports as reference material; it is not
part of this repository.

## Project layout

```
main.go              - Wails entrypoint (must stay at repo root, see 0007)
internal/app/        - thin Wails-binding root; feature packages land under
                        internal/ as Phase 2+ adds real backend behavior
                        (internal/orchestration/, internal/tickets/, ...)
frontend/             - React + Vite + TS webview app (must stay at repo
                        root alongside main.go, see 0007); still the default
                        Wails template as of Phase 0, rebuilt in Phase 4
docs/                 - this file and docs/decisions/
docs/backend/         - Go backend's own detailed design
frontend/docs/        - frontend's own detailed design
```
