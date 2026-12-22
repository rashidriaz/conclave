# 0012 — Worktree/branch/PR operations shell out to `git`/`gh`, not a Go library

## Context

Phase 5 (Issue #6) needs: per-project isolated-vs-shared worktrees, a
periodic base-branch sync (fetch + ff-only pull), folding a completed
run's branch and removing its worktree, and opening a PR.

## Hypothesis

A real `git` and `gh` installation is already a hard requirement for this
project to function at all — Conclave's own development workflow (and the
user's explicit main/develop/PR-only process) assumes both are present and
authenticated. Shelling out to them for runtime git/PR operations needs no
new dependency, reuses tools already battle-tested for exactly these
operations, and avoids reimplementing worktree/merge/PR semantics against
a Go git library's (e.g. `go-git`) often-incomplete support for newer Git
features (worktrees in particular have historically lagged in pure-Go
implementations).

## Decision

`internal/git` wraps `os/exec` calls to the `git` and `gh` CLIs, the same
pattern already established for `claude`/`codex` subprocess orchestration
in `internal/orchestrator`. No `go-git` or similar library dependency.

## Alternatives considered

- **`go-git`** (pure Go, no CLI dependency): would remove the runtime
  dependency on `git`/`gh` being installed, but its worktree support is
  materially behind real `git`'s, and it has no PR-opening capability at
  all (that's GitHub-specific, not a git operation) — a GitHub API client
  would still be needed alongside it, for only part of the problem.
- **GitHub's REST API directly** (via a Go client library) instead of
  `gh pr create`: removes the `gh` CLI dependency specifically, but
  reimplements authentication `gh` already handles (the user's existing
  `gh auth login`), for one operation, while every other git operation
  still shells to the `git` CLI regardless.

## Consequences

- Easier: no new Go dependency; identical behavior to the `git`/`gh`
  commands the user already runs by hand; worktree/PR edge cases are
  `git`/`gh`'s problem to have gotten right, not this codebase's.
- Harder: runtime failure mode if `git` or `gh` isn't on `PATH`, or `gh`
  isn't authenticated — surfaced as a plain subprocess error, not a typed
  Go error from a library; and every operation pays subprocess-spawn
  overhead (negligible next to a network git fetch or PR creation).
- Revisit if: Conclave ships to end users who aren't expected to have
  `git`/`gh` installed and authenticated themselves (today it's a
  developer-facing tool where that's already assumed).
