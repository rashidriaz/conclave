# 0018 — Repo-review RAG skill: plan (pending user review, not approved)

**Status: proposed — pending user review.** This is a plan, written under the "don't block,
log it, discuss in the morning" directive. Nothing beyond the skeleton named in "What's built
so far" below has been implemented. Do not treat any part of this as decided until the user
reviews it.

## Context

CV-46 (lower priority than the PR consolidation and docs restructure): a Claude Code skill,
living in this repo, that chunks `docs/decisions/` into Conclave's own retrieval architecture
(reusing `internal/retrieval`'s graph/rank/embed/budget pieces rather than inventing a second
RAG stack), runs before every commit (blocking the commit until it approves), and remembers
dismissed false positives across runs so they're never re-flagged.

## Goal

Catch a commit that contradicts, silently reverses, or drifts from a decision already on record
in `docs/decisions/` - before it lands, not after.

## Proposed design

### 1. Indexing

- A pre-commit hook (new, additive to `.githooks/pre-commit`) invokes the skill.
- The skill chunks every file under `docs/decisions/` (one chunk per `##` section: Context,
  Decision, Alternatives, Consequences) into a small embedded store - reusing
  `internal/retrieval.Embedder` (the feature-hashing embedder, decision 0013) and a lightweight
  schema modeled on `playbooks`/`links` rather than a new table family, so this skill is a
  consumer of Conclave's own retrieval primitives, not a parallel implementation.
- Re-chunks only files that changed since the last indexed commit (content-hash comparison per
  file), not the whole tree every run.

### 2. Review

- For the files staged in the commit, retrieve the decisions most semantically related to the
  diff (via `internal/retrieval.RankBySimilarity`-style scoring against the chunk store).
- An LLM call (the active `claude`/`codex` CLI, same pattern as the existing Codex-review-loop
  skill) is given the diff plus the retrieved decisions and asked: does this diff contradict,
  silently reverse, or drift from any of them without a new decision entry? Findings are
  reported, never auto-applied - **no doc or decision file is changed by the review itself**
  without explicit user approval, matching the brief's instruction exactly.
- Per-module/per-language rule sets (e.g. Go idioms for `internal/`, this repo's own
  config/logging/cerrors conventions) are checked the same way: a second, smaller retrieval
  pass over a curated rules file per module/language (not yet written - see "Open questions").

### 3. Blocking + state

- The hook fails (blocks the commit) if the skill reports any unresolved finding.
- Each finding gets a stable id (hash of: file path, decision chunk id, a short normalized
  description) so a re-run against an unchanged diff produces the same id.
- A dismissal store (plain JSON or a small SQLite file under `.conclave-review/`, not
  Conclave's own Postgres - this is pre-commit tooling that must work the same way whether or
  not a connection to Conclave's configured Postgres is reachable from wherever the hook runs
  (a bare `git commit` outside the app's own runtime, CI without DB access), and shouldn't mix
  review-history bookkeeping into product data regardless). It records a
  dismissed finding's id, who dismissed it, when, and why. A dismissed id is never re-flagged in
  a later run, even against a different diff, unless the underlying decision chunk itself
  changes (then it's treated as new).

### 4. Reporting

- Every run writes a timestamped report: raw run data (findings, verdicts, dismissals applied)
  as JSON, rendered to HTML via a small Go template + a `go run` script that can re-render any
  stored run on demand - so a report is always reproducible later, not just shown once and lost.
- Reports live under `.conclave-review/reports/<timestamp>.json` (+ rendered `.html`), gitignored
  (local review history, not repo content) unless the user wants them committed.

## Open questions (for the user, not decided here)

- Where do per-module/per-language rule sets actually live, and who writes the first ones? This
  plan assumes a new `docs/review-rules/<module-or-language>.md` per set, but that's a guess.
- Should the dismissal store be committed (shared review history across the team) or
  gitignored (per-machine)? Shared needs conflict-resolution on simultaneous dismissals;
  per-machine loses history on a fresh clone.
- Blocking every commit is strict - does the user want a bypass for a deliberate WIP commit
  (e.g. `git commit --no-verify`, already disallowed by this repo's git safety convention for
  Claude sessions, but a human developer might reasonably want one)?
- Scope of "every commit": this repo only, or does Conclave itself (the product) later offer
  this as a reusable capability for a user's own repos? This plan assumes repo-local only.

## What's built so far

The retrieval-quality vertical slice this plan named as its first step is done - see decision
[0022](0022-repo-review-rag-retrieval-slice-result.md): `internal/reporeview` chunks
`docs/decisions/` and ranks chunks against a diff by embedding similarity, validated against two
hard-coded test diffs. Still not built: the LLM contradiction-check call, the pre-commit hook,
and the dismissal store - this plan's design for all three stands as written above, unchanged by
the slice.
