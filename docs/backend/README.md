# Backend design (Go)

Whole-system context is in [`docs/architecture.md`](../architecture.md).
This file is the Go backend's own detail: internal structure, feature
boundaries, and conventions beyond the shared
[`CLAUDE.local.md`](../../CLAUDE.local.md) rulebook.

## Current structure (Phase 0)

```
main.go              - Wails entrypoint. Must stay at the repo root
                        alongside frontend/ — see decision 0007. Does
                        nothing but wire app.New() into wails.Run().
internal/app/        - The struct Wails binds to the frontend (App) and
                        its Startup hook. No business logic belongs here —
                        it is purely the Wails-binding root.
```

No real feature package exists yet. `internal/app.Greet` is the
Wails-template demo method, not real backend behavior.

## Feature boundaries (from Phase 2 onward)

As orchestration, ticket, and archive behavior land, each becomes its own
`internal/<feature>/` package (e.g. `internal/orchestration/`,
`internal/tickets/`, `internal/archive/`), each owning its own
handler/service/repository layers for that feature. A feature is reached
by other code only through its exported package API — never by reaching
into another feature's unexported internals. `internal/app` composes
these feature packages together for Wails binding; it does not contain
feature logic itself.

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
