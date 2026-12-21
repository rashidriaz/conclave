# 0004 — Embedded Postgres, always Conclave's own instance

## Context

Conclave needs a real relational database with `pgvector` support for RAG,
and must work as a single-user local app with no separate install step for
a database server.

## Hypothesis

Managing a real Postgres binary as a self-contained child process (the same
subprocess-supervision pattern already needed for `claude`/`codex` CLIs)
gives full SQL/extension capability (notably `pgvector`) without asking the
user to install and administer Postgres themselves, and without the data-
isolation risk of silently reusing whatever system Postgres happens to be
installed.

## Decision

An embedded-Postgres Go library (e.g. `fergusstrange/embedded-postgres`-
style) that fetches a small precompiled binary from a CDN on first run and
caches it — not bundled in the installer, not detected/reused from a system
install. Conclave always runs its own instance.

## Alternatives considered

- **SQLite**: zero-install, but no native `pgvector`-equivalent extension
  ecosystem and no recursive-CTE-over-foreign-keys story as mature as
  Postgres for the document-graph need (see
  [0006](0006-relational-graph-no-graphdb.md)).
- **Detect/reuse a system Postgres**: avoids managing a child process, but
  risks port/version/extension conflicts with whatever else uses that
  instance, and couples Conclave's schema lifecycle to an install it
  doesn't own.

## Consequences

- Easier: zero manual setup for the user; consistent Postgres version
  across machines; same supervision/crash-recovery pattern already needed
  for CLI subprocesses.
- Harder: must independently confirm the chosen embedded-Postgres
  distribution actually provisions `pgvector` as a server extension (not
  just `pgx`'s client-side vector type) on all three target OSes — flagged
  as real implementation risk, not yet verified. This is explicitly a
  Phase 1 gate, not assumed true here.
- Revisit if: Phase 1's `pgvector`-provisioning check fails on any target
  OS — the fallback path isn't designed yet because it isn't needed unless
  that check fails.
