package reporeview

import "testing"

func TestNewFindingIsStableAcrossRepeatedCalls(t *testing.T) {
	a := NewFinding("internal/db/provision.go", "0015-native-postgres-required-dependency.md", "Decision", "Reintroduces embedded Postgres self-provisioning.")
	b := NewFinding("internal/db/provision.go", "0015-native-postgres-required-dependency.md", "Decision", "Reintroduces embedded Postgres self-provisioning.")
	if a.ID != b.ID {
		t.Fatalf("same inputs produced different ids: %q vs %q", a.ID, b.ID)
	}
}

func TestNewFindingIDIgnoresDescriptionWhitespaceAndCase(t *testing.T) {
	a := NewFinding("f.go", "0015-x.md", "Decision", "Reintroduces embedded Postgres.")
	b := NewFinding("f.go", "0015-x.md", "Decision", "  reintroduces   EMBEDDED Postgres.  ")
	if a.ID != b.ID {
		t.Fatalf("ids differed for descriptions that only differ in whitespace/case: %q vs %q", a.ID, b.ID)
	}
}

func TestNewFindingIDDiffersWhenDescriptionGenuinelyDiffers(t *testing.T) {
	a := NewFinding("f.go", "0015-x.md", "Decision", "Reintroduces embedded Postgres.")
	b := NewFinding("f.go", "0015-x.md", "Decision", "Adds a new SQL table with no decision.")
	if a.ID == b.ID {
		t.Fatal("genuinely different findings on the same file/doc/section collided to the same id")
	}
}

func TestNewFindingIDDiffersByFileDocOrSection(t *testing.T) {
	base := NewFinding("f.go", "0015-x.md", "Decision", "same text")
	byFile := NewFinding("g.go", "0015-x.md", "Decision", "same text")
	byDoc := NewFinding("f.go", "0016-y.md", "Decision", "same text")
	bySection := NewFinding("f.go", "0015-x.md", "Context", "same text")
	if base.ID == byFile.ID || base.ID == byDoc.ID || base.ID == bySection.ID {
		t.Fatal("changing file, decision doc, or section alone did not change the id")
	}
}
