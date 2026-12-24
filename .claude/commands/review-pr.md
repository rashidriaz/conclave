---
name: review-pr
description: Multi-cycle PR review for Conclave (Go backend + React/Wails frontend) — repo guidance, security, code quality, composition, React, web design/accessibility, git history. Enriches diff analysis with live codebase context (barrel exports, context/provider discovery, pattern reuse) before running cycles. Supports --re-review mode for comment triage + focused re-review of new commits. Pass --fast to skip codebase enrichment.
argument-hint: "[--re-review] [--fast] [--local | --agent | --json] [security | react | a11y | quality | all | <cycle-numbers>]"
allowed-tools:
  - "Bash(git *)"
  - "Bash(gh *)"
  - "Bash(go *)"
  - "Bash(npx *)"
  - "Bash(find *)"
  - "Bash(grep *)"
  - "Bash(ls *)"
  - "Bash(cat *)"
  - Read
  - Grep
  - Glob
  - Agent
metadata:
  version: "1.0.0"
  domain: review
  scope: pr
  output-format: inline-comments
  ported-from: "cynable-fe review-pr.md v4.2.0 — structure and methodology only; every piece of repo-specific guidance below is rewritten for this repo"
---

# PR Review (Conclave)

Multi-cycle pull request review for this repo. Runs Cycle 1 (repo guidance) first as a
blocking step, then Cycles 2–7 in parallel, with confidence scoring before posting.

This skill is self-contained: every file, doc, and convention it cites is one that actually
exists in this repo as of its authoring (2026-12-24). It does not depend on `docs/agents/*`,
`docs/skills/*`, or any external code-graph tool — none of those exist here. If a cited file
moves or is renamed, update the citation, not the check it backs.

---

## Step 0: Output Mode Detection (FIRST — before everything else)

Parse `$ARGUMENTS` and environment to select one of four output modes:

| Mode      | Trigger                                            | Behaviour                                                |
| --------- | --------------------------------------------------- | ---------------------------------------------------------|
| `gh`      | `gh` available AND PR exists AND no override flag    | Post inline comments via `gh pr review` (default)         |
| `--local` | `--local` flag in `$ARGUMENTS`                       | Print findings to conversation only; no `gh` calls        |
| `--agent` | `--agent` flag OR no TTY OR `gh` unavailable         | Output markdown findings to conversation                  |
| `--json`  | `--json` flag                                        | Emit JSON array `{severity, cycle, file, line, message}`  |

Detection commands (run together):

```bash
gh auth status 2>/dev/null && echo "GH_OK" || echo "GH_MISSING"
gh pr view --json number,state,isDraft,author 2>/dev/null || echo "NO_PR"
```

Record mode as `OUTPUT_MODE`. If mode is `gh` or `--local`, also store the PR number and base
branch.

---

## Step 1: Pre-flight Eligibility Gate

Before loading any guidance or spawning agents, run:

```bash
gh pr view --json state,isDraft,author,title,body,baseRefName 2>/dev/null
```

**Skip review entirely (with a one-line explanation) if any of the following are true:**

- PR state is `CLOSED` or `MERGED`
- PR is a draft (`isDraft: true`)
- The diff is trivially simple: only `go.sum` churn, only `package-lock.json`, only
  whitespace/formatting changes, or only comment-only edits
- The PR has already received a review from this skill in the current session (guard against
  double-posting)

There is no bot-author pattern to exclude here (no Dependabot/Renovate configured on this repo
as of authoring — confirm with `gh pr view --json author` if that ever changes and add the
pattern back).

Record `BASE_BRANCH` from `baseRefName`.

---

## Step 2: Mode Branch

