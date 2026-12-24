# 0011 — pgvector built in CI, shipped as a bundled extension binary

## Context

[0008](0008-pgvector-provisioning-gate-failed.md)–[0010](0010-pgvector-extended-research-recommendation.md)
established that no third-party prebuilt pgvector distribution satisfied all
of Conclave's evaluation criteria (license clarity, all-3-OS coverage,
feature-complete builds, and maintenance confidence) at once, and that
requiring the end user's
machine to have a C toolchain (for a first-run source build) is a heavy,
asymmetric ask, especially on Windows.

## Hypothesis

The provisioning problem is specific to *who* builds pgvector and *when* —
not to pgvector needing a toolchain at all. If Conclave's own release
pipeline builds pgvector from source once per OS, against the exact
embedded-Postgres version/ABI Conclave ships, the compiled extension
(`.so`/`.dll`/`.dylib` + control/SQL files) can be packaged into the
installer/release artifacts like any other bundled binary — the end user
never builds anything or needs a toolchain.

## Decision

Build pgvector from source in a CI matrix (Linux/macOS/Windows), one job per
OS, compiled against the exact embedded-Postgres version Phase 1 pins (in
`go.mod`/the embedded-Postgres library config). Package each OS's resulting
extension files into that OS's release/installer artifact; at first run,
after Conclave fetches and starts the embedded-Postgres binary, it installs
these CI-built extension files into that instance's directories. No
third-party redistributed binary, no end-user C toolchain, no Docker
dependency.

This supersedes the license/maintenance-risk tradeoffs weighed in 0009-0010:
the artifact Conclave ships is Conclave's own CI output, built from
pgvector's own (PostgreSQL-licensed) source — not a third party's
unlicensed or Windows-incomplete redistribution.

## Alternatives considered

Covered in 0008-0010: third-party prebuilt bundles (license/coverage gaps),
official pgvector Docker image (reintroduces a Docker dependency), end-user
first-run source build (heavy Windows toolchain ask). This decision is a
build-time/CI relocation of the "build from source" option rather than a new
option — it keeps the clean-licensing property of building from source
while removing the end-user-facing cost.

## Consequences

- CI must pin and track the exact embedded-Postgres version/ABI; **pgvector
  is rebuilt whenever that version bumps**, as policy, since the extension
  binary is compiled against one specific Postgres build. (Postgres
  generally preserves extension ABI compatibility across minor releases of
  the same major version, so a same-major-version bump may work unrebuilt in
  practice — but Conclave does not rely on that: any version bump triggers a
  rebuild, to avoid depending on an ABI guarantee we haven't verified case by
  case.) Decision 0004 (embedded-Postgres version pinning) and this CI step
  are now coupled and must change together.
- Adds a CI matrix build (3 OS jobs) to the release pipeline, not yet
  implemented — this decision authorizes the approach; the actual CI config
  and packaging step are Phase 1 implementation work.
- The Phase 1 gate from Issue #2 is satisfied in principle by this design;
  it is only verified in practice once the CI matrix build exists and a
  smoke test (`CREATE EXTENSION vector`) passes on all three target OSes.
