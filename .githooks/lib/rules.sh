#!/bin/sh
# Shared branch/commit naming rules for pre-commit, commit-msg and pre-push.
# New branches: <type>/CV-<id>-<slug>, e.g. feat/CV-11-git-worktree.
# New commits/PR: type(scope): CV-<id> <subject>.
# Legacy branches opened before the Notion CV-<id> switch keep their bare
# <type>/<issue>-<slug> form and #<issue> tag - grandfathered by exact name
# in .githooks/grandfathered-branches.txt, not by a blanket bare-digit
# pattern (a pattern that broad would accept any future branch forever,
# silently defeating the whole point of requiring CV-<id>).

ALLOWED_TYPES_RE='feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert'
PROTECTED_BRANCH_RE='^(main|develop)$|^(release|hotfix)/'
BRANCH_RE="^(${ALLOWED_TYPES_RE})/CV-[0-9]+-[a-z0-9-]+\$"
KNOWN_SCOPES_RE='^(db|orchestrator|api|git|app|frontend|ci|docs|deps|migrations|tests|release|version)$'

# isGrandfatheredBranch BRANCH - 0 if BRANCH is listed (by exact name) in
# .githooks/grandfathered-branches.txt, else 1. Relies on $ROOT, which
# every caller of this file already sets (git rev-parse --show-toplevel)
# before sourcing it.
isGrandfatheredBranch() {
  list="$ROOT/.githooks/grandfathered-branches.txt"
  [ -f "$list" ] || return 1
  grep -vE '^[[:space:]]*(#|$)' "$list" | grep -qxF "$1"
}

# checkBranchName BRANCH - 0 and silent if OK, else 1 with the reason on stderr.
checkBranchName() {
  branch="$1"
  if [ -z "$branch" ] || [ "$branch" = "HEAD" ]; then
    return 0
  fi
  if printf '%s' "$branch" | grep -qE "$PROTECTED_BRANCH_RE"; then
    return 0
  fi
  if printf '%s' "$branch" | grep -qE "$BRANCH_RE"; then
    return 0
  fi
  if isGrandfatheredBranch "$branch"; then
    return 0
  fi
  cat >&2 <<EOF

branch '$branch' does not match the required naming convention:
  <type>/CV-<ticket-id>-<short-description>
  e.g. feat/CV-11-git-worktree   or   fix/CV-24-correct-the-login-redirect

Allowed types: $(printf '%s' "$ALLOWED_TYPES_RE" | tr '|' ' ')
<ticket-id> is the Notion Tickets database's CV-<id>.
A pre-Notion branch keeps its old name only if it is listed by exact name
in .githooks/grandfathered-branches.txt - add it there if it was missed,
don't loosen this pattern back to accepting any bare-digit branch.
EOF
  return 1
}