If `$ARGUMENTS` contains `--re-review`, run Steps 0, 1, 3, 4, then jump to
[Re-Review Mode](#re-review-mode). Otherwise continue with cycle filtering below.

### Argument-Based Cycle Filtering

| Argument                      | Cycles to run          |
| ------------------------------ | ------------------------ |
| `security`                     | 1, 2                    |
| `react`                        | 1, 5                    |
| `a11y`                         | 1, 6                    |
| `quality`                      | 1, 3, 4                 |
| `all` or no selector           | 1, 2, 3, 4, 5, 6, 7      |
| Individual numbers e.g. `2 5`  | 1 + specified numbers    |

Cycle 1 always runs. Record `ACTIVE_CYCLES`.

---

## Step 3: Scope Establishment

```bash
git diff --name-only origin/${BASE_BRANCH}...HEAD
git diff --stat origin/${BASE_BRANCH}...HEAD
```

Record `CHANGED_FILES` and `DIFF_STAT`. Load only the guidance files relevant to the changed
areas (see the topic map in Cycle 1).

---

## Step 3.5: Codebase Context Enrichment

**Skip this step if `$ARGUMENTS` contains `--fast`.**

All sub-steps run in parallel. Collect results into `CODEBASE_CONTEXT`.

### 3.5a — Provider and Context Discovery (frontend only)

For each changed file under `frontend/src/`, find context/provider definitions accessible to
it (same directory or an ancestor up to `frontend/src/`):

```bash
find <file-dir> <file-dir>/.. -maxdepth 1 \( -name "*Context*" -o -name "*Provider*" -o -name "*Store*" \) \( -name "*.ts" -o -name "*.tsx" \) 2>/dev/null
```

Read each matched file to extract its exported value type. Record `AVAILABLE_CONTEXTS[file]`.

**Use:** a changed component receiving a prop whose type/shape matches something in
`AVAILABLE_CONTEXTS` is a likely prop-drilling violation (CLAUDE.local.md Part B rule 12) —
score the finding 85+, not 75.

### 3.5b — Package/Barrel Surface Discovery

- **Frontend:** for every directory containing a changed `.ts`/`.tsx` file, read its
  `index.ts`/`index.tsx` barrel (`cat <file-dir>/index.ts* 2>/dev/null`). Record
  `BARREL_EXPORTS[dir]`.
- **Backend:** for every Go package containing a changed file, list its exported identifiers:
  `grep -n '^func [A-Z]\|^type [A-Z]' <file-dir>/*.go`. Record `GO_EXPORTS[pkg]`.

**Use:**

- New frontend symbol not added to its directory's barrel → missing export finding, 90.
- A file imports a sibling by direct path when the barrel already exports it → import-boundary
  violation (CLAUDE.local.md Part B rule 9), 85.
- A new exported Go function/type with no doc comment above it (`docs/backend/README.md`'s own
  convention: "Doc comments on every exported `func`/`type`") → 85.
- A Go file outside a feature's own package reaching into another feature's **unexported**
  identifiers isn't possible (the compiler already forbids it) — instead check for a feature
  importing another feature's package and calling something that should have gone through
  `internal/app`'s composition layer instead (see Cycle 1's architecture checklist).

### 3.5c — Pattern Reuse Scan

For each structural pattern introduced in the diff (inline object/struct literals repeated
across call sites, a hand-rolled retry/polling loop, a bespoke parsing/formatting helper):

```bash
grep -rn "<pattern-keyword>" --include="*.go" --include="*.ts" --include="*.tsx" . 2>/dev/null | grep -v _test
```

Record `PATTERN_MATCHES[pattern]` — files outside `CHANGED_FILES` containing it.

**Use:**

- Appears in 2 other files → "consider extracting", LOW, 80.
- Appears in 3+ other files → "should be a shared type/hook/func", MEDIUM, 88 — list the files.
- Already extracted somewhere (a matching hook, util, or exported Go func exists) and the diff
  re-implements it → duplication, HIGH, 90 — name the existing owner (CLAUDE.local.md Part A
  rule 14/16).
- A capability the standard library or an already-imported dependency provides is hand-written
  instead → duplication, HIGH, 90.

### 3.5d — Sibling Structure Scan

```bash
ls <file-dir>/
```

Record `SIBLING_STRUCTURE[dir]`.

**Use:**

- Inline type in a changed `.tsx` file when a sibling `types/` folder convention applies
  elsewhere in the same feature → move it out (CLAUDE.local.md Part B rule 24), 85.
- Business logic inline in a React component when the file's directory already has sibling
  hooks doing the same kind of work → extract to a hook, 85.
