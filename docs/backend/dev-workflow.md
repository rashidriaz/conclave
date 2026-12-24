# Dev workflow (`make`)

A root `Makefile` wraps every way to run, build, test, and lint Conclave today. `make help`
(the default target) lists all of them with a one-line description. This file is the longer
writeup of what each does, and what it doesn't cover yet.

## Test

- `make test` - backend Go tests + frontend Vitest, one command for both.
- `make test-backend` - `go test ./internal/...`.
- `make test-frontend` - `cd frontend && npm test` (`vitest run`).
- `make test-e2e` - **stubbed with a TODO.** No e2e tooling exists yet, and there's nothing for
  one to exercise: Phase 2/3's `internal/orchestrator`/`internal/api` aren't wired up on this
  branch (see CONTEXT.md "Stack ancestry"), so there's no real request/response flow to drive
  end-to-end. Running it exits non-zero on purpose, so CI (once it exists) fails loudly instead
  of silently skipping a check nobody wrote yet.

## Run

- `make run-desktop` - builds (`wails build`) and launches the Wails desktop binary. This is the
  only run target that fully works today.
- `make run-web` - **stubbed with a TODO.** The intent (decision 0003) is the same server
  binary bound to `0.0.0.0` instead of `localhost`, skipping the window - but `internal/api`'s
  standalone HTTP+SSE server (CV-9) isn't on this branch's real ancestry yet, so there's nothing
  to bind. Once it lands, this target should run that server plus `cd frontend && npm run dev`
  for the Vite dev server pointed at it.
- `make run-native` - **stubbed with a TODO**, for the same reason as `run-web`: it's `run-web`
  assuming every dependency (Postgres included) is natively installed with no Docker at all -
  but it depends on `run-web`'s backend server existing first.

## Docker

- `make docker-up` / `make docker-down` - the dockerized dev stack, `deploy/observability/docker-compose.yml`
  (Grafana + Loki + Prometheus; see [docs/observability/](../observability/README.md)).
  **Postgres is not in this compose file and is not containerized anywhere in this repo** -
  decision 0015 made native Postgres a required, externally-provisioned dependency. There's no
  docker-compose Postgres for tests either; `internal/db.TestPool` connects to whatever native
  Postgres `CONCLAVE_TEST_DATABASE_URL` names, container or not, at the developer's choice.

## DB

- `make migrate` - runs `cmd/migrate`, a small standalone CLI that loads config the same way
  the desktop app does (`internal/config.Load`, defaulting to the OS user config dir's
  `conclave/config.yaml`), connects, ensures the `vector` extension, and applies migrations -
  without starting the full Wails app. Useful ahead of a server-mode deployment once one exists.

## Storybook

- `make storybook` - `cd frontend && npm run storybook`.

## Lint

- `make lint` - both of the below.
- `make lint-backend` - `go vet ./internal/...`.
- `make lint-frontend` - `cd frontend && npm run lint` (eslint).

## Build

- `make build` - everything, via `wails build` alone: it generates the JS bindings
  (`wails generate module`), installs and builds the frontend, then compiles the Go binary with
  the built `frontend/dist` embedded - all in the right order.
- `make build-frontend` - the frontend bundle on its own. Runs `wails generate module` first,
  since the frontend imports generated bindings from `frontend/wailsjs/` that don't exist until
  something runs Wails' own generation step - a plain `npm run build` fails on a fresh checkout
  without it. (Caught this exact ordering bug while first testing this Makefile: `build-frontend`
  run before any `wails` command had ever generated bindings failed with
  `Cannot find module '../wailsjs/go/app/App'`.)
- `make build-backend` - `wails build` by itself; listed separately for symmetry with
  `build-frontend`, though it already does everything `build` does.

## Caveat: this Makefile assumes a POSIX-ish shell

Written and tested in Git Bash on Windows. `run-desktop`'s binary-launch line tries the
Unix-style path first, falling back to the `.exe` suffix - a rough edge, not a cross-platform
guarantee. Revisit if this needs to run unmodified from `cmd.exe`/PowerShell directly.
