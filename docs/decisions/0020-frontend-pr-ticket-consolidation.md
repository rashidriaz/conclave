# 0020 — One PR per Notion ticket, not one PR per component/step (frontend)

**Status: proposed — pending user approval.** Made overnight under an
explicit directive to not block on user confirmation; logged here for
review, and reversible if the user disagrees once they're back.

## Context

Through CV-10 and CV-24–CV-29, the frontend side of this repo opened one
PR per component or per screen, each carrying its ticket's `CV-<id>` in
the title but several PRs sharing the same ticket (e.g. CV-24 across 5
PRs, one per form component; CV-26 across 10 PRs). This produced a long,
deep PR stack (#33 through #67) that was hard to review or reason about
as "is CV-24 done", since the answer was spread across 5 separate PR
objects.

A larger process overhaul (directed by the user, executed by a
coordinating session plus the backend session) changed the convention
repo-wide: every PR must carry the Notion `CV-<id>` of the ticket forcing
the change, and — the part that actually changes behavior here — a given
ticket gets **one** PR (or two, if it genuinely needs a docs PR and an
implementation PR sharing the same ticket id), not one PR per
file-level step within it.

## Decision

- Closed all 28 open frontend PRs (#33–#67), each commented with why and
  which new PR replaces it, branches kept (nothing force-pushed or
  deleted).
- Recreated the landed work as 7 new PRs, one per ticket, stacked via
  ordinary GitHub base-branch chaining (no extra tooling): #73 (CV-10),
  #74 (CV-24), #75 (CV-25), #76 (CV-26), #77 (CV-27), #78 (CV-28), #79
  (CV-29). Content and branches are unchanged — this is a PR-object
  renumbering, not a rewrite.
- Updated each affected Notion ticket's `PR` field and `Branch`/`Notes`.
- `PROGRESS.md`'s frontend table collapsed from 28 per-step rows to 7
  per-ticket rows to match.
- Going forward (CV-30 onward), screen-porting tickets already map 1:1 to
  one PR, so this mostly affects future *component* tickets, should any
  more arise: one ticket, one PR, however many components it covers.

## Alternatives considered

- **Leave the old PRs open, just stop opening per-component PRs going
  forward.** Rejected: leaves 28 open PRs that don't match the new
  convention, forever a confusing historical artifact, and doesn't give
  the user one-PR-per-ticket review surface for work already done.
- **Rebase/squash each ticket's branches into a single new branch instead
  of reusing the existing chain.** Rejected: higher risk (force-pushes,
  potential conflicts) for no benefit — GitHub's base-branch chaining
  already presents the stack correctly without rewriting any commit.

## Consequences

- Easier: "is CV-24 in review" has one PR to look at. Review happens once
  per ticket instead of fragmented across several small PRs.
- Harder: a ticket covering many components now has one larger PR diff
  to review at once (e.g. CV-26's consolidated PR touches 10 component
  folders) — acceptable since the components were already reviewed
  individually in spirit (tests/stories/screenshots per component, just
  bundled into one PR object now).
- The CHANGELOG's existing entries for #33–#67 are left as historical
  record with their original PR numbers (not renumbered) — see the
  CHANGELOG's own top-of-section note pointing to this decision and to
  PROGRESS.md for current numbers.
- Revisit if: the user, once back, wants a different split (e.g. one PR
  per screen tab, or batching multiple small tickets into one PR) — this
  decision is explicitly provisional pending their review.
