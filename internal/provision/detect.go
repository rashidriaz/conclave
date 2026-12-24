// Package provision implements Issue #9's installer: detecting the
// claude/codex CLIs (and, on Windows, the pinned WSL distro Codex needs)
// across all three OSes, and installing only what's missing.
package provision

import (
	"context"
	"os/exec"
	"strings"
)

// CLI names Conclave orchestrates.
const (
	CLIClaude = "claude"
	CLICodex  = "codex"
)

// DetectCLI reports whether name is on PATH and runnable, and its
// reported version if so. A CLI that's on PATH but exits nonzero on
// --version counts as not found - Conclave needs it to actually work,
// not just be present.
func DetectCLI(ctx context.Context, name string) (version string, found bool) {
	if _, err := exec.LookPath(name); err != nil {
		return "", false
	}

	out, err := exec.CommandContext(ctx, name, "--version").Output()
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(out)), true
}

// pinnedPostgresMajorVersion is the native Postgres major version Conclave
// requires (decision 0015). db.Connect's server_version_num check is the
// authoritative gate; this is only a best-effort heads-up at install time,
// before the user has even pointed Conclave at a connection string.
//
// ponytail: substring match on `psql --version`'s output, not a real
// semver parse - good enough for a heads-up; upgrade if a version string
// ever doesn't contain its major version as a plain substring.
const pinnedPostgresMajorVersion = "17"

// DetectPostgres reports whether a native psql client is on PATH, its
// reported version if so, and whether that version looks like it meets
// pinnedPostgresMajorVersion. Conclave never installs Postgres itself
// (decision 0015) - native package managers (apt, brew, pgxn, StackBuilder
// on Windows) differ too much, and provisioning a system service needs
// privileges an installer shouldn't silently assume. This only checks and
// reports.
func DetectPostgres(ctx context.Context) (version string, found bool, versionOK bool) {
	if _, err := exec.LookPath("psql"); err != nil {
		return "", false, false
	}

	out, err := exec.CommandContext(ctx, "psql", "--version").Output()
	if err != nil {
		return "", false, false
	}
	version = strings.TrimSpace(string(out))
	return version, true, strings.Contains(version, pinnedPostgresMajorVersion)
}