- A changed Go file mixes handler + service + repository concerns with no sibling file split
  (`docs/backend/README.md`'s own "handler/service/repository layers" convention) → 85.
- A new file with meaningful logic and no colocated `_test.go`/`.test.tsx` — **this repo
  colocates tests beside source** (confirmed: `frontend/src/App.test.tsx`,
  `frontend/src/screens/Secrets/SecretsScreen.test.tsx`, `internal/*/..._test.go` throughout) —
  do not suggest a parallel `tests/` tree; that is not this repo's convention
  (CLAUDE.local.md Part A rule 23). Missing test → 88.

### 3.5e — Caller Discovery (grep-based)

This repo has no AST/code-graph database — do caller discovery with `grep`/`go doc` instead of
a query tool:

```bash
grep -rn "\b<SymbolName>\b" --include="*.go" . 2>/dev/null | grep -v "_test.go:"
go doc ./... 2>/dev/null | grep -A2 "<SymbolName>"
```

**Use:**

- A changed exported Go symbol has callers in a different feature package importing it
  directly, bypassing the composition layer `internal/app` is supposed to own → cross-feature
  boundary violation (`docs/backend/README.md` §Feature boundaries), 88.
- A changed symbol has zero callers found and is newly exported but not a deliberate public
  API addition described in the PR body → possible dead/unwired code, 80.
- New circular import between two `internal/` packages (`go build` would already fail on this —
  if the diff somehow still built, treat a near-miss as worth flagging at lower confidence, not
  withheld entirely).

### 3.5f — Confidence Calibration Rule (CRITICAL — applies to all cycles)

> **New-code violations of a rule in `CLAUDE.local.md`, `CONTEXT.md`, or `docs/decisions/*`
> always score ≥ 80, regardless of legacy context.**

If a finding identifies that newly added lines violate an explicit rule in one of those files,
do not lower the score because similar legacy patterns exist elsewhere (e.g. the frontend not
yet using the `frontend/src/features/<name>/` layout `frontend/docs/README.md` describes for
Phase 4 onward — see Cycle 1's note on that doc's own staleness). If the same anti-pattern is
widespread, note it as "this PR adds another instance of a pattern that should eventually be
cleaned up" but keep the finding's score ≥ 80.

Record the full `CODEBASE_CONTEXT` object and pass it to all cycle agents alongside the diff.

---

## Step 4: Worktree Isolation

If not already in a worktree, call `EnterWorktree` once to isolate the PR's code from the
user's working copy for reading. This is the Claude Code harness's own worktree mechanism — a
different thing from Conclave's own `internal/git` worktree-per-task feature, which this skill
is reviewing, not using. All cycle agents share this single worktree for reading; none should
call `EnterWorktree` independently or edit files.

---

## Cycle 1: Canonical Repo Guidance (BLOCKING — runs before Cycles 2–7)

### PR Intent Gate

Before any analysis, write one sentence summarising what this PR does and why. If you cannot
(missing description, no meaningful commit messages, ambiguous scope), **stop and ask the
author to clarify intent** before proceeding. Record as `PR_INTENT`.

### Guidance to Load

Always load:

1. `CLAUDE.local.md` — in full the first time this skill runs in a session; its "Conclave-
   specific additions" section (items 1–6) is the part most likely to be violated by new code.
2. `CONTEXT.md` — for current architectural state and any recently-logged gotcha relevant to
   `CHANGED_FILES`.

Load only when relevant to `CHANGED_FILES`:

| Area touched                                   | Load                                                                        |
| ----------------------------------------------- | ---------------------------------------------------------------------------- |
| Anything under `internal/`                      | `docs/backend/README.md`                                                    |
| Anything under `frontend/`                      | `frontend/docs/README.md` — **but see the staleness note below**            |
| A new/changed branch name, commit, or PR title  | `docs/branch-and-commit-conventions.md`, `.githooks/lib/rules.sh`            |
| A change that could contradict existing design  | `docs/decisions/*.md` — grep titles/content for the changed area            |
| `internal/writeback/*`                          | `internal/writeback/writeback.go`'s own package doc comment (read it fresh) |
| `internal/hitl/*` or orchestration dispatch code | `internal/hitl/hitl.go`'s own doc comment                                   |

**`frontend/docs/README.md` staleness note:** as of this skill's authoring, that doc still
describes "Phase 0 (unmodified Wails template)" and a not-yet-built `frontend/src/features/
<name>/` layout, while the actual tree already has 10 real screens under `frontend/src/screens/`
and a shared `frontend/src/components/` library. Treat the **actual current tree** as
authoritative for "does this PR match the existing convention" — don't flag an existing
`screens/`+`components/` file for not living under `features/`. Do flag, as a MEDIUM doc-only
finding, that the doc itself needs updating to describe what's actually there (CLAUDE.local.md
addition 5) — but only when the PR already touches frontend structure; don't make an unrelated
PR fix a pre-existing doc gap it didn't create.

### Cycle 1 Checklist

**Architecture and correctness:**

- Behavioral regressions; incomplete loading/error/empty states on the frontend; an error
  silently dropped instead of wrapped/logged on the backend (see `internal/cerrors`).
- Feature-driven structure per CLAUDE.local.md addition 1: a backend feature owns its own
  handler/service/repository layers under `internal/<feature>/`; a frontend feature owns its
  own api/service/store/hooks/ui, reached by other code only through an `index.ts` barrel or
  exported Go package API.
- `internal/app` contains **composition only, never feature logic** — this is `docs/backend/
  README.md`'s explicit rule. A handler, business-logic function, or anything beyond Wails
  binding glue landing in `internal/app` is a boundary violation.
- SRP / one-file-one-concern (CLAUDE.local.md addition 2) and the 200–300 line file cap
  (addition 3) — flag a new/changed file that crosses the cap or visibly mixes concerns
  (parsing + validation + persistence, or rendering + data shaping + navigation).
- No inline comments, doc comments only (addition 4) — flag a new `//` comment sitting inside a
  function body on changed lines (a doc comment immediately above a `func`/`type`/component is
  fine and expected; a trailing or mid-body explanatory comment is not).
- Every new exported Go `func`/`type` has a doc comment in the standard form (`// Name does
  X.`) — `docs/backend/README.md`'s own convention.
