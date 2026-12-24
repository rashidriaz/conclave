# 0015 — Native Postgres, a required dependency (supersedes 0004, 0008-0011)

## Context

Decision [0004](0004-embedded-postgres.md) chose an embedded-Postgres Go
library so Conclave could self-provision its own Postgres with no manual
setup. Decisions [0008](0008-pgvector-gate-blocker.md)-[0011](0011-pgvector-ci-build-bundled-extension.md)
record the saga that followed: the embedded-Postgres distribution had no
server-side `pgvector` story, so Conclave ended up building `pgvector` from
source in CI for three OSes and shipping/copying the built artifact
alongside the embedded binaries at install and startup time - real ongoing
complexity (a whole CI workflow, OS-specific extension directory layouts,
install-time file copying) to avoid asking the user to install Postgres.

A code review of the resulting design concluded this complexity isn't
worth it: Conclave's actual users are technical (the target audience runs
local AI coding agents against their own repos), and a required native
Postgres install is an acceptable, much simpler alternative.

## Decision

Native Postgres is now a required, externally-provisioned dependency.
Conclave connects to a connection string the user or operator supplies; it
no longer downloads, starts, stops, or manages a Postgres process, and no
longer builds or bundles `pgvector` itself.

- `internal/db.Connect(ctx, connString)` opens a pool and checks the
  server meets a pinned minimum version (Postgres 17, `minServerVersionNum
  = 170000`) via `server_version_num`.
- `internal/db.EnsureVectorExtension` runs `CREATE EXTENSION IF NOT EXISTS
  vector` - it assumes the native Postgres install already has `pgvector`
  available (installed via the platform's own packages: apt's
  `postgresql-*-pgvector`, Homebrew's `pgvector` formula, PGXN, or
  StackBuilder on Windows), and returns an error pointing at this decision
  if that extension isn't installable.
- `internal/provision.DetectPostgres` gives the installer a best-effort
  heads-up (checks `psql --version` is on PATH and roughly matches the
  pinned major version) but never installs Postgres itself - unlike the
  CLI provisioning in decision [0014](0014-cli-provisioning-assumptions.md),
  provisioning a system service needs privileges an installer shouldn't
  silently assume, and the native package managers differ too much to
  pick one path the way npm let CLI installation.
- Desktop (Wails) and server/web deployment both still work; only how
  Postgres is provisioned changes. Wails' `App.Startup` reads
  `CONCLAVE_DATABASE_URL` (a config system - ticket CV-38 - will replace
  this env var with a proper typed config file).

The whole "build pgvector from source in CI, ship it alongside embedded
binaries" pipeline (`.github/workflows/pgvector-build.yml`,
`internal/db.InstallExtension`, the `CONCLAVE_PGVECTOR_DIR` test wiring) is
removed; DB-backed tests connect to a native Postgres via
`CONCLAVE_TEST_DATABASE_URL` instead (`internal/db.TestPool`), using a
fresh schema per test for isolation.

## Alternatives considered

- **Keep embedded Postgres, fix the pgvector pipeline properly** (e.g. a
  more robust per-OS CI matrix): rejected - the CI build/ship pipeline is
  real ongoing maintenance for a problem native package managers already
  solve, and the target users are technical enough to run one install
  command.
- **Detect and offer to use a system Postgres, but still support a fully
  embedded fallback**: rejected as unnecessary dual-maintenance - decision
  0004 considered reusing a system Postgres and rejected it specifically
  to avoid version/extension conflicts and ownership ambiguity; this
  reversal accepts that exact tradeoff now that native install is the only
  path, so there's no second path to keep working.

## Consequences

- Easier: no CI-built pgvector artifact to produce, version, or copy into
  place; no per-OS "where did embedded-postgres actually extract its
  binaries" directory-layout guessing (`internal/db/extension.go`, now
  deleted); DB-backed tests connect to one ordinary Postgres instead of
  each spinning up (and tearing down) its own embedded process.
- Harder: Conclave now depends on the user or operator having Postgres 17+
  with `pgvector` installed and reachable before first run; `db.Connect`'s
  version check and `EnsureVectorExtension`'s error message are the whole
  of that guidance for now - a friendlier first-run setup check belongs to
  the installer/config work (CV-38) rather than this ticket.
- Revisit if: a future target audience is less technical than assumed
  here, or a lightweight, properly-pgvector-capable embedded option
  appears that doesn't repeat decision 0004's original problem.
