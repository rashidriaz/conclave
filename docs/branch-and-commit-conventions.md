# Branch, commit and PR conventions

Adapted from the house rules in `test-ops.rashidriaz` (husky + commitlint
there), rewritten native for Conclave's current Go-only state - no
Node/husky/commitlint dependency, since this repo has no `package.json`
yet. See Issue #20.

Tasks are tracked in the Notion "Conclave" project's Tickets database
(ticket id `CV-<n>`), not GitHub Issues, as of the Notion switch
(ticket CV-18). PRs #21-#31 predate the switch and keep their GitHub
`#<issue>`-numbered branches - grandfathered, not renamed.

## Setup (once per clone)

```
./scripts/setup-hooks.sh
```

Points git at `.githooks/` and makes the hook scripts executable.

## Branch names

```
<type>/CV-<id>-<slug>
```

- `type`: one of `feat fix docs style refactor perf test build ci chore revert`.
- `id`: the Notion Tickets database's `CV-<id>` for this work.
- `slug`: lowercase, kebab-case.

Examples: `feat/CV-11-git-worktree`, `docs/CV-6-pgvector-gate-blocker`,
`fix/CV-24-correct-the-login-redirect`.

`main`, `develop`, `release/*` and `hotfix/*` are protected and exempt.

Legacy branches opened before the Notion switch (PRs #21-#31) keep their
bare `<type>/<issue>-<slug>` GitHub-issue form - grandfathered, not
renamed; the hooks still accept that pattern on those specific branches.

## Commits and PR titles

```
<type>(<scope>)[!]: CV-<id> <subject>
```

- `scope` (optional): one of this repo's actual packages/areas - `db`,
  `orchestrator`, `api`, `git`, `app`, `frontend`, or a cross-cutting
  concern - `ci`, `docs`, `deps`, `migrations`, `tests`, `release`,
  `version`. Add to this list (`.githooks/lib/rules.sh`'s
  `KNOWN_SCOPES_RE`) when a real new area shows up.
- `feat`/`fix` subjects must carry a `CV-<id>` tag - on a
  `<type>/CV-<id>-<slug>` branch the commit-msg hook inserts it
  automatically if missing; add it by hand on any other branch. A legacy
  `<type>/<issue>-<slug>` branch still auto-tags with `#<issue>`.
- A `!` (breaking) header must be explained by a body or
  `BREAKING CHANGE:` footer.
- A hand-written `revert:` commit must name the sha it reverts.
- `release/*` and `hotfix/*` branches are exempt from the scope and
  ticket-tag rules - those branches ship a snapshot of commits already
  scoped and ticketed on the branch they came from.

Examples:

```
feat(git): CV-11 add worktree sync
fix(api): CV-9 close the SSE stream on shutdown
chore(ci): tidy imports
docs: CV-6 record the pgvector CI-build decision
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
