# Conclave build progress

Task-level tracker. For the "why" behind any decision here, read
[CONTEXT.md](CONTEXT.md) first — this file is deliberately just status, not
rationale. Update both on every meaningful step; any session can resume from
these two files alone, without reading chat history.

## Backend phases (stacked PR chain, open, awaiting review)

Review/merge top to bottom; GitHub auto-retargets the next PR to `develop`
once you delete a merged branch (see CONTEXT.md "PR stacking").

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
| #30 | `docs/1-branch-protection-rulesets` | open (not applied — GitHub Pro/public still blocked, Issue #1) |
| #21 | `chore/20-pre-commit-pre-push-hooks` | merged |

Not wired up yet (flagged in their own PRs): `internal/git` and the SSE
publish side of `internal/api` aren't called from anywhere — both need a
"this run belongs to this ticket/project/repo" concept that doesn't exist.

## Frontend (Issue #5) — new build order as of 2026-12-22

Blocked on design exports: only `Main.dc.html` ("Ticket Board") exists in
`D:\conclave\design\project\`; 9 of ~10 screens the issue calls for have no
export. Proceeding anyway, generic-components-first — see CONTEXT.md
"Frontend build order" for why and for the exact rule set (tests+Storybook
per component, theme, screenshots in PR body, no big PR).

| Step | What | PR | Status |
|------|------|----|--------|
| F1 | Scaffold `frontend/`: Vite+React+TS, ESLint (strict), Prettier | — | not started |
| F2 | Vitest + React Testing Library + Storybook, wired to CI | — | not started |
| F3 | Centralized theme tokens, light/dark/system modes | — | not started |
| F4 | Component: Button | — | not started |
| F5+ | Remaining primitives (one PR each — see CONTEXT.md "Component list") | — | not started |
| L1+ | Layout components (AppShell, PageHeader, Grid/Stack) | — | not started |
| P1+ | Pages — not started until all of F/L land | — | not started |

Update this table's Status column as each step's PR opens
(`open`/`in review`/`merged`) — don't wait for a full write-up, one word is
enough; the PR itself carries the detail.
