package git

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"
)

// hasRemote reports whether repoPath has a remote named name configured.
func hasRemote(ctx context.Context, repoPath, name string) (bool, error) {
	out, err := run(ctx, repoPath, "git", "remote")
	if err != nil {
		return false, fmt.Errorf("list remotes: %w", err)
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == name {
			return true, nil
		}
	}
	return false, nil
}

// SyncBaseBranch fetches and fast-forwards baseBranch from origin, and
// from upstream too if that remote is configured - repoPath's checked-out
// branch must already be baseBranch. It is a no-op, not an error, if
// baseBranch has no upstream remote: a fork's only remote may be origin.
func SyncBaseBranch(ctx context.Context, repoPath, baseBranch string) error {
	if _, err := run(ctx, repoPath, "git", "fetch", "origin", baseBranch); err != nil {
		return fmt.Errorf("fetch origin: %w", err)
	}
	if _, err := run(ctx, repoPath, "git", "merge", "--ff-only", "origin/"+baseBranch); err != nil {
		return fmt.Errorf("fast-forward from origin: %w", err)
	}

	hasUpstream, err := hasRemote(ctx, repoPath, "upstream")
	if err != nil {
		return err
	}
	if !hasUpstream {
		return nil
	}

	if _, err := run(ctx, repoPath, "git", "fetch", "upstream", baseBranch); err != nil {
		return fmt.Errorf("fetch upstream: %w", err)
	}
	if _, err := run(ctx, repoPath, "git", "merge", "--ff-only", "upstream/"+baseBranch); err != nil {
		return fmt.Errorf("fast-forward from upstream: %w", err)
	}
	return nil
}

// RunPeriodicSync calls SyncBaseBranch on the given interval until ctx is
// cancelled. A sync failure is logged and retried next tick, never fatal -
// a transient network issue shouldn't stop the loop.
func RunPeriodicSync(ctx context.Context, repoPath, baseBranch string, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := SyncBaseBranch(ctx, repoPath, baseBranch); err != nil {
				log.Printf("git: periodic base-branch sync for %s: %v", repoPath, err)
			}
		}
	}
}
