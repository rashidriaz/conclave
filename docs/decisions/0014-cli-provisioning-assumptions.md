# 0014 — CLI provisioning: npm install commands and the pinned WSL distro are placeholders

## Context

Issue #9 asks the installer to install the claude/codex CLIs when
missing, and to check for "a pinned WSL distro" Codex needs on Windows.
Neither the exact install command/package name per CLI, nor which WSL
distro is "pinned", was specified anywhere in the repo before this phase.

## Decision

- Install both CLIs via npm (`@anthropic-ai/claude-code` for Claude,
  `@openai/codex` for Codex) - these are each CLI's actual published
  npm package name as of this writing, and npm is the one package
  manager already present on every OS this app targets (no new
  per-OS install mechanism to maintain).
- `provision.PinnedWSLDistro = "Ubuntu"` - the default WSL distro name,
  used as a placeholder. `CheckWSLDistro` only reports whether it's
  installed; this phase does not install WSL or the distro itself (that
  needs the Windows optional-feature flow and possibly a reboot - too
  invasive for a background provisioning step).

## Alternatives considered

- Hardcoding each OS's native package manager (winget/brew/apt) instead
  of npm: rejected for now - three install paths to maintain instead of
  one, for no benefit since npm already works everywhere Conclave runs.

## Consequences

- Easier: one install code path, no per-OS branching for the CLI
  install step itself (only the WSL check is Windows-specific, and only
  because WSL itself is Windows-specific).
- Harder: if either CLI's actual published package name changes, or the
  user wants a WSL distro other than "Ubuntu" pinned, `npmPackages` and
  `PinnedWSLDistro` in `internal/provision` are the two places to update
  - no migration or wider refactor needed, since nothing else in the
    codebase depends on these specific values yet.
- Revisit if: the user names a specific WSL distro to pin (the task that
  introduced this phase didn't specify one), or either CLI moves off
  npm as its distribution channel.
