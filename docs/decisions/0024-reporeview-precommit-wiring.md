# 0024 — reporeview pre-commit wiring landed

## Context

Decision 0023 built the full `internal/reporeview`/`cmd/reporeview` pipeline but deliberately
left `.githooks/pre-commit` untouched, because `.githooks/` lived only on `develop` at the time
and the backend stack carrying `cmd/reporeview` hadn't merged back into `develop` yet - wiring
it in would have meant either an out-of-scope rebase or a second, conflicting `pre-commit` file.

That merge happened (the full backend/frontend PR stack landed on `develop`), so the condition
0023 named for doing this as "its own small PR" is now met.

## Decision

`.githooks/pre-commit` gained one new leg, appended last (most expensive - an LLM call, bounded
at 3 minutes): it runs `go run ./cmd/reporeview` against the staged diff and blocks the commit
on any undismissed finding against `docs/decisions/`.

Matches the file's existing idiom exactly rather than inventing a new one: skips itself
honestly, with a clear stderr message, when `go` or the configured review CLI
(`$CONCLAVE_REVIEW_CLI`, default `codex`) isn't on `PATH` - same pattern `golangci-lint`,
`eslint`, and `tsc` already use in this file. No new flag or bypass was added; a false positive
is still dismissed explicitly via the existing `DismissalStore`, per 0023's own "no bypass flag"
rule.

Also added `docs/backend/reporeview/README.md` (the package had none) and linked it from
`docs/backend/README.md`'s module index, and corrected `cmd/reporeview/main.go`'s own package
comment, which still said the wiring "isn't in this PR yet."

**`CLIReviewer`'s invocation changed from 0023's recorded pattern, and this entry is that
change's record** - this hook's own first real-commit test against itself caught the gap
(reporeview correctly flagged that review.go now diverged from 0023's "Decision" section
with no new entry covering it, before this paragraph existed). 0023 described `CLIReviewer`
passing its whole prompt as the trailing command-line argument to `codex exec`. That
exceeds Windows' ~8191-char `CreateProcess` command-line limit on any real diff plus five
decision chunks - confirmed by running this wiring for real, which failed with "The command
line is too long" on its first live attempt. `CLIReviewer.Review` now pipes the prompt over
stdin (`codex exec ... -` instead of `codex exec ... "$prompt"`) - `codex exec`'s own
`--help` documents reading the prompt from stdin when `-` is given. No other behavior
changed; the 3-minute timeout, the JSON-only output contract, and the read-only sandbox flag
are all unchanged.

**The hook also re-stages `.conclave-review/` after every run, pass or fail** - without
this, the report a run just wrote is never part of the commit it describes: `cmd/reporeview`
writes its report before `pre-commit` creates the commit object, and nothing re-added it to
the index, so a clean run's own report was silently left untracked forever (confirmed: the
first clean run after this fix left exactly that file sitting as `??` in `git status` until
the next, unrelated commit happened to catch it). `.githooks/pre-commit` now runs
`git add "$ROOT/.conclave-review"` immediately after `cmd/reporeview` returns, before
deciding whether to block - same restaging idiom the `gofmt`/ESLint legs already use for
their own in-place fixes. A `git add` failure here is reported to stderr, not silently
swallowed, but does not itself block the commit - staging a review report failing is not a
reason to lose otherwise-good work, but silently claiming "always restaged" while tolerating
a failure with zero signal would have been its own quiet lie (caught by this same hook's own
first run against this exact change, before this sentence existed).

## Consequences

- Every commit from here on is actually checked against recorded decisions, not just capable of
  being checked - closing the gap 0023 left open.
- `codex` (or `$CONCLAVE_REVIEW_CLI`) being installed and signed in is now a real commit-time
  dependency on whichever machine runs `git commit` here, not just an interactive one - as 0023
  already flagged as a known consequence of building this at all.
- Revisit if: the review call's latency (up to 3 minutes) becomes a real complaint in practice -
  the fix would be tightening `reviewTimeout` or the candidate count, not removing the gate.
