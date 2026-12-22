#!/bin/sh
# Shared branch/commit naming rules for pre-commit, commit-msg and pre-push.
# Branch: <type>/<issue>-<slug>, e.g. feat/6-git-worktree.
# Commit/PR: type(scope): #<issue> <subject>.

ALLOWED_TYPES_RE='feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert'
PROTECTED_BRANCH_RE='^(main|develop)$|^(release|hotfix)/'
BRANCH_RE="^(${ALLOWED_TYPES_RE})/[0-9]+-[a-z0-9-]+\$"
KNOWN_SCOPES_RE='^(db|orchestrator|api|git|app|frontend|ci|docs|deps|migrations|tests|release|version)$'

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
  cat >&2 <<EOF

branch '$branch' does not match the required naming convention:
  <type>/<issue>-<short-description>
  e.g. feat/6-git-worktree   or   fix/9-correct-the-login-redirect

Allowed types: $(printf '%s' "$ALLOWED_TYPES_RE" | tr '|' ' ')
<issue> is the GitHub issue number this branch closes.
EOF
  return 1
}
