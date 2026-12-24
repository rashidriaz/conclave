# Changelog

One entry per landed PR, newest first within each section, tagged `CV-<id>` (or the pre-Notion
`#<issue>` for PRs #12-#32, grandfathered per CONTEXT.md). Status is as of this entry; check
PROGRESS.md for what's actually merged vs. still open. See CONTEXT.md for the "why" behind any
of these.

Ownership split (CONTEXT.md "README.md / CHANGELOG.md ownership"): the backend session appends
its own entries below; the frontend session appends its own in the Frontend section. Neither
rewrites the other's entries.

## Backend

- CV-51 — root Makefile (see [decision 0020](docs/decisions/0020-root-makefile.md)): one entry
  point for test/test-e2e/run-desktop/run-web/run-native/docker-up/docker-down/migrate/
  storybook/lint/build, `help` as the default target. New `cmd/migrate` CLI.
  `test-e2e`/`run-web`/`run-native` stubbed (TODO, non-zero exit) since nothing exists yet for
  them to run against. Caught and fixed two real bugs while testing it: `build-frontend` failing
  on a fresh checkout (missing Wails JS bindings) and `help`'s regex silently dropping
  `test-e2e` from its listing.
- CV-50 — local integration check (see [decision 0019](docs/decisions/0019-local-integration-check-result.md)):
  merged the frontend tip (PR #100) and backend tip (PR #96) in a scratch worktree, never
  pushed. Clean merge; Go build/vet/test, frontend build/test, and a real Wails binary
  build+boot all pass. One real finding, not a code bug: a decision-number collision (CV-49)
  between backend's 0008/0009 and frontend's new 0008/0009 - flagged for the frontend session
  to resolve, not fixed here.
- CV-46 — repo-review RAG skill: plan only (see [decision 0018](docs/decisions/0018-repo-review-rag-skill-plan.md)),
  flagged **proposed — pending user review**. No code, hook, or schema change yet.
- CV-45 — backend documentation restructure: `docs/backend/` (one subfolder per `internal/`
  module, `pkg/` for shared packages) and `docs/observability/` (one file per dashboard,
  separate Prometheus/Loki files). Merged with, rather than overwrote, the pre-existing Phase 0
  `docs/backend/README.md` content (feature-boundary rule, Go conventions).
- CV-44 — backend PR/ticket consolidation (see [decision 0017](docs/decisions/0017-backend-pr-ticket-consolidation.md)):
  closed PRs #22-#31 (pre-CV-18 issue-numbered), recreated as #82/#83/#85-#92 carrying CV-1
  through CV-9 and CV-11. Same content, branches kept. Directed by the user overnight, confirmed
  directly in chat.
- CV-42 — observability infra (see [decision 0016](docs/decisions/0016-observability-infra.md)):
  `internal/observability` hand-rolls a `/metrics` Prometheus-text endpoint (process gauges,
  request count/duration registry); `internal/middleware.Metrics` feeds it. New
  `deploy/observability/docker-compose.yml` stack (Prometheus, Loki, Promtail, Grafana) - Promtail
  ships every container's structured JSON logs to Loki straight off Docker's log driver, no
  app-side shipping code. Additive; doesn't affect the baseline experience.
- CV-41 — middleware stack (`internal/middleware`): `Recovery` (outermost - catches panics,
  logs at Error, returns a generic 500 via `cerrors.WriteHTTP`), `CorrelationID` (reuses an
  incoming `X-Correlation-ID` header or generates one), `Logging` (method/path/status/duration
  via `clog`, tagged with the correlation ID). `Chain` applies all three in that fixed order,
  documented in README.md so it's never guessed again.
- CV-40 — business error mapping (`internal/cerrors`): named `BusinessError` type with codes
  (`not_found`, `invalid_input`, `conflict`, `unauthorized`, `forbidden`), constructors
  (`NotFound`/`InvalidInput`/`Conflict`/`Unauthorized`/`Forbidden`/`Wrap`), and `WriteHTTP` - the
  single layer mapping them to HTTP status + JSON body. Any error that isn't a `*BusinessError`
  (an unexpected internal failure) still gets a generic 500 with no detail leaked; a known
  business condition never does.
- CV-39 — structured logging (`internal/clog`): `log/slog` wrapped to force JSON output, attach
  `service`/`correlation_id` fields, and enforce level discipline (Error/Warning/Info/Debug).
  `Error` always requires a structured `error` value and captures a stack trace via
  `runtime/debug.Stack()`. `internal/app.go` now logs through it instead of the stdlib `log`
  package.
- CV-38 — typed configuration (`internal/config`): a `Config` struct per module (starting with
  `DatabaseConfig`), loaded from a YAML file with environment-variable override
  (`CONCLAVE_DATABASE_URL` still wins). `internal/app.go`'s Wails `Startup` now calls
  `config.Load` instead of reading `os.Getenv` directly.
- CV-37 — native Postgres required dependency, reverses decisions 0004/0008-0011 (see
  [decision 0015](docs/decisions/0015-native-postgres-required-dependency.md)). Removes
  embedded Postgres and the CI-built-pgvector pipeline; `internal/db.Connect`/
  `EnsureVectorExtension` connect to and verify a native Postgres 17+; `internal/db.TestPool`
  gives every DB-backed test a schema-isolated connection via `CONCLAVE_TEST_DATABASE_URL`;
  `internal/provision.DetectPostgres` adds an installer heads-up check. Not yet Codex-reviewed
  (workspace spend cap).
- CV-16, PR #43 — Phase 10: observability dashboard v1 baseline (`internal/metrics`: token/cost
  recording, hourly usage + spike detection, peak/off-peak breakdown, downtime gaps,
  per-provider resource use).
- CV-15, PR #41 — Phase 9: project/ticket lifecycle & archiving (`internal/lifecycle`:
  per-project TTL, tar/gzip archive-on-expiry, lazy restore, crash recovery).
