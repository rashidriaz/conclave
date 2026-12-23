# Conclave build progress

Task-level tracker. For the "why" behind any decision here, read
[CONTEXT.md](CONTEXT.md) first — this file is deliberately just status, not
rationale. Update both on every meaningful step; any session can resume from
these two files alone, without reading chat history.

## Task tracking: Notion, not GitHub Issues (as of CV-18)

Tickets live in the Notion "Conclave" project's Tickets database, id
`CV-<n>`. PRs #21-#31 predate the switch and keep their GitHub-issue
branch names (grandfathered — see CONTEXT.md "Task tracking switched to
Notion"). Every ticket from CV-18 on is created in Notion, not GitHub.

| CV-id | Title | GH issue/PR | Status |
|-------|-------|--------------|--------|
| CV-1 | Branch protection rulesets | #1 / PR #30 | In Review |
| CV-2 | PROGRESS.md and CONTEXT.md | — / PR #31 | In Review |
| CV-3 | DB foundation | #2 / PR #22 | In Review |
| CV-4 | Decision 0008: pgvector gate blocker | #2 / PR #23 | In Review |
| CV-5 | Decision 0009: pgvector bundle verification | #2 / PR #24 | In Review |
| CV-6 | Decision 0010: pgvector further research | #2 / PR #25 | In Review |
| CV-7 | Decision 0011: pgvector CI build | #2 / PR #26 | In Review |
| CV-8 | Subprocess supervisor core | #3 / PR #27 | In Review |
| CV-9 | HTTP+SSE API | #4 / PR #28 | In Review |
| CV-10 | Frontend rebuild (component library first) | #5 / — | In Progress |
| CV-11 | Git worktree integration | #6 / PR #29 | In Review |
| CV-12 | Phase 6: context assembly + RAG | #7 / PR #37 | In Review |
| CV-13 | Phase 7: HITL, review council, write-back rule | #8 / PR #39 | In Review |
| CV-14 | Phase 8: installer & CLI provisioning | #9 / PR #40 | In Review |
| CV-15 | Phase 9: project/ticket lifecycle & archiving | #10 / PR #41 | In Review |
| CV-16 | Phase 10: observability dashboard v1 baseline | #11 / PR #43 | In Review |
| CV-17 | Pre-commit/pre-push hooks + conventions | #20 / PR #21 | Done (merged) |
| CV-18 | Switch ticket tracking to Notion | — | In Progress |
| CV-19 | Periodic base-branch sync job | — / PR #29 | Done (already covered by PR #29's `internal/git/sync.go`) |
| CV-36 | Root README.md and CHANGELOG.md | — / PR #44 | In Review |

## Backend phases (stacked PR chain, open, awaiting review)

Review/merge top to bottom; GitHub auto-retargets the next PR to `develop`
once you delete a merged branch (see CONTEXT.md "PR stacking").

**Stack-ancestry warning (2026-12-22):** the PR `base` fields below are a
*review-order* stack, not all a real git-ancestry stack — see CONTEXT.md
"Stack ancestry does not match PR base chain". `feat/6-git-worktree` (and
`feat/CV-12-context-assembly-rag`, branched from its tip) does **not**
actually contain `feat/3-subprocess-core`'s or `feat/4-http-sse-api`'s
commits, despite PR #29's base chain implying otherwise. Don't assume
`internal/orchestrator` or `internal/api` exist on a branch just because
its PR is stacked after #27/#28 in this table.

| # | Branch | Status |
|---|--------|--------|
| #23 | `docs/2-pgvector-gate-blocker` | open |
| #24 | `docs/2-pgvector-bundle-verification` | open |
| #25 | `docs/2-pgvector-further-research` | open |
| #26 | `docs/2-pgvector-ci-build-decision` | open |
| #22 | `feat/2-db-foundation` | open |
| #27 | `feat/3-subprocess-core` | open |
| #28 | `feat/4-http-sse-api` | open |
| #29 | `feat/6-git-worktree` | open |
| CV-12 | `feat/CV-12-context-assembly-rag` | open (PR #37, branched from #29's tip) |
| CV-13 | `feat/CV-13-hitl-review-writeback` | open (PR #39, branched from CV-12's tip) |
| CV-14 | `feat/CV-14-cli-provisioning` | open (PR #40, branched from CV-13's tip) |
| CV-15 | `feat/CV-15-project-ticket-lifecycle` | open (PR #41, branched from CV-14's tip) |
| CV-16 | `feat/CV-16-observability-dashboard` | open (PR #43, branched from CV-15's tip) |
| CV-36 | `docs/CV-36-readme-changelog` | open (PR #44, branched from CV-16's tip) |
| #30 | `docs/1-branch-protection-rulesets` | open (not applied — GitHub Pro/public still blocked, CV-1) |
| #31 | `docs/1-progress-and-context-files` | open |
| CV-18 | `chore/CV-18-notion-ticket-tracking` | open |
| CV-10 | `feat/CV-10-frontend-scaffold` | open (PR #33, stacked on CV-18) |
| #21 | `chore/20-pre-commit-pre-push-hooks` | merged |

Not wired up yet (flagged in their own PRs): `internal/git` and the SSE
publish side of `internal/api` aren't called from anywhere, and now
neither is `internal/retrieval` (CV-12) — all three need a "this run
belongs to this ticket/project/repo" concept that doesn't exist yet on
any branch that actually has both the orchestrator and this code.

Known gap, not yet fixed (flagged in PR #37, applies to every
pgvector-dependent test since Phase 1): `.github/workflows/pgvector-build.yml`
only builds and uploads the pgvector artifact — no CI job downloads it,
sets `CONCLAVE_PGVECTOR_DIR`, and runs `go test`. Every pgvector-backed
test (Phase 1's round-trip test, CV-12's graph/rank/budget/retention
tests) has only ever run locally with that env var set, or not at all in
CI.

## Frontend (Issue #5) — new build order as of 2026-12-22

Blocked on design exports: only `Main.dc.html` ("Ticket Board") exists in
`D:\conclave\design\project\`; 9 of ~10 screens the issue calls for have no
export. Proceeding anyway, generic-components-first — see CONTEXT.md
"Frontend build order" for why and for the exact rule set (tests+Storybook
per component, theme, screenshots in PR body, no big PR).

**PR convention changed overnight (see `docs/decisions/`)**: one PR per Notion
CV-<id>, not one PR per component/step. The old per-step PRs below (#33-#67)
were closed and replaced by 7 consolidated PRs (#73-#79), same content,
branches reused. Table collapsed to match.

| Step | What | PR | Status |
|------|------|----|--------|
| F1 | CV-10: tooling (ESLint/Prettier/Vitest/Storybook), theme tokens, Button, Input | PR #73 | open |
| F2 | CV-24: Core form components (Checkbox, Textarea, RadioGroup, Select, Search) | PR #74 | open — **complete** |
| F3 | CV-25: Feedback components (Badge, Alert, Tooltip, Toast, Modal) | PR #75 | open — **complete** |
| F4 | CV-26: Data-display components (Avatar, Spinner/ProgressBar, Card, Tabs, EmptyState, FilterPills, Pagination, AgentChip, Table/TableRow, SidebarNav) | PR #76 | open — **complete** |
| F5 | Screen: Sidebar + Tickets / Main (CV-27) | PR #77 | open |
| F6 | Screen: Planning (CV-28) | PR #78 | open |
| F7 | Screen: Document Graph (CV-29) | PR #79 | open |
| F8 | Screen: Orchestration (CV-30) | PR #84 | open |
| F9 | Screens: Run Detail + Sub-task Detail (CV-31) | PR #94 | open |
| F10 | Screen: Roles (CV-32) | PR #97 | open |
| F11 | Screen: Secrets (CV-33) | PR #98 | open |
| F12 | Screen: Settings (CV-34) | PR #99 | open |
| F13 | Screens: PR Reviews + PR Detail (CV-35) | PR #100 | open — **all screen-porting (CV-27-35) complete** |
| F14 | Wire all 9 ported screens into real app navigation (CV-48) | PR #102 | open |

Stack order: #73 (CV-10) -> #74 (CV-24) -> #75 (CV-25) -> #76 (CV-26) -> #77
(CV-27) -> #78 (CV-28) -> #79 (CV-29), each based on the previous. Going
forward, one PR per ticket (a ticket needing both docs and implementation
gets two PRs sharing that CV-<id>).
(Layout and pages are no longer separate phases: `AppShell` landed with F5/CV-27,
and each screen-porting ticket F5+ delivers its own screen/page directly.)

Update this table's Status column as each step's PR opens
(`open`/`in review`/`merged`) — don't wait for a full write-up, one word is
enough; the PR itself carries the detail.