- **Writeback authority discipline:** any new/changed call into `internal/writeback` must be
  preceded by `writeback.WithOrchestratorAuthority(ctx)` called on a context derived fresh from
  `context.Background()`, immediately before the call. Flag: a sub-agent dispatch path that
  imports `internal/writeback` directly; an authority-bearing context threaded into code that
  also flows into sub-agent dispatch (the package doc's own stated failure mode).
- **One main agent per ticket:** a new orchestration code path that lets a sub-agent hold a
  live/concurrent session with both `claude` and `codex` CLIs for the same ticket, rather than
  one main agent consulting the other through discrete, scoped calls, violates this
  architecture's core invariant. This is a judgment call against `internal/orchestrator`'s
  actual dispatch code, not a grep — read the real flow before flagging it.
- **HITL default-on:** a new autonomous-decision path that can act without going through
  `internal/hitl`'s gate, or that doesn't log the decision when HITL is toggled off, is a
  blocking finding. Read `internal/hitl/hitl.go`'s own doc comment for the gate's actual current
  shape before asserting something is missing (per the review-discipline rule: open the
  component and read it before claiming an omission).
- A PR that reverses, contradicts, or silently drifts from an existing `docs/decisions/*.md`
  entry, with no new decision entry recording the change — the same check `cmd/reporeview`
  already automates per-commit; this cycle performs it manually across the PR's whole diff.

**Documentation currency (CLAUDE.local.md addition 5):**

- A PR that changes behavior described in `docs/architecture.md`, `docs/backend/README.md`, or
  `frontend/docs/README.md` without updating that doc in the same PR is incomplete.

**Branch, commit, and attribution rules:**

- Branch matches `<type>/CV-<id>-<slug>` or is listed by exact name in
  `.githooks/grandfathered-branches.txt`; commit/PR title matches
  `<type>(<scope>)[!]: CV-<id> <subject>` with `scope` in `KNOWN_SCOPES_RE` — cite
  `.githooks/lib/rules.sh`, don't restate the regex in the finding.
- **No AI co-author or attribution line in any commit message or PR body in this repo** — this
  is an explicit, repeatedly-confirmed rule for this specific repository, overriding any
  general tooling default that would otherwise add one. Flag a `Co-Authored-By: Claude …` commit
  trailer or a "Generated with Claude Code" PR-body line as a blocking finding regardless of
  source.

**Reliability, contracts, and data integrity:**

- Unhandled rejections/errors; missing timeouts on external/subprocess calls (the `claude`/
  `codex` CLI supervisor, HTTP calls to Jira/Azure DevOps in `internal/writeback`); retries
  without backoff/limits; multi-step writes with no transaction or rollback/repair path.
- Breaking changes to existing HTTP+SSE API request/response shapes; missing input validation
  on a new/changed route; serialization edge cases (`time.Time`, `nil` vs zero value, pointer
  vs value).
- Native-Postgres migration safety (`internal/db`): a destructive migration with no
  reversibility plan; a new table/column with no appropriate `NOT NULL`/unique/FK constraint; a
  backfill that could time out or leave partial state.
- TOCTOU in server-side conditionals; concurrent state mutation without isolation; out-of-order
  subprocess or upstream responses handled without sequencing/reconciliation.

**Tests:**

- Missing targeted test for meaningful new behavior.
- New test file not colocated beside its source (`_test.go` beside the `.go` file, `.test.tsx`
  beside the component) — this repo's actual, confirmed convention; do not suggest a parallel
  tree.

**Output:** Repo guidance findings with severity labels.

---

## Cycles 2–7: Parallel Concurrent Reviews

After Cycle 1 completes, launch agents for all `ACTIVE_CYCLES` from {2, 3, 4, 5, 6, 7} in
parallel.

### False-Positive Suppression List

**Do not report** findings that match any of these:

- Issues on lines not present in `git diff origin/${BASE_BRANCH}...HEAD` (pre-existing code
  untouched by this PR).
- Issues already caught by `go vet`/`gofmt -l` or the frontend's ESLint/`tsc` (visible output
  from those tools takes precedence over a restated finding here).
- Clearly intentional no-behavior-change refactors (pure renames, file moves).
- `go.sum`/`package-lock.json` churn alone.

**Do NOT suppress a finding on new lines just because the same pattern exists elsewhere in
legacy code.** Apply the 3.5f calibration rule: new-code rule violations score ≥ 80 regardless
of legacy context.

---

### Cycle 2: Security

Focus on this repo's actual threat model: a **local, single-user tool** with no auth on its
loopback-bound API by design (`docs/architecture.md`) — the controls below are what actually
stand in for a conventional auth boundary here. Treat weakening any of them with the same
severity a multi-tenant auth bypass would get; "it's a local tool" is not a reason to downgrade.

