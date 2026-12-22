# 0017 — Backend PR/ticket consolidation: every PR carries its CV-id

## Context

An overnight process overhaul, directed by the user, set a new rule: every PR must carry the
Notion `CV-<id>` of the ticket that's forcing the change - no standalone docs-only ticket. A
ticket needing both a decision/doc change and an implementation change gets two PRs sharing
that same `CV-<id>`. This reaches back to PRs opened before the CV-id convention existed
(decision context: CV-18 introduced `CV-<id>` branch/commit naming, but PRs #22-#31 predate it
and were explicitly grandfathered on the old `<type>/<issue-number>-<slug>` form at the time).

This instruction initially arrived relayed through the frontend session, including a request to
close PRs outside this session's own scope (the frontend session's own open PRs). That part was
withdrawn as overreach once raised. The backend-scope portion was then confirmed directly by the
user in this session's own conversation ("Yes, proceed", "allowed for all other such pr's") -
not something this entry treats as rubber-stamped on a relay alone.

## Decision

- Closed the ten backend PRs still on the old `#<issue>` naming (#22-#31, excluding #32 which
  already carried `CV-18`): #22, #23, #24, #25, #26, #27, #28, #29, #30, #31.
- Recreated each as a new branch + PR carrying its `CV-<id>` (CV-1 through CV-9, CV-11), same
  content, same relative stacking order, no code or doc changes:

  | Old PR | New PR | CV-id | Branch |
  |---|---|---|---|
  | #30 | #82 | CV-1 | `docs/CV-1-branch-protection-rulesets` |
  | #31 | #83 | CV-2 | `docs/CV-2-progress-and-context-files` |
  | #22 | #89 | CV-3 | `feat/CV-3-db-foundation` |
  | #23 | #85 | CV-4 | `docs/CV-4-pgvector-gate-blocker` |
  | #24 | #86 | CV-5 | `docs/CV-5-pgvector-bundle-verification` |
  | #25 | #87 | CV-6 | `docs/CV-6-pgvector-further-research` |
  | #26 | #88 | CV-7 | `docs/CV-7-pgvector-ci-build-decision` |
  | #27 | #90 | CV-8 | `feat/CV-8-subprocess-core` |
  | #28 | #91 | CV-9 | `feat/CV-9-http-sse-api` |
  | #29 | #92 | CV-11 | `feat/CV-11-git-worktree` |

  Old branches were kept (not deleted), per the user's own instruction - each closed PR names
  its replacement.
- **Did not** attempt to fix the underlying "stack ancestry does not match PR base chain" issue
  (see CONTEXT.md) while doing this - that would mean rebasing real commit history across this
  entire chain and force-pushing already-open-PR branches, which is exactly the "Option C"
  approach the user already rejected earlier in this project (prefer letting the normal
  review/merge order into `develop` resolve it - Option A). This consolidation is a pure
  rename-and-reopen at the same commits; it neither fixes nor worsens the ancestry gap.
- CV-12 through CV-16, and CV-36-CV-42, already carried `CV-<id>` in both branch and PR title
  and needed no change.

## Alternatives considered

- **Rebase the whole chain onto a corrected, real ancestry order while consolidating**: rejected
  for the reason above - conflates two separate, both-risky changes (renaming for convention,
  fixing ancestry) into one, and repeats a previously-rejected approach.
- **Leave the old PRs open, just note the convention going forward**: rejected - the user's
  instruction was explicit that stale PRs get closed and recreated, not grandfathered a second
  time.

## Consequences

- Easier: every open backend PR now traceably maps to exactly one Notion ticket by its title and
  branch name; a reviewer or future session no longer needs CONTEXT.md's "grandfathered" caveat
  to make sense of PR numbering.
- Harder: PR numbers no longer match ticket numbers 1:1 in a memorable way (e.g. CV-3 is PR #89,
  not #3) - acceptable, since the CV-id is what's now authoritative, not the PR number.
- Revisit if: the ancestry gap this consolidation deliberately left alone starts blocking real
  work before `develop` absorbs enough of the stack to resolve it naturally.
