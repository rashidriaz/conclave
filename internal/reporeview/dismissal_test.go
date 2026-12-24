package reporeview

import (
	"path/filepath"
	"testing"
	"time"
)

func TestLoadDismissalStoreReturnsEmptyWhenFileMissing(t *testing.T) {
	s, err := LoadDismissalStore(filepath.Join(t.TempDir(), "dismissals.json"))
	if err != nil {
		t.Fatalf("LoadDismissalStore: %v", err)
	}
	if s.IsDismissed("anything", "hash") {
		t.Fatal("a fresh store reported something as dismissed")
	}
}

func TestDismissSaveAndReloadRoundTrips(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dismissals.json")
	when := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)

	s, err := LoadDismissalStore(path)
	if err != nil {
		t.Fatalf("LoadDismissalStore: %v", err)
	}
	s.Dismiss("finding-1", "decision-hash-a", "rashid.riaz@yieldwerx.com", "intentional, not a real contradiction", when)
	if err := s.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	reloaded, err := LoadDismissalStore(path)
	if err != nil {
		t.Fatalf("LoadDismissalStore (reload): %v", err)
	}
	if !reloaded.IsDismissed("finding-1", "decision-hash-a") {
		t.Fatal("dismissal did not survive a save/reload round trip")
	}
}

func TestIsDismissedIsFalseWhenDecisionChunkChangedSinceDismissal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dismissals.json")
	s, _ := LoadDismissalStore(path)
	s.Dismiss("finding-1", "old-hash", "someone", "fine at the time", time.Now())

	if s.IsDismissed("finding-1", "new-hash") {
		t.Fatal("a finding was still treated as dismissed after its decision chunk's content changed")
	}
}

func TestDismissOverwritesAPriorDismissalOfTheSameFinding(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dismissals.json")
	s, _ := LoadDismissalStore(path)
	s.Dismiss("finding-1", "hash-a", "alice", "first reason", time.Now())
	s.Dismiss("finding-1", "hash-b", "bob", "second reason", time.Now())

	if s.IsDismissed("finding-1", "hash-a") {
		t.Fatal("stale dismissal (hash-a) still matched after being overwritten")
	}
	if !s.IsDismissed("finding-1", "hash-b") {
		t.Fatal("the latest dismissal (hash-b) was not recorded")
	}
}

func TestSaveProducesStableKeyOrderAcrossRuns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dismissals.json")
	s, _ := LoadDismissalStore(path)
	s.Dismiss("zzz", "h1", "a", "r1", time.Now())
	s.Dismiss("aaa", "h2", "a", "r2", time.Now())
	if err := s.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	first, err := readFileString(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}

	reloaded, _ := LoadDismissalStore(path)
	if err := reloaded.Save(); err != nil {
		t.Fatalf("Save (second): %v", err)
	}
	second, err := readFileString(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if first != second {
		t.Fatal("saving the same dismissals twice produced a different file - key order isn't stable")
	}
}

func TestDecisionChunkHashChangesWhenContentChanges(t *testing.T) {
	a := Chunk{File: "0015-x.md", Section: "Decision", Content: "original text"}
	b := a
	b.Content = "edited text"
	if DecisionChunkHash(a) == DecisionChunkHash(b) {
		t.Fatal("hash did not change when chunk content changed")
	}
}
