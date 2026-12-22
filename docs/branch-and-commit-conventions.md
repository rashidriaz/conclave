# Branch, commit and PR conventions

Adapted from the house rules in `test-ops.rashidriaz` (husky + commitlint
there), rewritten native for Conclave's current Go-only state - no
Node/husky/commitlint dependency, since this repo has no `package.json`
yet. See Issue #20.

## Setup (once per clone)

```
./scripts/setup-hooks.sh
```

Points git at `.githooks/` and makes the hook scripts executable.

## Branch names

```
<type>/<issue>-<slug>
```

- `type`: one of `feat fix docs style refactor perf test build ci chore revert`.
- `issue`: the GitHub issue number this branch closes.
- `slug`: lowercase, kebab-case.

Examples: `feat/6-git-worktree`, `docs/2-pgvector-gate-blocker`,
`fix/9-correct-the-login-redirect`.

`main`, `develop`, `release/*` and `hotfix/*` are protected and exempt.

## Commits and PR titles

```
<type>(<scope>)[!]: #<issue> <subject>
```

- `scope` (optional): one of this repo's actual packages/areas - `db`,
  `orchestrator`, `api`, `git`, `app`, `frontend`, or a cross-cutting
  concern - `ci`, `docs`, `deps`, `migrations`, `tests`, `release`,
  `version`. Add to this list (`.githooks/lib/rules.sh`'s
  `KNOWN_SCOPES_RE`) when a real new area shows up.
- `feat`/`fix` subjects must carry a `#<issue>` tag - on a
  `<type>/<issue>-<slug>` branch the commit-msg hook inserts it
  automatically if missing; add it by hand on any other branch.
- A `!` (breaking) header must be explained by a body or
  `BREAKING CHANGE:` footer.
- A hand-written `revert:` commit must name the sha it reverts.
- `release/*` and `hotfix/*` branches are exempt from the scope and
  `#<issue>` rules - those branches ship a snapshot of commits already
  scoped and ticketed on the branch they came from.

Examples:

```
feat(git): #6 add worktree sync
fix(api): #4 close the SSE stream on shutdown
chore(ci): tidy imports
docs: #2 record the pgvector CI-build decision
```

## Hooks

`.githooks/pre-commit`, `.githooks/commit-msg`, `.githooks/pre-push` - see
each file's own header comment for its exact legs. Every leg needing a
toolchain skips itself honestly when that toolchain, or the files it
would check, are absent - the hooks never block a commit or push for the
wrong reason. Never use `--no-verify` to route around a real failure.

These are local hooks (git has no server-side hook on GitHub without a
paid plan or a GitHub App) - CI (`.github/workflows/`) is the backstop
that actually enforces anything server-side.
