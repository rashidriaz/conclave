package git

import "sync"

// ActiveRunRegistry tracks which repo paths currently have a run using a
// shared (non-isolated) worktree, so a second concurrent run against the
// same repo can be warned and offered an isolated worktree instead of
// silently racing the first run's working tree.
//
// Known gap: this is purely in-memory and process-local. A crash or restart
// silently forgets every claim here - not a stuck-lock problem (nothing needs
// releasing), but it also means a shared worktree a killed run left mid-operation
// (partial/uncommitted state) is NOT detected as unsafe to reuse; a new run can
// TryAcquire it straight away. Fine while every run is isolated by default; revisit
// with a DB-backed claim + startup sweep before shared worktrees are the common case.
type ActiveRunRegistry struct {
	mu     sync.Mutex
	active map[string]bool
}

// NewActiveRunRegistry returns an empty registry.
func NewActiveRunRegistry() *ActiveRunRegistry {
	return &ActiveRunRegistry{active: make(map[string]bool)}
}

// TryAcquire claims repoPath for a shared-worktree run. It always
// succeeds without needing Release when isolated is true, since an
// isolated run gets its own worktree and never conflicts with another run
// against the same repoPath. For a non-isolated run it returns false if
// another non-isolated run against repoPath is already active - the
// caller should warn the user and offer an isolated worktree instead of
// proceeding. The caller must call Release when a run it acquired ends.
func (r *ActiveRunRegistry) TryAcquire(repoPath string, isolated bool) bool {
	if isolated {
		return true
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.active[repoPath] {
		return false
	}
	r.active[repoPath] = true
	return true
}

// Release frees repoPath for its next shared-worktree run. Releasing a
// repoPath that was never acquired, or an isolated run's repoPath (which
// never needed acquiring), is a no-op.
func (r *ActiveRunRegistry) Release(repoPath string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.active, repoPath)
}