- **Writeback single-choke-point enforcement** (see Cycle 1) — this is this repo's actual
  privilege boundary: the only code path allowed to mutate state in an external tracker.
- **Loopback-only binding:** a config or route change that could cause the internal HTTP+SSE
  API to bind `0.0.0.0` instead of loopback, outside the PR's declared intent to build the
  documented later server-hosted mode (`docs/architecture.md`'s own note that this is a
  deliberate future change, not an accident waiting to happen).
- **Secrets handling:** anything touching `frontend/src/screens/Secrets/` or backend
  secret/credential config (`internal/config`, `docs/backend/pkg/config.md`) — check a secret
  isn't logged (grep new `log`/`Printf`/`clog` calls near secret-shaped variable names), isn't
  written into `.conclave-review/` or any other committed path, and any secret field exposed to
  the frontend is write-only/masked, never returned in plaintext by a read endpoint.
- **CLI subprocess invocation safety:** any new/changed call into the `claude`/`codex`
  subprocess supervisor or the `internal/reporeview`-style `CLIReviewer` pattern — confirm
  arguments are passed as a real argument vector (`exec.Command(name, arg1, arg2, ...)`), never
  built as one interpolated string handed to a shell; confirm a bounded timeout exists so a hung
  subprocess can't block indefinitely (the existing `internal/reporeview` 3-minute bound is the
  precedent to match or justify deviating from).
- **HITL bypass** (see Cycle 1) is also a security finding here: it governs whether an
  autonomous action was actually authorized.
- Reliability/data-integrity items that are security-relevant: a retry/rollback gap that could
  cause duplicate external writes (double ticket-status updates via `internal/writeback`) or
  partial state exposing more than intended.

Best-effort dependency scan (skip honestly if the tool isn't available — don't fail the review
over a missing scanner):

```bash
npm audit --audit-level=high --prefix frontend 2>/dev/null | head -40
govulncheck ./... 2>/dev/null | head -40
```

Report only new issues introduced by this PR's dependency changes.

**Finding format for Cycle 2:** where a CWE/OWASP class genuinely applies, cite it
(`CWE-77`, `OWASP A03:2021`). Don't fabricate a CVSS score for a purely architectural/in-process
control like the writeback or HITL checks above — those aren't CVE-shaped vulnerabilities; write
`Architectural control, not a scored CVE` instead of guessing a number.

---

### Cycle 3: Code Quality and Decomposition

- File size and decomposition against the 200–300 line cap (CLAUDE.local.md addition 3) — this
  cycle's job is spotting it structurally across a whole changed file, not just in the new
  lines Cycle 1 already checked.
- Spaghetti conditionals and branching complexity; missed simplifications.
- Single source of truth: one value read from two different places that should be one
  (`CONTEXT.md`/`docs/decisions` state, or a store value duplicated into component state with
  no reactive reason — CLAUDE.local.md Part B rule 31).

**Use `CODEBASE_CONTEXT`:**

- A function/handler body longer than ~40 lines mixing validation + mutation + error handling
  → flag each distinct responsibility as an extraction candidate, 85.
- Logic repeated across 2+ functions in the same file → extraction, 88.
- Logic repeated across 2+ files (`PATTERN_MATCHES`) → shared extraction, 88, name the files.

---

### Cycle 4: Composition Patterns (frontend)

Apply CLAUDE.local.md Part B directly — this repo has no external composition-pattern skill to
defer to, the rulebook already is the source of truth:

- Boolean-prop proliferation where a variant/compound-component would read more clearly.
- **No prop drilling past one level** (Part B rule 12, strict): a prop whose type matches a
  value in `AVAILABLE_CONTEXTS` should be read from context instead. Score 85 one layer deep, 90
  at two or more; name the context and field.
- Barrel discipline (Part B rules 9, 20): single-domain barrels, no re-exporting a library
  symbol through a feature's own barrel.
- Two or more sibling components accepting the same prop set → candidate for a shared
  context/compound component.
- A callback prop named with a `handle` prefix (event props use `on`, internal handlers use
  `handle` — Part B naming convention) on new lines.

---

### Cycle 5: React Best Practices

As of this skill's authoring, `frontend/package.json` has **no data-fetching/polling library**
(`react`/`react-dom` are the only runtime dependencies) and **no router**. Don't flag a
hand-rolled `setInterval`/polling call as "should use a library instead" — there isn't one to
use yet. Flag it only if the PR introduces real duplicated polling/cancellation logic across
multiple call sites that should share one hook (CLAUDE.local.md Part A rule 12's actual test:
hand-rolled replacement with no de-duping/cancellation, not merely "no library used").

- Re-render optimization: derived state vs. stored state, memoization only where it earns its
  keep (Part B rule 26); stale-closure/TOCTOU bugs in state updaters (rule 27); cache-key
  completeness if/when a cache is introduced (rule 28); O(n²) per-render lookups (rule 29).
