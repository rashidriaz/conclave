# Backend design (Go)

Whole-system context is in [`docs/architecture.md`](../architecture.md). This file is the Go
backend's own detail: internal structure, feature boundaries, and conventions beyond the shared
[`CLAUDE.local.md`](../../CLAUDE.local.md) rulebook.

## Module docs

One subfolder per module, mirroring `internal/`. Each describes what the module does, its public
API, and how to use it - the Go package doc comment is the source of truth; these files are a
faster-to-skim index onto it. `pkg/` covers shared packages every module can use.

- [db](db/README.md) - native Postgres connection, migrations, pgvector
- [retrieval](retrieval/README.md) - context assembly + RAG
- [git](git/README.md) - worktree-per-task + base-branch sync
- [hitl](hitl/README.md) - human-in-the-loop approval gate
- [review](review/README.md) - cross-agent review council pairing
- [writeback](writeback/README.md) - orchestrator-only Jira/Azure DevOps write-back
- [provision](provision/README.md) - CLI + native Postgres installer checks
- [lifecycle](lifecycle/README.md) - project/ticket TTL + archiving
- [reporeview](reporeview/README.md) - pre-commit decision-contradiction check
- [metrics](metrics/README.md) - token/cost + usage aggregation

Shared packages (`pkg/`):

- [config](pkg/config.md)
- [logger (clog)](pkg/logger.md)
- [cerrors](pkg/cerrors.md)
- [middleware](pkg/middleware.md)

Observability infra (Grafana/Loki/Prometheus) has its own bundle: [docs/observability/](../observability/README.md).

[dev-workflow.md](dev-workflow.md) covers the root `Makefile` - every way to run, build, test,
and lint Conclave today, and what it doesn't cover yet.

Frontend's doc bundle is `docs/frontend/` - maintained by the frontend session.

## Feature boundaries

Each landed feature is its own `internal/<feature>/` package (e.g. `internal/retrieval/`,
`internal/lifecycle/`), owning its own handler/service/repository layers for that feature. A
feature is reached by other code only through its exported package API - never by reaching into
another feature's unexported internals. `internal/app` composes these feature packages together
for Wails binding; it does not contain feature logic itself. (This carries forward Phase 0's
original rule, now that real feature packages actually exist.)

## Conventions beyond the shared rulebook

- Doc comments on every exported `func`/`type`, in the standard Go form
  (`// Name does X.`) — this is also what `CLAUDE.local.md`'s "no inline
  comments, only doc comments" rule means in Go terms.
- Go's own exhaustiveness tooling (`go vet`'s switch-exhaustiveness
  analysis, or an explicit `default: panic("unhandled case: %v")`) stands
  in for the rulebook's TS-specific `Record<EnumType, T>` exhaustiveness
  rule (rule 17 in Part A / rule 18 in Part B).
- `interface{}`/`any` is reserved for genuine untyped boundaries (a
  `recover()` value, an unvalidated third-party JSON payload) — the same
  test the rulebook applies to TS's `unknown`: narrowed before use, never
  left as a dodge.
