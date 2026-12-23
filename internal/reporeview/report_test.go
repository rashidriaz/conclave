package reporeview

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReportBlockedIsTrueWhenAnyFindingIsUndismissed(t *testing.T) {
	r := Report{Findings: []ReportedFinding{
		{Finding: NewFinding("a.go", "0015-x.md", "Decision", "desc"), Dismissed: true},
		{Finding: NewFinding("b.go", "0016-y.md", "Decision", "desc"), Dismissed: false},
	}}
	if !r.Blocked() {
		t.Fatal("report with one undismissed finding should block")
	}
}

func TestReportBlockedIsFalseWhenAllFindingsDismissedOrEmpty(t *testing.T) {
	allDismissed := Report{Findings: []ReportedFinding{
		{Finding: NewFinding("a.go", "0015-x.md", "Decision", "desc"), Dismissed: true},
	}}
	if allDismissed.Blocked() {
		t.Fatal("report with every finding dismissed should not block")
	}

	empty := Report{}
	if empty.Blocked() {
		t.Fatal("report with no findings should not block")
	}
}

func TestReportJSONRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reports", "run-1.json")
	r := Report{
		RunAt:         time.Date(2026, 12, 24, 9, 30, 0, 0, time.UTC),
		CommitSubject: "fix(db): CV-99 example",
		Findings: []ReportedFinding{
			{Finding: NewFinding("a.go", "0015-x.md", "Decision", "desc"), Dismissed: false},
		},
	}
	if err := r.WriteJSON(path); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}

	reloaded, err := ReadReportJSON(path)
	if err != nil {
		t.Fatalf("ReadReportJSON: %v", err)
	}
	if reloaded.CommitSubject != r.CommitSubject || len(reloaded.Findings) != 1 {
		t.Fatalf("round-tripped report = %+v, want match for %+v", reloaded, r)
	}
	if !reloaded.RunAt.Equal(r.RunAt) {
		t.Fatalf("RunAt = %v, want %v", reloaded.RunAt, r.RunAt)
	}
}

func TestRenderHTMLIncludesFindingsAndEscapesContent(t *testing.T) {
	r := Report{
		CommitSubject: "fix: <script>alert(1)</script>",
		Findings: []ReportedFinding{
			{Finding: NewFinding("a.go", "0015-x.md", "Decision", "a contradiction"), Dismissed: false},
		},
	}
	html, err := RenderHTML(r)
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	if !strings.Contains(html, "a contradiction") {
		t.Fatal("rendered HTML is missing the finding's description")
	}
	if !strings.Contains(html, "0015-x.md") {
		t.Fatal("rendered HTML is missing the finding's decision doc")
	}
	if strings.Contains(html, "<script>alert(1)</script>") {
		t.Fatal("rendered HTML did not escape a commit subject containing markup - XSS risk if this is ever opened from an untrusted source")
	}
}

func TestRenderHTMLReportsCleanWhenNoFindings(t *testing.T) {
	html, err := RenderHTML(Report{CommitSubject: "chore: nothing to see"})
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	if !strings.Contains(html, "No findings") {
		t.Fatal("a clean report's HTML didn't say so")
	}
}
