# 0010 — pgvector provisioning: extended research and recommendation

## Context

[0009](0009-pgvector-bundle-verification-result.md) found that the two bundle
candidates discovered by the initial search both have a disqualifying gap.
Before falling back to 0008's remaining options, further avenues were
checked per instruction: a Docker-based bundled image, Windows-specific
prebuilt options (vcpkg or otherwise), and pgvector's own official
distribution channels.

## Hypothesis

A prebuilt pgvector distribution exists, properly licensed and verified
working, that covers all three target OSes without a disqualifying gap.

## Decision

**Still not confirmed as a clean yes — recommending a path rather than a
bundle.** Findings:

- **Official `pgvector/pgvector` Docker image exists** (e.g.
  `pgvector/pgvector:pg18-trixie`, confirmed via third-party docs mirroring
  its tag list) — maintained by the pgvector project itself, properly
  licensed (PostgreSQL License, same as Postgres and pgvector upstream).
  This is the single most trustworthy artifact found. But it is a **Linux
  container image**; running it on Windows/macOS requires Docker Desktop
  installed and running on the user's machine. That is a materially heavier,
  more visible dependency than the zero-install goal [0004](0004-embedded-postgres.md)
  was written to preserve — most non-technical users don't have Docker (or
  an alternative container runtime such as Podman), and "install a
  container runtime first" is a much bigger ask than an embedded binary.
  **Noted explicitly as the tradeoff, not adopted.**
- **No vcpkg port of pgvector exists.** Confirmed by search; vcpkg has no
  curated recipe for it.
- **`andreiramani/pgvector_pgsql_windows`**: an unofficial but well-adopted
  community project (243 stars, 32 forks, 82 commits) publishing prebuilt
  pgvector `.dll` builds for Windows, each release tested against specific
  PostgreSQL minor versions (e.g. 18.4, 17.6, 16.14 on Windows 11 x64) — the
  version-pinning is more precise than anything else evaluated so far for
  that release, though later releases (0.8.7, 1.0.0) are tested only against
  major versions, not individual minor releases — so this precision doesn't
  hold across the whole project.
  **However: no license is declared anywhere in the repo or releases**,
  which is the same disqualifying gap as `allfuel/lpg` in 0009 — redistributing
  it in a shipped installer without a stated license is a real legal risk,
  not a technical one.
- Linux and macOS have a materially lighter path than Windows: pgvector
  builds from source there with `make` against a C compiler (gcc/clang) and
  the matching PostgreSQL development headers (`pg_config`/PGXS) — either
  already present or a standard, lightweight one-time install
  (`build-essential` / Xcode Command Line Tools, plus `postgresql-server-dev`
  or equivalent) — nowhere near the weight of a full Windows MSVC toolchain.

## Recommendation (for the user to decide, not picked silently)

No single prebuilt bundle clears both bars (license clarity + all 3 OSes)
at once. The two live shapes of a real answer:

1. **Platform-split: build-from-source on Linux/macOS, accept the
   unofficial Windows binary.** Lightest end-user footprint; Windows carries
   a real but small legal/maintenance risk (unlicensed third-party binary)
   that could be mitigated by vendoring that exact release's source under
   our own build, or by opening an issue asking the author to add a
   license. This is the recommended path if shipping without a Docker
   dependency is the priority — which 0004 suggests it is.
2. **Build from source on all three OSes**, requiring a C toolchain
   (`build-essential`/Xcode CLT on Linux/macOS, MSVC Build Tools on Windows)
   *and* matching PostgreSQL development headers/`pg_config`/PGXS as a
   first-run installer step — a compiler alone isn't sufficient to build
   pgvector's Makefile. Cleanest licensing story (no redistributed
   binaries at all, just build tooling + pgvector's own source, PostgreSQL
   License), heaviest end-user friction on Windows specifically (MSVC Build
   Tools alone is a multi-hundred-MB to multi-GB download).

The Docker-image and drop-pgvector-entirely options are not recommended:
Docker reintroduces exactly the install-step burden 0004 ruled out, and
dropping server-side pgvector abandons a core requirement to work around a
packaging problem rather than solve it.

## Alternatives considered

Covered inline above (Docker image, vcpkg, andreiramani Windows build,
source build per OS).

## Consequences

- Phase 1 remains blocked until the user picks between path 1 and path 2
  above (or supplies a different direction). Whichever is chosen, the
  concrete smoke test (fetch/build + `CREATE EXTENSION vector`) must still
  be run on all three target OSes before the Phase 1 gate is marked
  satisfied.
