package git

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestSyncBaseBranchFastForwardsFromOrigin(t *testing.T) {
	ctx := context.Background()
	origin := newTestRepo(t)

	clonePath := filepath.Join(t.TempDir(), "clone")
	if _, err := run(ctx, t.TempDir(), "git", "clone", origin, clonePath); err != nil {
		t.Fatalf("clone: %v", err)
	}

	hasUpstream, err := hasRemote(ctx, clonePath, "upstream")
	if err != nil {
		t.Fatalf("hasRemote: %v", err)
	}
	if hasUpstream {
		t.Fatal("fresh clone should have no upstream remote")
	}

	if err := os.WriteFile(filepath.Join(origin, "new.txt"), []byte("new"), 0o644); err != nil {
		t.Fatalf("write new file in origin: %v", err)
	}
	if _, err := run(ctx, origin, "git", "add", "new.txt"); err != nil {
		t.Fatalf("add in origin: %v", err)
	}
	if _, err := run(ctx, origin, "git", "commit", "-m", "add new.txt"); err != nil {
		t.Fatalf("commit in origin: %v", err)
	}

	if err := SyncBaseBranch(ctx, clonePath, "main"); err != nil {
		t.Fatalf("SyncBaseBranch: %v", err)
	}

	if _, err := os.Stat(filepath.Join(clonePath, "new.txt")); err != nil {
		t.Fatalf("expected the clone to have fast-forwarded in origin's new commit: %v", err)
	}
}
