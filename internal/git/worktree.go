package git

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// branchExists reports whether branch exists in repoPath (locally).
func branchExists(ctx context.Context, repoPath, branch string) (bool, error) {
	_, err := run(ctx, repoPath, "git", "rev-parse", "--verify", "refs/heads/"+branch)
	if err == nil {
		return true, nil
	}
	var exitErr interface{ ExitCode() int }
	if errors.As(err, &exitErr) {
		return false, nil
	}
	return false, err
}

// isWorktree reports whether worktreePath is already a registered git
// worktree, by checking for the ".git" file worktree creation leaves
// behind (a worktree's ".git" is a file pointing at the main repo's
// worktrees/<name> directory, unlike a real clone's ".git" directory).
// This avoids string-matching git's own path output against
// worktreePath, which git and Go can represent differently on Windows
// (short "RASHID~1" vs. long "rashid.riaz" form of the same directory).
func isWorktree(worktreePath string) bool {
	info, err := os.Stat(filepath.Join(worktreePath, ".git"))
	return err == nil && !info.IsDir()
}

// EnsureWorktree creates worktreePath as a worktree of repoPath on branch,
// creating branch from baseBranch if branch does not already exist (a
// resumed run reuses its existing branch rather than resetting it). It is
// a no-op if worktreePath already looks like a worktree.
func EnsureWorktree(ctx context.Context, repoPath, worktreePath, branch, baseBranch string) error {
	if isWorktree(worktreePath) {
		return nil
	}

	exists, err := branchExists(ctx, repoPath, branch)
	if err != nil {
		return fmt.Errorf("check branch %s: %w", branch, err)
	}

	var args []string
	if exists {
		args = []string{"worktree", "add", worktreePath, branch}
	} else {
		args = []string{"worktree", "add", "-b", branch, worktreePath, baseBranch}
	}
	if _, err := run(ctx, repoPath, "git", args...); err != nil {
		return fmt.Errorf("create worktree: %w", err)
	}
	return nil
}

// RemoveWorktree removes worktreePath from repoPath, and deletes branch
// too if deleteBranch is true (once its PR has merged, say). It does not
// fail if worktreePath is already gone.
//
// Unless force is true, it refuses to remove a worktree that has
// uncommitted changes (checked via `git status --porcelain`) instead of
// silently discarding them - a run that "finished" without everything
// committed must not lose that work just because cleanup ran. force
// removes unconditionally, same as git's own --force flag, for a caller
// that has already decided the work there is disposable.
func RemoveWorktree(ctx context.Context, repoPath, worktreePath string, force, deleteBranch bool, branch string) error {
	if !force && isWorktree(worktreePath) {
		status, err := run(ctx, worktreePath, "git", "status", "--porcelain")
		if err != nil {
			return fmt.Errorf("check worktree status before removing %s: %w", worktreePath, err)
		}
		if status != "" {
			return fmt.Errorf("worktree %s has uncommitted changes, refusing to remove (pass force to discard them):\n%s", worktreePath, status)
		}
	}

	args := []string{"worktree", "remove", worktreePath}
	if force {
		args = append(args, "--force")
	}
	if _, err := run(ctx, repoPath, "git", args...); err != nil {
		return fmt.Errorf("remove worktree: %w", err)
	}
	if deleteBranch {
		if _, err := run(ctx, repoPath, "git", "branch", "-D", branch); err != nil {
			return fmt.Errorf("delete branch %s: %w", branch, err)
		}
	}
	return nil
}
