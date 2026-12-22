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