- CV-14, PR #40 — Phase 8: installer & CLI provisioning (`internal/provision`: detect/install
  claude+codex via npm, Windows WSL distro check).
- CV-13, PR #39 — Phase 7: HITL approval gate, cross-agent review council, orchestrator-only
  Jira/Azure DevOps write-back (`internal/hitl`, `internal/review`, `internal/writeback`).
- CV-12, PR #37 — Phase 6: context assembly + RAG (`internal/retrieval`: bounded-hop CTE graph
  traversal, local CPU-only embedder, pgvector ranking, token-budget context fill, retention
  summarization job).
- CV-18, PR #32 — Switch task tracking from GitHub Issues to Notion (`CV-<id>` convention);
  `.githooks` updated to require it on new branches.
- #1, PR #31 — Add PROGRESS.md and CONTEXT.md so any session can resume without chat history.
- #1, PR #30 — Define main/develop branch-protection rulesets (not yet applied — blocked on a
  GitHub plan/visibility choice, Issue #1 stays open).
- #6, PR #29 — Phase 5: git worktree integration (decision 0012) — `internal/git`: per-ticket
  worktree create/remove, periodic base-branch sync, PR opening, concurrency-warning primitive.
- #4, PR #28 — Phase 3: internal HTTP+SSE API (CRUD for tickets/sub-tasks/runs).
- #3, PR #27 — Phase 2: subprocess supervisor core (streaming output, per-account config-dir
  isolation).
- #2, PR #26 — Decision 0011: pgvector built in CI, shipped as a bundled extension.
- #2, PR #25 — Decision 0010: extended pgvector research and recommendation.
- #2, PR #24 — Decision 0009: pgvector bundle verification result.
- #2, PR #23 — Decision 0008: Phase 1 pgvector-provisioning gate failed.
- #2, PR #22 — Phase 1: embedded Postgres wiring, schema migrations, pgvector smoke test.
- #20, PR #21 — **Merged.** Pre-commit/pre-push hooks and branch/commit conventions.

## Frontend

- CV-48, PR #102 — Wires all 9 ported screens into real app navigation. App.tsx
  previously only ever rendered TicketBoard; the other 8 screens existed only as
  isolated Storybook components. Added a view-switching router-free state
  machine, missing onOpenTicket/onOpenSubTask callbacks, and found/fixed a real
  bug (SubTaskDetailScreen's overloaded `satisfies` prop showed the wrong
  breadcrumb once wired into a real caller). 7 new App.test.tsx tests plus
  live-browser verification of the full navigation chain.
- CV-35, PR #100 — PR Reviews (state filters, reviewer avatars) + PR Detail
  (Diff/Review thread/Checks tabs, approve/request-changes verdict), composed
  from Badge/Avatar/Tabs. 13 tests total, 2 Storybook stories, screenshots.
  **This completes all screen-porting (CV-27 through CV-35)** — all 9 screens
  from `design/project/` are now ported.
- CV-34, PR #99 — Settings screen: Claude account pooling, autonomy defaults,
  4 generic sections (Agents/Local RAG/Rollout/Notifications) via a typed
  SettingField union, composed from Badge/Input/Select. 7 tests, 1 Storybook
  story, screenshots.
- CV-33, PR #98 — Secrets screen: masked value table with rotate/revoke, Add-secret
  and Revoke-confirm dialogs, composed from Table/Badge/Modal/Input/Select.
  5 tests, 1 Storybook story, screenshots.
