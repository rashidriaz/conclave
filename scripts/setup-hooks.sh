#!/bin/sh
# Run once per clone: points git at .githooks/ and makes the hook scripts executable.
set -e
ROOT="$(git rev-parse --show-toplevel)"
git config core.hooksPath .githooks
chmod +x "$ROOT"/.githooks/pre-commit "$ROOT"/.githooks/commit-msg "$ROOT"/.githooks/pre-push "$ROOT"/.githooks/lib/*.sh
echo "Hooks installed: core.hooksPath -> .githooks"
