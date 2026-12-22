# Branch protection rulesets (main, develop)

Not yet applied — GitHub rulesets/branch protection need GitHub Pro or a
public repo; this is a private repo on Free, confirmed via
`gh api repos/rashidriaz/conclave/rulesets` (403: "Upgrade to GitHub Pro or
make this repository public to enable this feature"). Issue #1 tracks this.
Apply with:

```
gh api repos/rashidriaz/conclave/rulesets -X POST --input .github/rulesets/main.json
gh api repos/rashidriaz/conclave/rulesets -X POST --input .github/rulesets/develop.json
```

once unblocked, or recreate by hand under Settings -> Rules -> Rulesets.

## main (release branch)

- Restrict deletions, require linear history, block force pushes.
- Require a pull request before merging:
  - Required approvals: 1
  - Dismiss stale approvals on new commits: yes
  - Require review from a code owner: yes (once a CODEOWNERS file exists)
- Require status checks to pass before merging (strict - branch must be
  up to date): `pgvector-build` (the existing CI workflow), `go-build-test`
  once a dedicated build/test workflow is split out.
- Require conversation resolution before merging: yes.
- Only allow merges from `develop` (enforced by convention + `.githooks/pre-push`
  leg 1 today; a ruleset can pin this with a "restrict branches that can push"
  target naming `develop` once available).
- No bypass list - not even repo admins, so the rule can't be quietly skipped.

## develop (integration branch)

- Restrict deletions, block force pushes. Linear history not required (PRs
  may merge-commit).
- Require a pull request before merging:
  - Required approvals: 1 (relaxed to 0 only if solo-maintained and that's
    an explicit, visible exception - not a silent default)
  - Dismiss stale approvals on new commits: yes
- Require status checks to pass before merging (strict): `pgvector-build`,
  `go-build-test` once split out.
- Require conversation resolution before merging: yes.
- Bypass list: repo admins only, for emergency fixes - logged, not silent.

## Shared

- Both rules forbid direct pushes outright (`.githooks/pre-push` leg 1
  already enforces this locally); the ruleset is the server-side backstop
  once GitHub Pro/public unblocks it.
- Branch name pattern enforcement stays local-only
  (`.githooks/lib/rules.sh`) - GitHub rulesets don't check branch *names*,
  only what can target a given branch.
