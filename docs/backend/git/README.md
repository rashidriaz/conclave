# git

Worktree-per-task isolation and base-branch sync, via the `git`/`gh` CLIs (decision 0012 - not
`go-git`).

## What it does

- Creates an isolated git worktree per ticket, so concurrent agent runs never collide on one
  working tree.
- `RunPeriodicSync` fetches and fast-forward-merges `origin` (and `upstream`, if configured) on
  a ticker - a run's worktree stays current without a rebase mid-task.
- A concurrency-warning primitive flags when a non-isolated (shared) worktree is in use, since
  two runs sharing one working tree need the user warned, not silently risked.

## API

See the package doc comments - worktree creation, `RunPeriodicSync`, and the
concurrency-warning check are the three entry points.

## Usage

Not yet wired into a running orchestrator (same Phase 2/3 gap as `retrieval` - see
CONTEXT.md "Stack ancestry").
