# 0020 — A root Makefile covering every way to run/build/test Conclave

## Context

Running, building, testing, and linting Conclave now takes several different tools (`go`, `npm`,
`wails`, `docker compose`) across several directories, with no single entry point. CV-51 asks for
one: a root `Makefile`, `help` as the default target, covering test/test-e2e/run-desktop/run-web/
run-native/docker-up/docker-down/migrate/storybook/lint/build.

## Decision

- A root `Makefile`. `make help` (default) lists every target with a one-line description, via
  an `awk` scan of `## comment` suffixes on target lines - a common Makefile convention, not a
  custom help system to maintain by hand.
- `make test`/`lint`/`build` each fan out to backend/frontend sub-targets, so either half can
  also be run alone (`test-backend`, `lint-frontend`, etc.).
- New `cmd/migrate` - a small standalone CLI (`go run ./cmd/migrate`) that loads config the same
  way `internal/app.go` does and applies migrations, without starting the full Wails app. Needed
  because `db.Migrate` previously had no caller except the desktop app's own `Startup`.
- `test-e2e`, `run-web`, and `run-native` are **stubbed with a TODO and a non-zero exit**, not
  faked into "passing." No e2e tooling exists yet, and `internal/api`'s standalone HTTP+SSE
  server (decision 0003, CV-9) isn't wired up on this branch's real ancestry (see CONTEXT.md
  "Stack ancestry"), so there is nothing for any of the three to actually run against. A silent
  no-op here would be worse than an honest failure once CI exists.
- `docker-up`/`docker-down` map to the existing `deploy/observability/docker-compose.yml`
  (Grafana + Loki + Prometheus, CV-42). **Postgres is not containerized anywhere in this repo** -
  confirmed, not just assumed: decision 0015 made it a required, externally-provisioned native
  dependency, and there is no separate test-only Postgres compose file either (`internal/db.TestPool`
  just connects to whatever `CONCLAVE_TEST_DATABASE_URL` names).
- `build` runs `wails build` alone (it generates JS bindings, builds the frontend, then compiles
  the Go binary with the embedded result, all in the right order) rather than chaining a plain
  `npm run build` before it.

## A real bug this surfaced, fixed before landing

First draft had `build: build-frontend build-backend`, with `build-frontend` running a plain
`npm run build`. Testing it on a fresh checkout failed:
`Cannot find module '../wailsjs/go/app/App'` - the frontend imports generated bindings that
don't exist until something runs Wails' own generation step; nothing had, yet. `wails build`
itself generates them internally before compiling the frontend, which is why `build-backend`
alone worked while `build-frontend` alone didn't. Fixed by having `build` call `build-backend`
only, and by adding `wails generate module` as `build-frontend`'s first step so it still works
standalone. A second bug (the `help` target's regex `[a-zA-Z_-]+` excluding digits, so
`test-e2e` silently never appeared in the listing) was caught and fixed the same way - by
actually running `make help` and reading its output, not just reading the Makefile source.

## Alternatives considered

- **A `justfile` or `task` (Taskfile) instead of `make`**: rejected - `make` is already on every
  target OS this repo cares about with zero extra install, and the target list here doesn't need
  either tool's extra features (parameterized tasks, non-POSIX shell support).
- **Silently no-op `run-web`/`run-native`/`test-e2e` instead of failing**: rejected - a target
  that looks like it ran successfully but tested or ran nothing is worse than one that visibly
  says "not built yet."

## Consequences

- Easier: one documented entry point (`make help`) instead of needing to know which tool lives
  where; `make migrate` gives operators a way to apply migrations without the desktop app.
- Harder: `run-web`/`run-native`/`test-e2e` will need real implementations once Phase 2/3 lands
  and e2e tooling is chosen - tracked here, not forgotten, since the Makefile itself documents
  what's missing every time someone runs `make help`.
- Revisit if: CI is added (test-e2e's non-zero exit should then actually gate something), or
  Phase 2/3's `internal/api` lands (run-web/run-native get real implementations).