- CV-32, PR #97 — Roles screen: permission grid, New-role dialog (Paste/Import
  tabs), composed from Modal/Input/Textarea. Fixed a real bug in the shared
  Modal component found while building this screen: its focus-trap effect
  re-stole focus on every keystroke of a controlled field inside the dialog
  (depended on `[open, onClose]` instead of `[open]`) — also affects CV-30's
  spawn dialog, now fixed for both. 5 tests, 1 Storybook story, screenshots.
- CV-31, PR #94 — Run Detail (4 tabs: Overview/Logs/Context/Decisions, HITL-off
  banner) + Sub-task Detail (editable title/description, status picker, assignee
  toggle, comment composer) screens, composed from Badge/Tabs/Input/Textarea.
  17 tests total, 3 Storybook stories, screenshots.
- CV-30, PR #84 — Orchestration screen: Table/Graph view toggle, status filters,
  Spawn-run dialog (3-way mode toggle, HITL switch), composed from
  Table/Badge/Avatar/Modal/Select. 7 tests, 1 Storybook story, screenshots.
- **PR convention change** — all previously-open frontend PRs (#33-#67) were closed overnight and
  recreated as 7 consolidated PRs (#73 CV-10, #74 CV-24, #75 CV-25, #76 CV-26, #77 CV-27, #78
  CV-28, #79 CV-29), same content/branches, under a new one-PR-per-Notion-ticket convention (was:
  one PR per component/step). See `docs/decisions/` and PROGRESS.md for current PR numbers; the
  entries below keep their original PR numbers as a historical record and are not renumbered.
- CV-29, PR #67 — Document Graph screen: 5-tab ticket detail view (Plan/Agents/
  Chat/Documents/Activity), composed from Tabs/Table/Avatar/Badge. 8 tests,
  1 Storybook story, light/dark screenshots.
- CV-28, PR #66 — Planning screen: Jira summary + acceptance criteria, local
  sub-task proposal, and a scripted agent-chat panel with a Claude/Codex picker,
  mirroring the design export's own demo behavior. 8 tests, 1 Storybook story,
  light/dark screenshots.
- CV-27, PR #65 — Screen-porting begins: ports the Sidebar + Tickets (Main) screen
  from `design/project/Main.dc.html`. Adds the `AppShell` layout and `TicketBoard`
  screen (composed from Avatar/Badge/Card/SidebarNav), now the app's real entry
  point, replacing the Wails greeter scaffold in `App.tsx`. 8 tests, 2 Storybook
  stories, light/dark screenshots.
- CV-26, PR #64 — SidebarNav component: labeled nav + items with default/hover/active
  states, `aria-current="page"`, optional count badge; 6 tests, 2 Storybook stories,
  light/dark screenshots. **CV-26 (Data-display components) is now complete** — all 10
  sub-components (Avatar, Progress/Spinner, Card, Tabs, Empty state, Filter pills,
  Pagination, Agent chip, Table row, Sidebar nav states) have landed.
- CV-26, PR #63 — Table/TableRow components: themed wrappers around native table
  elements; `TableRow` becomes interactive (clickable, keyboard-activatable) when
  given `onClick`; 6 tests, 2 Storybook stories, light/dark screenshots.
- CV-26, PR #62 — AgentChip component: composes `Avatar` with the agent's name and a
  color-coded status label (idle/working/blocked/done); 7 tests, 5 Storybook stories,
  light/dark screenshots.
- CV-26, PR #61 — Pagination component: first/last/current±1 with ellipsis collapsing,
  Prev/Next, `aria-current="page"`; 7 tests, 2 Storybook stories, light/dark screenshots.
- CV-26, PR #60 — FilterPills component: multi-select toggle pill group, `role="group"` +
  `aria-pressed` per pill; 7 tests, 2 Storybook stories, light/dark screenshots.
- CV-26, PR #59 — EmptyState component: title/description/icon/action slots, default placeholder
  icon, `role="status"`; 7 tests, 3 Storybook stories, light/dark screenshots.
- CV-26, PR #58 — Tabs component: full ARIA tabs pattern, ArrowLeft/ArrowRight keyboard nav with
  wraparound, controlled or uncontrolled; 8 tests, 2 Storybook stories (including the Document
  Graph screen's Plan/Agents/Chat/Documents/Activity tab set), light/dark screenshots.
- CV-26, PR #57 — Card component: optional header/footer slots, interactive mode (hover/focus,
  keyboard-activatable) only when `onClick` is given - the "ticket-row" variant; 6 tests, 3
  Storybook stories, light/dark screenshots.
- CV-26, PR #56 — Spinner + ProgressBar components (built together, ticket groups them as
  "Progress/Spinner"): spinner (3 sizes), determinate progress bar (clamped value, 3 variants);
  9 tests, 3 Storybook stories, light/dark screenshots.
