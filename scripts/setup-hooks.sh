#!/bin/sh
# Run once per clone: points git at .githooks/ instead of .git/hooks/, and
# makes the hook scripts executable (git doesn't track the executable bit
# reliably across platforms, so a fresh checkout may need this even after
# `git config core.hooksPath` is set once).
set -e
ROOT="$(git rev-parse --show-toplevel)"
git config core.hooksPath .githooks
chmod +x "$ROOT"/.githooks/pre-commit "$ROOT"/.githooks/commit-msg "$ROOT"/.githooks/pre-push "$ROOT"/.githooks/lib/*.sh
echo "Hooks installed: core.hooksPath -> .githooks"
