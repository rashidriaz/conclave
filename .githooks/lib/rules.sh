#!/bin/sh
# Shared branch/commit naming rules for pre-commit, commit-msg and pre-push.
# Mirrors test-ops.rashidriaz's own house rules (scripts/check-branch-name.mjs,
# commitlint.config.js), adapted for Conclave: a GitHub issue number stands in
# for test-ops' Jira ticket key, since this repo tracks work in GitHub Issues
# (see Issue #20).
#
# Branch convention: <type>/<issue>-<slug>, e.g. feat/6-git-worktree.
# Commit/PR convention: type(scope): #<issue> <subject>.

ALLOWED_TYPES_RE='feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert'

# Protected/long-lived branches are never required to carry an issue number.
PROTECTED_BRANCH_RE='^(main|develop)$|^(release|hotfix)/'

# <type>/<issue>-<slug>: type from ALLOWED_TYPES_RE, issue is digits only,
# slug is lowercase-kebab.
BRANCH_RE="^(${ALLOWED_TYPES_RE})/[0-9]+-[a-z0-9-]+\$"

# Scopes this repo actually has. Add to this list when a real new package or
# cross-cutting concern shows up; a scope not on this list is almost always a
# typo, or an issue number that belongs in the #<issue> tag instead.
KNOWN_SCOPES_RE='^(db|orchestrator|api|git|app|frontend|ci|docs|deps|migrations|tests|release|version)$'

# checkBranchName BRANCH - prints nothing and returns 0 if BRANCH is OK;
# otherwise prints the reason to stderr and returns 1.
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
