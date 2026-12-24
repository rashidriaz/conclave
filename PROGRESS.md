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
| CV-1 | Branch protection rulesets | #1 / PR #82 | In Review |
| CV-2 | PROGRESS.md and CONTEXT.md | — / PR #83 | In Review |
| CV-3 | DB foundation | #2 / PR #89 | In Review |
| CV-4 | Decision 0008: pgvector gate blocker | #2 / PR #85 | In Review |
| CV-5 | Decision 0009: pgvector bundle verification | #2 / PR #86 | In Review |
| CV-6 | Decision 0010: pgvector further research | #2 / PR #87 | In Review |
| CV-7 | Decision 0011: pgvector CI build | #2 / PR #88 | In Review |
| CV-8 | Subprocess supervisor core | #3 / PR #90 | In Review |
| CV-9 | HTTP+SSE API | #4 / PR #91 | In Review |
| CV-10 | Frontend rebuild (component library first) | #5 / — | In Progress |
| CV-11 | Git worktree integration | #6 / PR #92 | In Review |
| CV-12 | Phase 6: context assembly + RAG | #7 / PR #37 | In Review |
| CV-13 | Phase 7: HITL, review council, write-back rule | #8 / PR #39 | In Review |
| CV-14 | Phase 8: installer & CLI provisioning | #9 / PR #40 | In Review |
| CV-15 | Phase 9: project/ticket lifecycle & archiving | #10 / PR #41 | In Review |
| CV-16 | Phase 10: observability dashboard v1 baseline | #11 / PR #43 | In Review |
| CV-17 | Pre-commit/pre-push hooks + conventions | #20 / PR #21 | Done (merged) |
| CV-18 | Switch ticket tracking to Notion | — | In Progress |
| CV-19 | Periodic base-branch sync job | — / PR #29 | Done (already covered by PR #29's `internal/git/sync.go`) |
| CV-36 | Root README.md and CHANGELOG.md | — / PR #44 | In Review |
| CV-37 | Native Postgres required dependency (decision 0015, supersedes 0004/0008-0011) | — / PR #68 | In Review |
| CV-38 | Typed configuration (YAML + env override) | — / PR #69 | In Review |
| CV-39 | Structured logging (log/slog wrapper) | — / PR #70 | In Review |
| CV-40 | Business error mapping (cerrors package) | — / PR #71 | In Review |
| CV-41 | Middleware stack (recovery, correlation ID, request logging) | — / PR #72 | In Review |
| CV-42 | Observability infra (Grafana + Loki + Prometheus, decision 0016) | — / PR #80 | In Review |
| CV-44 | Backend PR/ticket consolidation (decision 0017) | — / PR #93 | In Review |
| CV-45 | Backend documentation restructure (docs/backend/, docs/observability/) | — / PR #95 | In Review |
| CV-46 | Repo-review RAG skill plan (decision 0018, proposed - pending review) | — / PR #96 | In Review |
| CV-50 | Local integration check (decision 0019) - backend+frontend merge builds and boots clean | — / PR #101 | In Review |
| CV-51 | Root Makefile (decision 0020) - test/build/run/lint/storybook/docker/migrate targets | — / PR #103 | In Review |
| CV-49 | Decision-number collision (backend 0008/0009 vs frontend's new 0008/0009) | — | Backlog (flagged for frontend session) |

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

**Renamed under the CV-id PR convention (decision 0017, 2026-12-23):** the ten rows below were
PRs #22-#31 on the old `<type>/<issue>-<slug>` naming; each was closed and recreated at the same
commit with a `CV-<id>`-named branch/PR, per the user-directed PR consolidation.

| # | Branch | Status |
|---|--------|--------|
| CV-4 | `docs/CV-4-pgvector-gate-blocker` | open (PR #85, was #23) |
| CV-5 | `docs/CV-5-pgvector-bundle-verification` | open (PR #86, was #24) |
| CV-6 | `docs/CV-6-pgvector-further-research` | open (PR #87, was #25) |
| CV-7 | `docs/CV-7-pgvector-ci-build-decision` | open (PR #88, was #26) |
| CV-3 | `feat/CV-3-db-foundation` | open (PR #89, was #22) |
| CV-8 | `feat/CV-8-subprocess-core` | open (PR #90, was #27) |
| CV-9 | `feat/CV-9-http-sse-api` | open (PR #91, was #28) |
| CV-11 | `feat/CV-11-git-worktree` | open (PR #92, was #29) |
| CV-12 | `feat/CV-12-context-assembly-rag` | open (PR #37, branched from CV-11's old name `feat/6-git-worktree`'s tip) |
| CV-13 | `feat/CV-13-hitl-review-writeback` | open (PR #39, branched from CV-12's tip) |
| CV-14 | `feat/CV-14-cli-provisioning` | open (PR #40, branched from CV-13's tip) |
| CV-15 | `feat/CV-15-project-ticket-lifecycle` | open (PR #41, branched from CV-14's tip) |
| CV-16 | `feat/CV-16-observability-dashboard` | open (PR #43, branched from CV-15's tip) |
| CV-36 | `docs/CV-36-readme-changelog` | open (PR #44, branched from CV-16's tip) |
| CV-37 | `feat/CV-37-native-postgres` | open (PR #68, branched from CV-36's tip; replaces embedded Postgres, see decision 0015) |
| CV-38 | `feat/CV-38-typed-config` | open (PR #69, branched from CV-37's tip) |
| CV-39 | `feat/CV-39-structured-logging` | open (PR #70, branched from CV-38's tip) |
| CV-40 | `feat/CV-40-cerrors` | open (PR #71, branched from CV-39's tip) |
| CV-41 | `feat/CV-41-middleware-stack` | open (PR #72, branched from CV-40's tip) |
| CV-42 | `feat/CV-42-observability-infra` | open (PR #80, branched from CV-41's tip) |
| CV-44 | `docs/CV-44-pr-consolidation` | open (PR #93, branched from CV-42's tip) |
| CV-45 | `docs/CV-45-backend-docs-restructure` | open (PR #95, branched from CV-44's tip) |
| CV-46 | `docs/CV-46-repo-review-rag-plan` | open (PR #96, branched from CV-45's tip; plan only) |
| CV-50 | `chore/CV-50-local-integration-check` | open (PR #101, branched from CV-46's tip) |
| CV-51 | `chore/CV-51-makefile` | open (PR #103, branched from CV-50's tip) |
| CV-1 | `docs/CV-1-branch-protection-rulesets` | open (PR #82, was #30; not applied — GitHub Pro/public still blocked) |
| CV-2 | `docs/CV-2-progress-and-context-files` | open (PR #83, was #31) |
| CV-18 | `chore/CV-18-notion-ticket-tracking` | open |
| CV-10 | `feat/CV-10-frontend-scaffold` | open (PR #33, stacked on CV-18) |
| #21 | `chore/20-pre-commit-pre-push-hooks` | merged |

Not wired up yet (flagged in their own PRs): `internal/git` and the SSE
publish side of `internal/api` aren't called from anywhere, and now
neither is `internal/retrieval` (CV-12) — all three need a "this run
belongs to this ticket/project/repo" concept that doesn't exist yet on
any branch that actually has both the orchestrator and this code.

**Superseded (CV-37, 2026-12-23):** the gap above about
`pgvector-build.yml` no longer applies — decision 0015 reverses embedded
Postgres entirely (see CONTEXT.md). Conclave now requires a native
Postgres 17+ with `pgvector` installed; there is no CI-built extension to
ship. DB-backed tests connect via `CONCLAVE_TEST_DATABASE_URL`
(`internal/db.TestPool`), skipping without it. The equivalent open gap now
is: no CI job yet provisions a native Postgres+pgvector service and sets
that env var, so these tests still only run locally.

## Frontend (Issue #5) — new build order as of 2026-12-22

Blocked on design exports: only `Main.dc.html` ("Ticket Board") exists in
`D:\conclave\design\project\`; 9 of ~10 screens the issue calls for have no
export. Proceeding anyway, generic-components-first — see CONTEXT.md
"Frontend build order" for why and for the exact rule set (tests+Storybook
per component, theme, screenshots in PR body, no big PR).

| Step | What | PR | Status |
|------|------|----|--------|
| F1 | Scaffold `frontend/`: Vite+React+TS, ESLint (strict), Prettier | PR #33 | open — adds tooling on top of Phase 0's existing Wails-generated `frontend/` app, does not replace it |
| F2 | Vitest + React Testing Library + Storybook (a11y + docs addons) | PR #33, #34 | open |
| F3 | Centralized theme tokens, light/dark/system modes | PR #35 | open |
| F4 | Component: Button (tests + stories + screenshot) | PR #36 | open |
| F5 | Component: Input (tests + stories + screenshot) | PR #38 | open |
| F6 | Component: Checkbox (CV-24) | PR #45 | open |
| F7 | Component: Textarea (CV-24) | PR #46 | open |
| F8 | Component: RadioGroup (CV-24) | PR #47 | open |
| F9 | Component: Select (CV-24) | PR #48 | open |
| F10 | Component: Search (CV-24) | PR #49 | open — **CV-24 complete** |
| F11 | Component: Badge (CV-25) | PR #50 | open |
| F12 | Component: Alert (CV-25) | PR #51 | open |
| F13 | Component: Tooltip (CV-25) | PR #52 | open |
| F14 | Component: Toast (CV-25) | PR #53 | open |
| F15 | Component: Modal (CV-25) | PR #54 | open — **CV-25 complete** |
| F16 | Component: Avatar (CV-26) | PR #55 | open |
| F17 | Components: Spinner + ProgressBar (CV-26) | PR #56 | open |
| F18 | Component: Card (CV-26) | PR #57 | open |
| F19 | Component: Tabs (CV-26) | PR #58 | open |
| F20 | Component: EmptyState (CV-26) | PR #59 | open |
| F21 | Component: FilterPills (CV-26) | PR #60 | open |
| F22 | Component: Pagination (CV-26) | PR #61 | open |
| F23 | Component: AgentChip (CV-26) | PR #62 | open |
| F24 | Component: Table/TableRow (CV-26) | PR #63 | open |
| F25 | Component: SidebarNav (CV-26) | PR #64 | open |
| F26 | Screen: Sidebar + Tickets / Main (CV-27) | PR #65 | open |
| F27 | Screen: Planning (CV-28) | PR #66 | open |
| F28+ | Remaining screen-porting tickets (CV-29 through CV-35) | — | not started |

Stack order: #33 (scaffold) -> #34 (Storybook) -> #35 (theme) -> #36
(Button) -> #38 (Input), each based on the previous. Per-PR granularity:
one component (occasionally two) per PR, never a batch. Next component
not yet chosen - see CONTEXT.md "Component list" for the candidate set.
| L1+ | Layout components (AppShell, PageHeader, Grid/Stack) | — | not started |
| P1+ | Pages — not started until all of F/L land | — | not started |

Update this table's Status column as each step's PR opens
(`open`/`in review`/`merged`) — don't wait for a full write-up, one word is
enough; the PR itself carries the detail.
