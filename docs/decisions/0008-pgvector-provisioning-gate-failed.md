# 0008 — pgvector provisioning gate failed; embedded-Postgres binary source needs a decision

## Context

[0004](0004-embedded-postgres.md) flagged, as an explicit Phase 1 gate, that the
chosen embedded-Postgres Go library must provision `pgvector` as a server
extension (not just `pgx`'s client-side vector type) on Windows, macOS, and
Linux before Phase 1 schema/migration work proceeds.

## Hypothesis

`fergusstrange/embedded-postgres` (and the `zonkyio/embedded-postgres-binaries`
it pulls from) bundles only stock PostgreSQL binaries, with no third-party
extensions — so `CREATE EXTENSION vector` would fail on a freshly provisioned
instance on all three target OSes.

## Decision

**Not yet decided — this is the blocker.** The hypothesis is confirmed by
public documentation (see Alternatives considered), so the gate in 0004 has
failed as written: `zonkyio/embedded-postgres-binaries` ships plain Postgres
binaries only; `pgvector` is not included. `fergusstrange/embedded-postgres`
consumes those same binaries and inherits the gap.

Surfaced to the user rather than silently substituted, per the "revisit if"
clause in 0004 and the no-silent-edit rule for decisions. Candidate paths,
none yet chosen:

1. Switch the embedded-Postgres binary source to one that bundles `pgvector`
   (e.g. the `pgbox`/`postgres-vector-embedded` style of distribution that
   ships Postgres + pgvector together per OS/arch).
2. Keep `fergusstrange/embedded-postgres` for the server binary, but fetch and
   install the matching precompiled `pgvector` extension files ourselves on
   first run, per target OS — the shared library (`.so`/`.dll`/`.dylib`) into
   `lib/`, control and SQL files into `share/postgresql/extension/`.
3. Build `pgvector` from source on first run (ties the install step to a C
   toolchain being present — undesirable for a zero-setup local app,
   especially on Windows).
4. Drop `pgvector` as a server extension; compute similarity in application
   code (Go) instead of in SQL — revisits 0005. `pgx`'s client-side vector
   type still requires the server extension to exist, so it is not an
   escape hatch here.

## Alternatives considered

Evidence for the Decision's hypothesis:
- `pg-embed` (Rust, also built on `zonkyio/embedded-postgres-binaries`)
  documents explicitly that third-party extensions, pgvector included, are
  not in the precompiled binaries and must be installed separately.
- The `zonkyio/embedded-postgres-binaries` project's own description does not
  list `pgvector` among its bundled extensions.
- Projects that do need pgvector in an embedded Postgres (`pgbox`,
  `postgres-vector-embedded`) each bundle their own Postgres + pgvector
  binaries rather than relying on zonky's — precedent for path 1, though not
  proof it is the best path; see 0009 for the actual verification.

## Consequences

- Phase 1 schema/migration work is blocked on this decision — proceeding
  with `fergusstrange/embedded-postgres` as originally assumed in 0004 would
  ship a database that cannot run the pgvector-backed similarity search
  Conclave's RAG features depend on.
- Whichever path is chosen must be re-verified on all three target OSes
  before Phase 1 is considered complete, per the original gate.
