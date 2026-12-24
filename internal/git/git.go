// Package git manages per-ticket worktrees and PRs by shelling out to the
// git and gh CLIs (decision 0012), the same subprocess pattern already
// used for CLI orchestration in internal/orchestrator.
package git

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// run executes name with args in dir and returns combined stdout+stderr,
// trimmed, wrapping any failure with that output for diagnosis.
func run(ctx context.Context, dir, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	trimmed := strings.TrimSpace(string(out))
	if err != nil {
		return trimmed, fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, trimmed)
	}
	return trimmed, nil
}
