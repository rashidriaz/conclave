# 0023 — Repo-review RAG skill: full review pipeline (decision 0018, built; hook wiring deferred)

## Context

Decision 0018 proposed the design; decision 0022 validated its retrieval-quality assumption.
This decision records the next step 0018 named - the LLM contradiction-check, the pre-commit
blocking decision, and the dismissal store - and explains why `.githooks/pre-commit` itself
isn't touched in this PR.

## Decision

`internal/reporeview` (extended, same package as decision 0022) now has:

- `Finding`/`NewFinding` - a stable id (hash of file, decision doc, section and a normalized
  description) so a re-run against an unchanged diff produces the same id, letting a dismissal
  survive across runs.
- `DismissalStore` - a JSON file (`.conclave-review/dismissals.json`), loaded/saved sorted by
  finding id for a stable diff. A dismissal also records the decision chunk's content hash at
  dismissal time; if that chunk's content later changes, the finding is treated as new again
  (0018's own requirement).
- `Report`/`WriteJSON`/`ReadReportJSON`/`RenderHTML` - one JSON + one HTML file per run under
  `.conclave-review/reports/<timestamp>.{json,html}`, re-renderable from the JSON alone.
- `Reviewer` (interface) / `CLIReviewer` - shells out to the configured CLI (`codex` by default,
  `$CONCLAVE_REVIEW_CLI` to override) non-interactively and read-only, following the same
  `exec --skip-git-repo-check -s read-only -o <file> "<prompt>"` pattern as the existing
  Codex-review-loop skill. Bounded by a 3-minute timeout so a hung subprocess can't block a
  commit indefinitely. The prompt requires a bare JSON array back, same reason the
  Codex-review-loop skill requires a parseable verdict line - unattended parsing, no prose to
  scrape.
- `Pipeline` - chunks `docs/decisions/`, ranks the top 5 against the diff (candidateCount,
  the same budget-cap reasoning as `RankBySimilarity`'s own `candidateCap`, decision 0006), asks
  the reviewer, filters through the dismissal store, returns a `Report`. `Report.Blocked()` is
  true iff any finding is still undismissed.
- `cmd/reporeview` - the real entry point: reads `git diff --cached`, runs the pipeline, writes
  both report files, prints undismissed findings to stderr, and exits 1 to block the commit if
  any remain.

**Dismissal store and reports are both committed, not gitignored** - this resolves 0018's first
open question. The user explicitly wants "complete history of every review" and a false-positive
flag to carry forward for future reviews and future recurrence counting - a per-machine history
would lose exactly that the moment someone re-clones or switches machines. Known tradeoff:
`.conclave-review/reports/` grows one JSON+HTML pair per commit, forever, with no pruning
designed into this decision - acceptable for now, revisit if repo size becomes a real complaint.

**Scope stays repo-local** (0018's fourth open question) - nothing here builds this as a
reusable capability for other repos.

**No bypass flag** (0018's third open question) - a confirmed false positive is dismissed
explicitly (recorded, attributed, carried forward), not skipped silently. There is deliberately
no `--no-verify`-equivalent escape hatch inside `reporeview` itself; the existing `git commit
--no-verify` already exists at the git level and isn't this package's to re-litigate.

**Per-module rule sets** (0018's second open question, `docs/review-rules/`) are not built in
this decision - nothing in this pipeline reads such a directory yet. Left open for the next step
that actually ports a rule-set skill into the repo.

## What's deliberately NOT in this PR: the actual `.githooks/pre-commit` wiring

`.githooks/` doesn't exist on this branch's lineage - it was added directly to `develop`
(`feat: #20 add pre-commit/pre-push hooks...`) after this backend stack had already diverged, and
the backend stack (native Postgres, observability, this RAG plan, Phases 6-10) hasn't merged back
into `develop` yet. Wiring the hook here would mean either a large, out-of-scope rebase of this
entire stack onto `develop`, or inventing a second, parallel `.githooks/pre-commit` that would
conflict with the real one the moment these stacks converge - the same class of problem the
CV-18 `CONTEXT.md` merge conflict already showed up once. The hook step itself is a small,
mechanical addition (one line in `.githooks/pre-commit` calling `go run ./cmd/reporeview -label
"$(cat "$1")"` from a `commit-msg` hook, or a pre-commit-time invocation with a generic label,
since the commit message doesn't exist yet at `pre-commit`) - it belongs in its own PR based on
`develop`, sequenced to land once this stack (or at least `cmd/reporeview`) has merged.

## Consequences

- Every future commit is one step closer to being checked against recorded architecture
  decisions automatically, but is **not yet actually blocked** - that only takes effect once the
  deferred hook-wiring PR lands on top of a merged `develop`.
- `internal/reporeview` depends on `codex` (or `$CONCLAVE_REVIEW_CLI`) being installed and signed
  in wherever a commit happens - same operational requirement the existing Codex-review-loop
  skill already has, now also a (future) commit-time dependency, not just an interactive one.
- Revisit if: the committed `.conclave-review/reports/` history grows large enough to be a real
  repo-size complaint (prune or summarize, keeping the dismissal store itself intact); or if a
  WIP/bypass need turns out to be real in practice despite 0018's third open question being
  resolved against one here.
