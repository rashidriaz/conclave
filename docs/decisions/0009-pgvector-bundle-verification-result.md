# 0009 — pgvector-bundled Postgres distribution: verification result

## Context

[0008](0008-pgvector-provisioning-gate-failed.md) left the Phase 1 binary-source
decision open, with path 1 ("switch to a binary source that bundles
`pgvector`") as the preferred direction, on condition that a concrete
distribution be verified to actually exist and work on all three target OSes
before committing to it in code.

## Hypothesis

A maintained, properly licensed Postgres+pgvector binary bundle exists,
covering Windows, macOS, and Linux, suitable for a desktop app to download
and run unattended on first launch.

## Decision

**Hypothesis not confirmed — path 1 does not currently have a candidate that
passes verification.** Two public candidates were checked; neither qualifies
outright:

- **`allfuel/lpg`** (relocatable Postgres 18.1 + pgvector 0.8.1, tarballs for
  windows-amd64/darwin-amd64/darwin-arm64/linux-amd64/linux-arm64): no
  LICENSE file or declared license for the project or the redistributed
  binaries; the latest release's actual asset list could not be confirmed
  present; 13 commits, 3 stars, no visible ongoing maintenance signal. Not
  safe to depend on for a shipped installer's first-run download.
- **`boomship/postgres-vector-embedded`** (MIT-licensed project, Postgres
  18.6 + pgvector 0.8.6): the "lite" variant covers all 3 OSes including
  Windows and could be used uniformly to avoid Windows's missing "full"
  build, but "lite" drops SSL/ICU/LZ4/ZSTD/XML/LLVM/UUID everywhere — a real
  capability loss (no SSL for Postgres connections, no ICU collation), not
  just a Windows asymmetry, so using it on all three OSes isn't a clean
  escape from the gap either. Single maintainer, 2 stars, explicitly "not
  accepting PRs or feature requests."

Neither distribution is a vendor-backed, actively-maintained artifact a
shipped product should take a hard first-run dependency on. This is reported
as a genuine blocker rather than picked silently, per the instruction to
verify before committing in code and to only fall back to options 2-4 of
0008 if truly no bundle pans out.

## Alternatives considered

- Re-run the search later / watch `boomship/postgres-vector-embedded` for its
  promised Windows full-variant release — defers the decision, doesn't
  resolve it now.
- Fall back to 0008's option 2 (self-install `pgvector`'s own build output
  onto stock zonky/fergusstrange binaries): pgvector itself publishes no
  prebuilt binaries either (source-only, built via `make`/`nmake`), so this
  path still needs *someone's* prebuilt `.so`/`.dll` per compatible Postgres
  major version per OS — the same provenance problem, one layer down.
- Fall back to 0008's option 3 (build from source on first run): the only
  path with no missing-bundle risk, at the cost of requiring a C toolchain
  (MSVC on Windows) on the end user's machine — conflicts with the
  zero-setup installer goal 0004 was written to preserve.

## Consequences

- Phase 1 is still blocked on this choice. The three live options are: (a)
  accept one of the two verified-imperfect bundles above with its stated gap
  (license risk for `lpg`, Windows feature-parity gap for
  `postgres-vector-embedded`), (b) commit to building `pgvector` from source
  on first run and accept the C-toolchain requirement, or (c) revisit 0005
  and drop server-side `pgvector`.
- Whichever of (a)/(b) is chosen, re-verify it concretely (actual binary
  download + `CREATE EXTENSION vector` smoke test) on all three target OSes
  before marking Phase 1's gate satisfied. Option (c) has no extension to
  verify; it would instead need its application-side similarity code tested.
