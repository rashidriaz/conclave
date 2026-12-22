package git

import "testing"

func TestActiveRunRegistrySharedRunsConflict(t *testing.T) {
	r := NewActiveRunRegistry()

	if !r.TryAcquire("/repo", false) {
		t.Fatal("first shared-worktree acquire should succeed")
	}
	if r.TryAcquire("/repo", false) {
		t.Fatal("second shared-worktree acquire against the same repo should fail while the first is active")
	}

	r.Release("/repo")
	if !r.TryAcquire("/repo", false) {
		t.Fatal("acquire should succeed again after Release")
	}
}

func TestActiveRunRegistryIsolatedRunsNeverConflict(t *testing.T) {
	r := NewActiveRunRegistry()

	if !r.TryAcquire("/repo", true) {
		t.Fatal("isolated acquire should always succeed")
	}
	if !r.TryAcquire("/repo", true) {
		t.Fatal("a second isolated acquire against the same repo should also succeed")
	}
	if !r.TryAcquire("/repo", false) {
		t.Fatal("a shared acquire should succeed too, since no shared run has claimed the repo")
	}
}
