package reporeview

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Reviewer asks whether diff contradicts, reverses, or drifts from any of
// the retrieved decisions, and returns what it found. This is an
// intentional seam (CLAUDE.local.md Part A rule 24): the only
// implementation that matters is CLIReviewer, which shells out to a real
// LLM CLI - an external, slow, non-deterministic dependency this package
// isolates behind an interface so everything else here stays unit
// testable with a fake.
type Reviewer interface {
	Review(ctx context.Context, diff string, candidates []Scored) ([]Finding, error)
}

// cliFinding is the wire shape the CLI prompt asks the model to emit -
// kept separate from Finding because Finding.ID is this package's own
// derived value, never something an LLM should invent.
type cliFinding struct {
	File        string `json:"file"`
	DecisionDoc string `json:"decisionDoc"`
	Section     string `json:"section"`
	Description string `json:"description"`
}

// reviewTimeout bounds how long a single CLI review call may run, so a
// hung subprocess can't block a commit indefinitely.
const reviewTimeout = 3 * time.Minute

// CLIReviewer shells out to the configured CLI (decision 0018: "the
// active claude/codex CLI, same pattern as the existing Codex-review-loop
// skill") non-interactively, read-only, and parses its structured JSON
// verdict.
type CLIReviewer struct {
	// Command is the CLI binary to invoke, e.g. "codex" or "claude".
	// Defaults to "codex" when empty.
	Command string
	// WorkDir is the directory the CLI runs in (needed for e.g. codex's
	// own repo/sandbox checks). Defaults to the current directory when
	// empty.
	WorkDir string
}

func (c CLIReviewer) command() string {
	if c.Command != "" {
		return c.Command
	}
	return "codex"
}

func (c CLIReviewer) workDir() string {
	if c.WorkDir != "" {
		return c.WorkDir
	}
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return "."
}

// Review asks the CLI to compare diff against candidates and report any
// contradiction as a JSON array. A model that finds nothing returns an
// empty array, not prose - the prompt requires this so output parses
// unattended, the same requirement the Codex-review-loop skill places on
// its own verdict line. The prompt is piped to the CLI over stdin ("-"),
// never passed as a trailing argv argument: a real diff plus five decision
// chunks routinely exceeds Windows' ~8191-char CreateProcess command-line
// limit, which failed with "The command line is too long" the first time
// this ran for real against a non-trivial commit.
func (c CLIReviewer) Review(ctx context.Context, diff string, candidates []Scored) ([]Finding, error) {
	if strings.TrimSpace(diff) == "" || len(candidates) == 0 {
		return nil, nil
	}

	ctx, cancel := context.WithTimeout(ctx, reviewTimeout)
	defer cancel()

	prompt := buildReviewPrompt(diff, candidates)

	outFile, err := os.CreateTemp("", "reporeview-verdict-*.json")
	if err != nil {
		return nil, fmt.Errorf("create verdict scratch file: %w", err)
	}
	outPath := outFile.Name()
	outFile.Close()
	defer os.Remove(outPath)

	cmd := exec.CommandContext(ctx, c.command(), "exec", "--skip-git-repo-check", "-s", "read-only", "-o", outPath, "-")
	cmd.Dir = c.workDir()
	cmd.Stdin = strings.NewReader(prompt)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("run %s: %w (stderr: %s)", c.command(), err, stderr.String())
	}

	raw, err := os.ReadFile(outPath)
	if err != nil {
		return nil, fmt.Errorf("read verdict file: %w", err)
	}
	return parseCLIFindings(raw)
}

func buildReviewPrompt(diff string, candidates []Scored) string {
	var b strings.Builder
	b.WriteString("You are reviewing a git diff against this repo's own recorded architecture decisions.\n")
	b.WriteString("Decide whether the diff contradicts, silently reverses, or drifts from any decision below.\n")
	b.WriteString("Do not invent new requirements or comment on style - only flag an actual contradiction with a decision shown here.\n\n")
	b.WriteString("## Candidate decisions (most relevant first)\n\n")
	for _, s := range candidates {
		fmt.Fprintf(&b, "### %s — %s\n%s\n\n", s.Chunk.File, s.Chunk.Section, s.Chunk.Content)
	}
	b.WriteString("## Diff under review\n\n```\n")
	b.WriteString(diff)
	b.WriteString("\n```\n\n")
	b.WriteString("Respond with ONLY a JSON array (no prose, no markdown fence) of objects shaped exactly like:\n")
	b.WriteString(`[{"file": "path/in/diff.go", "decisionDoc": "0015-....md", "section": "Decision", "description": "one-line explanation"}]`)
	b.WriteString("\nReturn [] if nothing contradicts any decision shown.\n")
	return b.String()
}

func parseCLIFindings(raw []byte) ([]Finding, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, nil
	}

	var cliFindings []cliFinding
	if err := json.Unmarshal(trimmed, &cliFindings); err != nil {
		return nil, fmt.Errorf("parse CLI verdict as JSON: %w (raw: %s)", err, truncate(string(trimmed), 500))
	}

	findings := make([]Finding, 0, len(cliFindings))
	for _, f := range cliFindings {
		findings = append(findings, NewFinding(f.File, f.DecisionDoc, f.Section, f.Description))
	}
	return findings, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
