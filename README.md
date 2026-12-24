# Conclave

A local, single-user control plane that centralizes a ticket's requirements, decisions, tests,
tasks and agent runs in one database — so Claude Code and Codex CLI agents work from shared
context instead of re-derived prose, repetitive mechanical work runs as deterministic scripts
instead of model calls, and a cross-agent review council gates every merge.

Architecture plan and dashboard design exports are reference material at `D:\conclave`
(architecture-plan/, design/, codex-outputs/), not part of this repo.

## Architecture

A Go + [Wails v2](https://wails.io) desktop app. Every subsystem below is a plain Go package
under `internal/`, talking to one embedded Postgres instance — no external services to run or
configure for the baseline experience.

- **Embedded Postgres + pgvector** (`internal/db`) — a self-contained Postgres instance per
  install (no system Postgres, no shared state between installs), with pgvector built in CI
  per-OS and installed into the instance's own extension directory (decisions 0004-0011).
  Schema migrations are plain `.sql` files applied in order, tracked in a `schema_migrations`
  table.
- **CLI subprocess orchestration** (Phase 2/3, not yet on this branch — see "Current status")
  — drives the `claude` and `codex` CLIs as subprocesses, one config dir per account for
  isolation, streaming their output rather than shelling out and waiting.
- **Internal HTTP+SSE API** (Phase 3, not yet on this branch) — CRUD for tickets/sub-tasks/runs
  plus a server-sent-events stream for live run output, serving the Wails frontend.
- **Context assembly + RAG** (`internal/retrieval`) — a bounded-hop recursive-CTE traversal over
  a relational document graph (decision 0006: no graph database), pgvector similarity ranking
  scoped per project, a local CPU-only feature-hashing embedder (decision 0013 — no ONNX
  runtime/model-weight bundling yet), and a greedy token-budget fill that puts project playbooks
  first in full.
- **Worktree-per-task + base-branch sync** (`internal/git`) — an isolated git worktree per
  ticket (decision 0012: via the `git`/`gh` CLIs, not `go-git`), periodic fetch+ff-only sync from
  `origin` (and `upstream` if configured), and a concurrency-warning primitive for a shared
  (non-isolated) worktree.
- **HITL + cross-agent review council** (`internal/hitl`, `internal/review`) — an
  orchestrator-level approval gate between agent turns, on by default (judgment-level decisions
  still get logged when it's off); every run's reviewer is always the opposite CLI provider from
  its author, a structural pairing rule rather than a configurable policy.
- **Orchestrator-only Jira/Azure DevOps write-back** (`internal/writeback`) — the one code path
  allowed to write ticket status to an external tracker, gated by a context-capability marker a
  sub-agent dispatch path is never handed, not a role-permission check (Issue #8: "hard-coded
  structurally").
- **Installer & CLI provisioning** (`internal/provision`) — detects and installs the
  `claude`/`codex` CLIs via npm, and checks (never installs) a pinned WSL distro when Codex is
  selected on Windows.
- **Project/ticket lifecycle & archiving** (`internal/lifecycle`) — a per-project TTL that starts
  at a run's terminal state, tar/gzip archiving of bulky file artifacts past that TTL, lazy
  decompress-on-reopen, and a crash-recovery sweep for an archive/restore that didn't finish.
- **Observability** (`internal/metrics`) — token/cost recording per run and provider, with
  spike/peak-off-peak/downtime/resource-use aggregation entirely in Postgres + Go
  (VictoriaMetrics/Grafana stays optional/additive, not a day-one dependency, per Issue #11).

Full rationale for each architectural choice lives in `docs/decisions/` (one numbered ADR per
decision); current build status and the active PR stack live in [PROGRESS.md](PROGRESS.md), with
[CONTEXT.md](CONTEXT.md) holding the "why" and every standing convention this repo follows.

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

## Current status

Open PRs are stacked, not merged, as of this writing — see [PROGRESS.md](PROGRESS.md) for the
live table and [CONTEXT.md](CONTEXT.md) for the "why" behind every entry below; this section is
a snapshot, not the source of truth.

- **Backend, Phases 0-1 and 5-10** (db foundation, git worktrees, context/RAG, HITL + review
  council + write-back, installer, lifecycle/archiving, observability) are implemented and open
  as stacked PRs off `feat/6-git-worktree`'s tip.
- **Backend, Phases 2-3** (subprocess orchestration core, HTTP+SSE API) exist on separate
  branches (`feat/3-subprocess-core`, `feat/4-http-sse-api`) that are **not** ancestors of the
  Phase 5-10 branches above, despite the PR stack's display order implying otherwise — see
  CONTEXT.md's "Stack ancestry does not match PR base chain" entry before assuming
  `internal/orchestrator`/`internal/api` exists on a given branch.
- **Frontend** is being rebuilt component-library-first (Storybook, centralized theme tokens,
  then layouts, then pages) — see PROGRESS.md's "Frontend" table for the current component.
- **Branch protection** (server-side rulesets for `main`/`develop`) is defined but not applied —
  blocked on a GitHub plan/visibility choice the user hasn't made yet (Issue #1). Not decided
  here; don't assume it either way.
- Nothing above is merged to `develop` yet. `wails dev`/`wails build` work against Phase 0's
  scaffold; the window builds and opens on Windows.
