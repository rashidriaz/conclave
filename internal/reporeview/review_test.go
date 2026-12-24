package reporeview

import (
	"context"
	"strings"
	"testing"
)

func TestParseCLIFindingsParsesWellFormedArray(t *testing.T) {
	raw := []byte(`[{"file": "internal/db/provision.go", "decisionDoc": "0015-x.md", "section": "Decision", "description": "Reintroduces embedded Postgres."}]`)
	findings, err := parseCLIFindings(raw)
	if err != nil {
		t.Fatalf("parseCLIFindings: %v", err)
	}
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want 1", len(findings))
	}
	if findings[0].File != "internal/db/provision.go" || findings[0].ID == "" {
		t.Fatalf("finding = %+v, missing expected fields or id", findings[0])
	}
}

func TestParseCLIFindingsReturnsNilForEmptyArray(t *testing.T) {
	findings, err := parseCLIFindings([]byte(`[]`))
	if err != nil {
		t.Fatalf("parseCLIFindings: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("got %d findings for an empty array, want 0", len(findings))
	}
}

func TestParseCLIFindingsReturnsNilForEmptyInput(t *testing.T) {
	findings, err := parseCLIFindings([]byte(""))
	if err != nil {
		t.Fatalf("parseCLIFindings: %v", err)
	}
	if findings != nil {
		t.Fatalf("got %v for empty input, want nil", findings)
	}
}

func TestParseCLIFindingsErrorsOnMalformedJSON(t *testing.T) {
	_, err := parseCLIFindings([]byte("not json at all"))
	if err == nil {
		t.Fatal("expected an error for malformed CLI output, got nil")
	}
}

func TestBuildReviewPromptIncludesDiffAndCandidates(t *testing.T) {
	candidates := []Scored{
		{Chunk: Chunk{File: "0015-x.md", Section: "Decision", Content: "Native Postgres is required."}, Score: 0.9},
	}
	prompt := buildReviewPrompt("+ some diff line", candidates)

	if !strings.Contains(prompt, "0015-x.md") {
		t.Fatal("prompt missing the candidate decision's file name")
	}
	if !strings.Contains(prompt, "Native Postgres is required.") {
		t.Fatal("prompt missing the candidate decision's content")
	}
	if !strings.Contains(prompt, "+ some diff line") {
		t.Fatal("prompt missing the diff under review")
	}
	if !strings.Contains(prompt, "JSON array") {
		t.Fatal("prompt doesn't require a parseable JSON response")
	}
}

func TestCLIReviewerReviewReturnsNilForEmptyDiffWithoutInvokingCLI(t *testing.T) {
	// Command "this-binary-does-not-exist" would fail cmd.Run if Review
	// ever tried to invoke it - proves the early return actually skips
	// the subprocess instead of merely returning no findings by luck.
	r := CLIReviewer{Command: "this-binary-does-not-exist"}
	findings, err := r.Review(context.Background(), "", []Scored{{Chunk: Chunk{File: "x.md"}}})
	if err != nil {
		t.Fatalf("Review with empty diff: %v", err)
	}
	if findings != nil {
		t.Fatalf("got %v, want nil", findings)
	}
}

func TestCLIReviewerReviewReturnsNilForNoCandidatesWithoutInvokingCLI(t *testing.T) {
	r := CLIReviewer{Command: "this-binary-does-not-exist"}
	findings, err := r.Review(context.Background(), "+ diff", nil)
	if err != nil {
		t.Fatalf("Review with no candidates: %v", err)
	}
	if findings != nil {
		t.Fatalf("got %v, want nil", findings)
	}
}