- Rules of Hooks: hooks called unconditionally every render (rule 30).
- Don't duplicate in state what's a free synchronous read (rule 31).
- Bundle size: barrel imports pulling in more than needed; whole-library imports where a
  subpath import would do.
- Effect cleanup; missing cancellation on an in-flight request when the component unmounts or
  re-triggers.
- Rendering performance: expensive work inside render without memoization; static hoisting
  opportunities.

---

### Cycle 6: Web Design and Accessibility

Storybook's `@storybook/addon-a11y` is already installed — for a new/changed component with a
story, running its accessibility checks in Storybook is a real, available verification step;
suggest it concretely rather than only describing the abstract concern.

- Accessibility: labels, ARIA, keyboard navigation, semantic HTML, focus-visible states.
- Forms: autocomplete, labels, input type, paste handling, validation messaging.
- Animation: `prefers-reduced-motion`, transform/opacity-only animation.
- Typography: ellipsis/truncation, text wrapping, long-text handling.
- Empty states and content handling for lists/tables (Tickets board, Planning, Run detail, etc).
- Images: dimensions, lazy loading, alt text.
- Dark mode/theming (`frontend/src/theme/` exists — check a new component actually reads theme
  tokens rather than hard-coding a color).
- **Fixed-window layout, not a public responsive site:** Conclave's frontend runs inside one
  native Wails window, not a multi-device public site — there is no tablet/phone breakpoint
  concern, and the absence of `sm:`/`md:`/`lg:`-style breakpoint handling is not itself a defect
  (there's no such utility-class system in this codebase; styling is plain per-component CSS).
  What still matters: a fixed-pixel layout that visibly breaks when the user resizes the native
  window to a reasonable minimum width is a real bug — check that, not breakpoint coverage.
- **No router yet** (confirmed via `package.json`) — don't flag missing deep-linking/URL-state
  behavior as an omission; there is no URL-addressable navigation model to be missing from yet.

---

### Cycle 7: Git History and Blame Awareness

Runs in parallel with Cycles 2–6. Reads git context only, no guidance files.

```bash
git diff origin/${BASE_BRANCH}...HEAD -- <file> | head -200
git log --oneline --follow -10 -- <file>
```

For each changed hunk, note:

- Original author and recency of the surrounding code.
- Whether the same file recurred in recent PRs with the same kind of finding.
- Whether changed lines sit in a historically volatile (high-churn) section.

Report context-dependent bugs that only make sense given history (e.g. a change that
re-introduces something a `docs/decisions/*.md` entry deliberately reversed — decision 0015's
embedded-Postgres reversal is exactly this repo's own precedent for the failure mode to watch
for).

---

## Step 5: Confidence Scoring and Finding Filtration

| Score | Meaning                                                                                      |
| ----- | ----------------------------------------------------------------------------------------------|
| 0     | False positive — matches suppression list, pre-existing, already tool-caught                  |
| 25    | Might be real but unverifiable from the diff alone                                             |
| 50    | Verified real but a low-impact nitpick                                                          |
| 75    | Verified, high-impact OR directly violates a `CLAUDE.local.md`/`CONTEXT.md`/decision rule — diff-visible evidence only |
| 85    | Verified with codebase context (`CODEBASE_CONTEXT` confirms cross-file evidence)                |
| 100   | Confirmed, frequent, or direct security/correctness consequence                                 |

**Calibration:**

1. New-code rule violations start at 80, not 75.
2. Cross-file evidence confirmed by `CODEBASE_CONTEXT` adds +10, capped at 100.
3. Ambiguous without codebase evidence caps at 70 (filtered out). No speculative findings.
4. Deterministic security/correctness findings start at 90.

**Filter rule:** drop everything below 80 before consolidation.

---

## Step 6: Cross-Cycle Deduplication and Severity Elevation

Among findings ≥ 80:

1. Group findings describing the same underlying issue across cycles.
2. Elevate: 4+ cycles → CRITICAL; 3 cycles → HIGH; 2 cycles → escalate one level; 1 cycle →
   keep original severity.
3. Retain the union of cycle attributions and the most concrete fix.
4. Never suppress a surviving finding.

---

## Step 7: Re-eligibility Check

```bash
gh pr view --json state,isDraft 2>/dev/null
```

If the PR closed or became a draft since Step 1, abort posting and report the state change.

---

## Step 8: Output

### Questions for Author

Collect genuine, diff-unresolvable ambiguity before findings:

```md
## Questions for Author

- [file:line] Why does X use approach Y rather than Z? Affects whether finding #N applies.
```

### Comment Format (one issue per comment)

```md
**Severity: [CRITICAL | HIGH | MEDIUM | LOW]**
Cycles: [list]
Confidence: [score]/100

What is wrong:
[specific problem]

Why this is wrong:
[behavioral impact, risk, or repo-rule reference]

Suggested fix:
[concrete scoped change]

AI agent prompt:

> In `[file path]`, [one sentence describing what to change and why]. [Any constraints.]
```

For Cycle 2 findings, also include a `CWE/OWASP: ...` line where genuinely applicable, or
`Architectural control, not a scored CVE` where not.

### Severity Level Definitions

- **CRITICAL**: correctness bugs, security vulnerabilities, data-loss risks, writeback/HITL
  bypasses, or regressions that break functionality.
- **HIGH**: architecture-boundary violations (feature-layer or `internal/app` composition-only
  rule), missing tests for meaningful behavior, type-safety issues.
- **MEDIUM**: rulebook violations (file-size cap, SRP, naming, doc-comment rule), duplication,
  maintainability.
- **LOW**: typos, minor readability, non-blocking stylistic notes.

### Consolidation Summary Comment Format

```md
## Review Summary (Multi-Cycle Analysis)

**PR Intent:** [PR_INTENT]

**At a glance**

- 🔴 Blocking (CRITICAL / HIGH): [N]
- 🟡 Non-blocking (MEDIUM / LOW): [N]
- ❓ Questions for author: [N] | none
- 📊 Filtered (confidence < 80): [N] dropped
- 🧭 Codebase Context Enrichment: [ACTIVE | SKIPPED (--fast)]
- 📋 Policy: advisory review — posts inline comments and may Request Changes, but never submits
  a binding approval.

**Findings by severity**

- 🔴 CRITICAL — [N] — Cycles [..]
- 🟠 HIGH — [N] — Cycles [..]
- 🟡 MEDIUM — [N] — Cycles [..]
- 🔵 LOW — [N] — Cycles [..]

**Review Cycle Status:**

- Cycle 1: Canonical Repo Guidance [EXECUTED | SKIPPED]
- Cycle 2: Security [EXECUTED | SKIPPED]
- Cycle 3: Code Quality and Decomposition [EXECUTED | SKIPPED]
- Cycle 4: Composition Patterns [EXECUTED | SKIPPED]
- Cycle 5: React Best Practices [EXECUTED | SKIPPED]
- Cycle 6: Web Design and Accessibility [EXECUTED | SKIPPED]
- Cycle 7: Git History and Blame Awareness [EXECUTED | SKIPPED]
```

**Final output line (required):**

```
Verdict: Approve | Request Changes | Comment
```

- **Request Changes** if any CRITICAL or HIGH finding survives.
- **Comment** if only MEDIUM/LOW findings survive, or only questions were raised.
- **Approve** if nothing survives and no questions remain.

---

## GitHub Posting (gh mode only)

- `gh pr review` for inline comments, one per finding, on the exact changed line.
- A summary review comment for the consolidation table and verdict.
- Submit as **Request Changes** when any CRITICAL/HIGH finding survives, otherwise **Comment** —
  never a binding Approve (advisory-only policy). The textual `Verdict:` line still reports per
  Step 8's rules.

---

## Re-Review Mode

Entered when `$ARGUMENTS` contains `--re-review`. Triages existing review threads (resolve,
dispute, counter-question), then runs a focused review on commits added since the last review.
Steps 0, 1, 3, 4 run normally first; Step 1's "already reviewed" skip does not apply here.

### Phase RR-A: Fetch and Classify All Review Threads

```bash
gh api graphql -f query='
{
  repository(owner: "OWNER", name: "REPO") {
    pullRequest(number: NUMBER) {
      author { login }
      reviewThreads(first: 100) {
        nodes {
          id isResolved isOutdated
          comments(first: 20) {
            nodes { id databaseId body author { login } path line startLine createdAt url }
          }
        }
      }
    }
  }
}'
```

Record `PR_AUTHOR`. Fetch the last review's timestamp:

```bash
gh api repos/{owner}/{repo}/pulls/{number}/reviews --paginate \
  | jq -r 'sort_by(.submitted_at) | last | .submitted_at'
```

Record `LAST_REVIEW_AT`, then:

```bash
git log --oneline --since="LAST_REVIEW_AT" origin/${BASE_BRANCH}..HEAD
```

Record `NEW_COMMITS` (empty → skip Phase RR-D).

#### Thread Classification

| State                   | Condition                                                           |
| ------------------------ | ---------------------------------------------------------------------|
| `RESOLVED_VERIFY`       | `isResolved: true`, not `isOutdated` — verify the fix was real       |
| `UNRESOLVED_NO_REPLY`   | `isResolved: false`, no author reply                                 |
| `UNRESOLVED_WITH_REPLY` | `isResolved: false`, author replied at least once                    |
| `OUTDATED`              | `isOutdated: true`                                                   |

### Phase RR-B: Parallel Thread Evaluation

Spawn one agent per `RESOLVED_VERIFY`/`UNRESOLVED_WITH_REPLY` thread. Each receives: thread id,
state, original + reply bodies, file/line, current code at that path (±30 lines), the diff hunk
for that file, and the relevant guidance file (`CLAUDE.local.md`, `docs/backend/README.md` or
`frontend/docs/README.md`, or the specific `docs/decisions/*.md` entry).

#### `RESOLVED_VERIFY` task

Read the code and diff; determine whether the current code substantively addresses the
original concern (strict bar — the change must target the issue, not be incidental). Output
`LEGITIMATELY_RESOLVED` or `FALSELY_RESOLVED` (cite the gap).

#### `UNRESOLVED_WITH_REPLY` task

Read the author's latest reply and current code; evaluate whether the technical claim holds,
whether it conflicts with `CLAUDE.local.md`/the relevant doc, and whether it's a genuine,
disclosed trade-off or an avoidance. Output `COUNTER_VALID`, `COUNTER_INVALID`, or
`COUNTER_PARTIAL` with evidence.

#### Agent output

```json
{
  "thread_id": "RT_...",
  "original_comment_id": 12345,
  "state": "RESOLVED_VERIFY | UNRESOLVED_WITH_REPLY",
  "verdict": "LEGITIMATELY_RESOLVED | FALSELY_RESOLVED | COUNTER_VALID | COUNTER_INVALID | COUNTER_PARTIAL",
  "evidence": "one sentence citing specific code or rule evidence",
  "action": "keep_resolved | unresolve_and_comment | resolve_with_ack | add_counter_question | add_partial_question",
  "comment_body": "exact text to post, or null"
}
```

### Phase RR-C: Apply Actions

Every threaded reply posts via:

```bash
gh api repos/{owner}/{repo}/pulls/{number}/comments \
  --method POST --field body="COMMENT_BODY" --field in_reply_to=ORIGINAL_COMMENT_ID
```

- **`LEGITIMATELY_RESOLVED`** → no action, log it.
- **`FALSELY_RESOLVED`** → unresolve via GraphQL `unresolveReviewThread`, then reply:
  `**Still unaddressed.** [evidence]. The original concern ([restatement]) has not been fixed. Please address it or explain the trade-off.`
- **`COUNTER_VALID`** → resolve via GraphQL `resolveReviewThread`; optionally reply first:
  `Agreed — [acknowledgement]. Resolving.`
- **`COUNTER_INVALID`** → reply, leave unresolved:
  `**Original concern still stands.** [evidence]. [flaw in counter-argument]. [follow-up question].`
- **`COUNTER_PARTIAL`** → reply, leave unresolved:
  `[acknowledge valid part]. The remaining concern is: [narrow restatement]. [question or fix].`
- **`UNRESOLVED_NO_REPLY`** → nudge only if `NEW_COMMITS` is non-empty and the thread predates
  the oldest new commit: `New commits were pushed since this comment. Has this been addressed?`
- **`OUTDATED`** → no action; note in the summary as "outdated — no action".

### Phase RR-D: Focused Re-Review on New Commits

Skip if `NEW_COMMITS` is empty.

```bash
REVIEW_BASE=$(git log --oneline --since="${LAST_REVIEW_AT}" origin/${BASE_BRANCH}..HEAD | tail -1 | cut -d' ' -f1)
git diff ${REVIEW_BASE}^..HEAD --name-only
git diff ${REVIEW_BASE}^..HEAD --stat
```

Record `NEW_CHANGED_FILES`, `NEW_DIFF_STAT`. Re-run Step 3.5 scoped to these files unless
`--fast`.

- **Cycle 1, 3, 7** — always run, scoped to `NEW_CHANGED_FILES`.
- **Cycle 2** — always runs; re-run the dependency scan only if `package.json`/`go.sum` changed.
- **Cycle 4, 5, 6** — only if `NEW_CHANGED_FILES` touches `frontend/`.

Cross-reference new findings against already-posted `file:line` comments
(`gh api repos/{owner}/{repo}/pulls/{number}/comments`); suppress exact duplicates only. Apply
the same Step 5–6 scoring/dedup.

### Phase RR-E: Output

```md
## Re-Review: Comment Resolution Summary

Reviewed [N] threads. Last review: [LAST_REVIEW_AT].

| # | File | Original concern | Verdict | Action taken |
|---|------|-------------------|---------|----------------|
| 1 | path:line | [brief] | ✅ Legitimately resolved | None |
| 2 | path:line | [brief] | ❌ Falsely resolved | Unresolved + comment |
```

Followed by, if `NEW_COMMITS` was non-empty, the normal consolidation table + `Verdict:` line;
otherwise:

```md
## Re-Review: No New Commits Since Last Review

No new commits since [LAST_REVIEW_AT]. Only comment triage was performed.

Verdict: [Request Changes if any FALSELY_RESOLVED/COUNTER_INVALID; Comment if nudges/partial
follow-ups were posted; Approve if all threads are legitimately resolved]
```
