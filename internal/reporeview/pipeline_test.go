package reporeview

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

type fakeReviewer struct {
	findings []Finding
	err      error
	called   bool
	gotDiff  string
}

func (f *fakeReviewer) Review(ctx context.Context, diff string, candidates []Scored) ([]Finding, error) {
	f.called = true
	f.gotDiff = diff
	return f.findings, f.err
}

func TestPipelineReportsNewFindingAsNotDismissed(t *testing.T) {
	store, _ := LoadDismissalStore(filepath.Join(t.TempDir(), "dismissals.json"))
	reviewer := &fakeReviewer{findings: []Finding{
		NewFinding("internal/db/provision.go", "0015-native-postgres-required-dependency.md", "Decision", "Reintroduces embedded Postgres."),
	}}

	report, err := Pipeline(context.Background(), "../../docs/decisions", "+ embedded postgres diff", "fix: example", reviewer, store, time.Now())
	if err != nil {
		t.Fatalf("Pipeline: %v", err)
	}
	if !reviewer.called {
		t.Fatal("reviewer was never invoked")
	}
	if len(report.Findings) != 1 || report.Findings[0].Dismissed {
		t.Fatalf("report = %+v, want exactly 1 undismissed finding", report)
	}
	if !report.Blocked() {
		t.Fatal("report with an undismissed finding should block")
	}
}

func TestPipelineRespectsAnExistingDismissal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dismissals.json")
	store, _ := LoadDismissalStore(path)

	chunks, err := ChunkDecisions("../../docs/decisions")
	if err != nil {
		t.Fatalf("ChunkDecisions: %v", err)
	}
	var decisionChunk Chunk
	for _, c := range chunks {
		if c.File == "0015-native-postgres-required-dependency.md" && c.Section == "Decision" {
			decisionChunk = c
		}
	}
	if decisionChunk.File == "" {
		t.Fatal("setup: expected decision 0015's Decision chunk to exist")
	}

	finding := NewFinding("internal/db/provision.go", decisionChunk.File, decisionChunk.Section, "Reintroduces embedded Postgres.")
	store.Dismiss(finding.ID, DecisionChunkHash(decisionChunk), "rashid.riaz@yieldwerx.com", "intentional rollback, approved", time.Now())

	reviewer := &fakeReviewer{findings: []Finding{finding}}
	report, err := Pipeline(context.Background(), "../../docs/decisions", "+ diff", "fix: example", reviewer, store, time.Now())
	if err != nil {
		t.Fatalf("Pipeline: %v", err)
	}
	if len(report.Findings) != 1 || !report.Findings[0].Dismissed {
		t.Fatalf("report = %+v, want the finding marked dismissed", report)
	}
	if report.Blocked() {
		t.Fatal("a report whose only finding is dismissed should not block")
	}
}

func TestPipelineResurfacesAFindingWhenItsDecisionChunkChanged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dismissals.json")
	store, _ := LoadDismissalStore(path)

	finding := NewFinding("a.go", "0015-native-postgres-required-dependency.md", "Decision", "Reintroduces embedded Postgres.")
	// Dismiss against a hash that does NOT match the real, current chunk
	// content - simulating that decision 0015's Decision section has
	// since been edited.
	store.Dismiss(finding.ID, "stale-hash-from-before-the-doc-changed", "someone", "approved previously", time.Now())

	reviewer := &fakeReviewer{findings: []Finding{finding}}
	report, err := Pipeline(context.Background(), "../../docs/decisions", "+ diff", "fix: example", reviewer, store, time.Now())
	if err != nil {
		t.Fatalf("Pipeline: %v", err)
	}
	if len(report.Findings) != 1 || report.Findings[0].Dismissed {
		t.Fatalf("report = %+v, want the finding treated as new since its decision chunk changed", report)
	}
	if !report.Blocked() {
		t.Fatal("a resurfaced finding should block")
	}
}

func TestPipelinePassesTheActualDiffToTheReviewer(t *testing.T) {
	store, _ := LoadDismissalStore(filepath.Join(t.TempDir(), "dismissals.json"))
	reviewer := &fakeReviewer{}
	_, err := Pipeline(context.Background(), "../../docs/decisions", "+ exact diff text", "fix: example", reviewer, store, time.Now())
	if err != nil {
		t.Fatalf("Pipeline: %v", err)
	}
	if reviewer.gotDiff != "+ exact diff text" {
		t.Fatalf("reviewer got diff %q, want %q", reviewer.gotDiff, "+ exact diff text")
	}
}

func TestPipelineCleanRunDoesNotBlock(t *testing.T) {
	store, _ := LoadDismissalStore(filepath.Join(t.TempDir(), "dismissals.json"))
	reviewer := &fakeReviewer{}
	report, err := Pipeline(context.Background(), "../../docs/decisions", "+ harmless diff", "fix: example", reviewer, store, time.Now())
	if err != nil {
		t.Fatalf("Pipeline: %v", err)
	}
	if report.Blocked() {
		t.Fatal("a clean run (no findings) should not block")
	}
}
