package git

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// newTestRepo creates a real git repo in a temp dir with one commit on
// main, so worktree/branch operations have something real to act on.
func newTestRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()

	for _, args := range [][]string{
		{"init", "-b", "main"},
		{"config", "user.email", "test@example.com"},
		{"config", "user.name", "Test"},
	} {
		if _, err := run(ctx, dir, "git", args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}

	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("hello"), 0o644); err != nil {
		t.Fatalf("write README: %v", err)
	}
	if _, err := run(ctx, dir, "git", "add", "README.md"); err != nil {
		t.Fatalf("git add: %v", err)
	}
	if _, err := run(ctx, dir, "git", "commit", "-m", "initial"); err != nil {
		t.Fatalf("git commit: %v", err)
	}

	return dir
}

func TestEnsureWorktreeCreatesNewBranchFromBase(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)
	worktreePath := filepath.Join(t.TempDir(), "wt")

	if err := EnsureWorktree(ctx, repo, worktreePath, "feature/x", "main"); err != nil {
		t.Fatalf("EnsureWorktree: %v", err)
	}

	if _, err := os.Stat(filepath.Join(worktreePath, "README.md")); err != nil {
		t.Fatalf("expected worktree to contain README.md from base branch: %v", err)
	}

	exists, err := branchExists(ctx, repo, "feature/x")
	if err != nil {
		t.Fatalf("branchExists: %v", err)
	}
	if !exists {
		t.Fatal("expected feature/x to exist after EnsureWorktree")
	}
}

func TestEnsureWorktreeIsIdempotent(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)
	worktreePath := filepath.Join(t.TempDir(), "wt")

	if err := EnsureWorktree(ctx, repo, worktreePath, "feature/x", "main"); err != nil {
		t.Fatalf("first EnsureWorktree: %v", err)
	}
	if err := EnsureWorktree(ctx, repo, worktreePath, "feature/x", "main"); err != nil {
		t.Fatalf("second EnsureWorktree (should be a no-op): %v", err)
	}
}

func TestRemoveWorktreeDeletesBranchWhenAsked(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)
	worktreePath := filepath.Join(t.TempDir(), "wt")

	if err := EnsureWorktree(ctx, repo, worktreePath, "feature/x", "main"); err != nil {
		t.Fatalf("EnsureWorktree: %v", err)
	}
	if err := RemoveWorktree(ctx, repo, worktreePath, false, true, "feature/x"); err != nil {
		t.Fatalf("RemoveWorktree: %v", err)
	}

	if _, err := os.Stat(worktreePath); !os.IsNotExist(err) {
		t.Fatalf("expected worktree dir to be gone, stat err: %v", err)
	}
	exists, err := branchExists(ctx, repo, "feature/x")
	if err != nil {
		t.Fatalf("branchExists: %v", err)
	}
	if exists {
		t.Fatal("expected feature/x to be deleted")
	}
}

func TestRemoveWorktreeRefusesUncommittedChangesWithoutForce(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)
	worktreePath := filepath.Join(t.TempDir(), "wt")

	if err := EnsureWorktree(ctx, repo, worktreePath, "feature/x", "main"); err != nil {
		t.Fatalf("EnsureWorktree: %v", err)
	}
	// An uncommitted change in the worktree - the work a crashed/killed run
	// never got to commit.
	if err := os.WriteFile(filepath.Join(worktreePath, "uncommitted.txt"), []byte("in progress"), 0o644); err != nil {
		t.Fatalf("write uncommitted file: %v", err)
	}

	if err := RemoveWorktree(ctx, repo, worktreePath, false, false, "feature/x"); err == nil {
		t.Fatal("expected RemoveWorktree to refuse removing a worktree with uncommitted changes")
	}

	if _, err := os.Stat(filepath.Join(worktreePath, "uncommitted.txt")); err != nil {
		t.Fatalf("uncommitted file should still exist after a refused removal: %v", err)
	}
}

func TestRemoveWorktreeForceDiscardsUncommittedChanges(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)
	worktreePath := filepath.Join(t.TempDir(), "wt")

	if err := EnsureWorktree(ctx, repo, worktreePath, "feature/x", "main"); err != nil {
		t.Fatalf("EnsureWorktree: %v", err)
	}
	if err := os.WriteFile(filepath.Join(worktreePath, "uncommitted.txt"), []byte("in progress"), 0o644); err != nil {
		t.Fatalf("write uncommitted file: %v", err)
	}

	if err := RemoveWorktree(ctx, repo, worktreePath, true, false, "feature/x"); err != nil {
		t.Fatalf("RemoveWorktree with force: %v", err)
	}

	if _, err := os.Stat(worktreePath); !os.IsNotExist(err) {
		t.Fatalf("expected worktree dir to be gone, stat err: %v", err)
	}
}
