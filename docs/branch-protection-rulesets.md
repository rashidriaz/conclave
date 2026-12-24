# Branch protection rulesets (main, develop)

**Applied 2026-12-23.** The repo was made public specifically to unblock this (rulesets/branch
protection need GitHub Pro or a public repo on GitHub Free — the 403 this doc used to describe).
Issue #1 is resolved.

Applied with:

```
gh api repos/rashidriaz/conclave/rulesets -X POST --input .github/rulesets/develop.json
gh api repos/rashidriaz/conclave/rulesets -X POST --input .github/rulesets/main.json
```

## Deviation from the original plan: `main` now has an admin bypass

The original draft below said *"No bypass list — not even repo admins, so the rule can't be
quietly skipped."* That turned out to be unworkable: GitHub refuses to let a PR's own author
approve their own PR — a hard platform rule with no setting anywhere to disable it, confirmed
against GitHub's own docs and support threads, not a bug in this repo's config. This repo is
solo-maintained from one account, so `required_approving_review_count: 1` with no bypass meant
no PR from that account could ever merge to `main` — a full, permanent lockout, not a hypothetical
one. `main.json` now carries the same `bypass_actors` entry `develop.json` already had (repo-admin
role, `bypass_mode: always`) — logged here rather than silently added, per this doc's own
"logged, not silent" standard for develop's bypass. `require_code_owner_review` is `false` for
the same practical reason it was already conditional in the original draft: no `CODEOWNERS` file
exists yet.

## main (release branch)

- Restrict deletions, require linear history, block force pushes.
- Require a pull request before merging:
  - Required approvals: 1
  - Dismiss stale approvals on new commits: yes
  - Require review from a code owner: no (no `CODEOWNERS` file exists yet — revisit once one does)
- Require status checks to pass before merging (strict — branch must be
  up to date): `pgvector-build` (the existing CI workflow), `go-build-test`
  once a dedicated build/test workflow is split out.
- Require conversation resolution before merging: yes.
- Only allow merges from `develop` (enforced by convention + `.githooks/pre-push`
  leg 1 today; a ruleset can pin this with a "restrict branches that can push"
  target naming `develop` once available).
- Bypass list: repo admins only (see "Deviation" above — this is the one change from
  the original draft, which had no bypass at all).

## develop (integration branch)

- Restrict deletions, block force pushes. Linear history not required (PRs
  may merge-commit).
- Require a pull request before merging:
  - Required approvals: 1
  - Dismiss stale approvals on new commits: yes
- Require status checks to pass before merging (strict): `pgvector-build`,
  `go-build-test` once split out.
- Require conversation resolution before merging: yes.
- Bypass list: repo admins only, for emergency fixes — logged, not silent.

## Shared

- Both rules forbid direct pushes outright (`.githooks/pre-push` leg 1
  already enforces this locally); the ruleset is now the server-side backstop too.
- Branch name pattern enforcement stays local-only
  (`.githooks/lib/rules.sh`) — GitHub rulesets don't check branch *names*,
  only what can target a given branch.