- CV-26, PR #55 — Avatar component: image or initials fallback, 3 sizes, optional status dot; 7
  tests, 5 Storybook stories, light/dark screenshots. First of CV-26's data-display batch (Table
  row, Card, Tabs, Filter pills, Pagination, Empty state, Agent chip, Progress/Spinner, Sidebar
  nav states still to come).
- CV-25, PR #54 — Modal component: backdrop click / Escape / close button to dismiss, Tab focus
  trap, focus restored to the trigger on close, `useId()`-scoped `aria-labelledby`; 9 tests, 2
  Storybook stories, light/dark screenshots. **CV-25 (Feedback components) is now complete** —
  Badge, Alert, Tooltip, Toast, Modal, one PR each.
- CV-25, PR #53 — Toast component: `ToastProvider`/`useToast()`, auto-dismiss (default 4s,
  0=persistent), stacking, severity-based ARIA role; 9 tests (fake timers), 1 interactive
  Storybook story, light/dark screenshots. Fourth of CV-25's feedback-component batch (Modal is
  the last one left).
- CV-25, PR #52 — Tooltip component: hover/focus-triggered, 4 placements, no positioning
  library; 6 tests, 4 Storybook stories, light/dark screenshots. Third of CV-25's
  feedback-component batch (Toast, Modal still to come).
- CV-25, PR #51 — Alert component: 4 variants, severity-based ARIA role (alert vs status),
  optional dismiss button; 7 tests, 6 Storybook stories, light/dark screenshots. Second of
  CV-25's feedback-component batch (Toast, Modal, Tooltip still to come).
- CV-25, PR #50 — Badge component: 5 semantic variants (neutral/info/warning/success/danger)
  mapped to ticket statuses; 5 tests, 6 Storybook stories, light/dark screenshots. First of
  CV-25's feedback-component batch (Toast, Alert, Modal, Tooltip still to come).
- CV-24, PR #49 — Search component: magnifier icon, clear button, controlled-only; 7 tests, 4
  Storybook stories (controlled wrapper), light/dark screenshots. **CV-24 (Core form components)
  is now complete** — Checkbox, Textarea, RadioGroup, Select, Search, one PR each.
- CV-24, PR #48 — Select component: disabled placeholder option, helper/error states; 7 tests,
  4 Storybook stories, light/dark screenshots. Fourth of CV-24's form-component batch (Search is
  the last one left).
- CV-24, PR #47 — RadioGroup component: `fieldset`/`legend` group semantics, controlled and
  uncontrolled modes; 6 tests, 5 Storybook stories, light/dark screenshots. Third of CV-24's
  form-component batch (Select, Search still to come).
- CV-24, PR #46 — Textarea component: 4-row default, helper/error states; 7 tests, 4 Storybook
  stories, light/dark screenshots. Second of CV-24's form-component batch (Select, Radio, Search
  still to come).
- CV-24, PR #45 — Checkbox component: click-anywhere-on-row label, helper/error states; 7 tests,
  5 Storybook stories, light/dark screenshots. First of CV-24's form-component batch (Select,
  Radio, Textarea, Search still to come, one per PR).
- CV-1, PR #42 — Log the README.md/CHANGELOG.md ownership split with the backend session in
  CONTEXT.md.
- CV-23, PR #38 — Input component: label/helper/error states, `useId()`-generated id, ref
  forwarding; 7 tests, 5 Storybook stories, light/dark screenshots.
- CV-22, PR #36 — Button component: 4 variants, 3 sizes, loading state; 8 tests, 9 Storybook
  stories, light/dark screenshots. First proof of the full component+test+story+screenshot
  pipeline.
- CV-21, PR #35 — Centralized theme tokens (`src/theme/tokens.css`): light default, dark
  override, system via `prefers-color-scheme`; `ThemeProvider`/`useTheme()` (4 tests); Storybook
  Light/Dark/System toolbar toggle.
- CV-20, PR #34 — Storybook setup (`@storybook/react-vite` + a11y + docs addons only — trimmed
  the init CLI's Playwright browser-testing addon and Chromatic, not asked for); deleted
  Storybook's own example components.
- CV-10, PR #33 — Frontend scaffold: strict ESLint 9 flat config, Prettier, Vitest + jsdom + RTL
  added on top of Phase 0's existing Wails-generated `frontend/` app (not a replacement); fixed 3
  real strict-lint findings in the pre-existing demo code.

## Known gaps affecting every entry above

- Nothing except PR #21 is merged to `develop` yet — every other PR listed is open, stacked by
  base branch, awaiting review.
- No CI job runs the pgvector-backed tests (most of the DB-backed tests in every backend PR from
  Phase 1 on) against the artifact `pgvector-build.yml` produces — they've only run locally with
  `CONCLAVE_PGVECTOR_DIR` set. Flagged in PROGRESS.md, not yet its own ticket.
