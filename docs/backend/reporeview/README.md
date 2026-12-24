# reporeview

Pre-commit decision-contradiction check (decisions 0018/0022/0023): does the staged diff
contradict, reverse, or silently drift from a decision already on record in `docs/decisions/`,
without a new decision entry recording the change?

## What it does

- `ChunkDecisions` splits every `docs/decisions/*.md` into one chunk per `## ` section.
- `RankByRelevance` embeds chunks and the diff with `internal/retrieval.Embedder` (decision
  0013's feature-hashing embedder, reused) and ranks by cosine similarity.
- `Pipeline` retrieves the top 5 candidates, asks a `Reviewer` (the real implementation,
  `CLIReviewer`, shells out to `codex`/`claude`, 3-minute bound), filters through the
  `DismissalStore`, and returns a `Report`. `Report.Blocked()` is true iff any finding is still
  undismissed.
- `Finding` ids are stable (hash of file, decision doc, section, normalized description), so a
  dismissal survives across runs against an unchanged diff. A dismissal is tied to the decision
  chunk's content hash and stops applying once that chunk's own content changes.
- `Report`/`WriteJSON`/`RenderHTML` write one JSON + one HTML file per run.

## API

- `Pipeline(ctx, decisionsDir, diff, label string, reviewer Reviewer, store *DismissalStore, now time.Time) (Report, error)`
- `Reviewer` interface / `CLIReviewer{Command, WorkDir}` - the real implementation
- `LoadDismissalStore(path) (*DismissalStore, error)`, `(*DismissalStore).Dismiss(...)`
- `Report.Blocked() bool`, `(Report).WriteJSON(path)`, `RenderHTML(report) (string, error)`

## Entry point

`cmd/reporeview` - reads `git diff --cached`, runs the pipeline, writes
`.conclave-review/reports/<timestamp>.{json,html}`, prints undismissed findings to stderr, exits
1 to block the commit if any remain.

## Wiring

Invoked from `.githooks/pre-commit` as the last (most expensive) leg, same skip-honestly
pattern as every other leg there: it runs only when both `go` and the configured review CLI
(`$CONCLAVE_REVIEW_CLI`, default `codex`) are on `PATH`; absent either, it logs a skip message
and does not block the commit. `.conclave-review/dismissals.json` and
`.conclave-review/reports/` are committed, not gitignored (decision 0023) - this is this repo's
own shared review history, not per-machine scratch state.

## Known gaps

- Per-module/per-language rule sets (decision 0018's second open question) aren't read by this
  pipeline - it only checks against `docs/decisions/*.md`. The PR-review skill
  (`.claude/commands/review-pr.md`, decision CV-53) covers that ground separately, for a whole
  PR rather than one commit's diff, citing `CLAUDE.local.md` directly.
- No bypass flag by design (decision 0023) - a false positive is dismissed explicitly, recorded
  and attributed, not skipped silently.
