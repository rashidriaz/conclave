// Command reporeview is decision 0018's pre-commit-blocking entry point:
// reviews the currently staged diff against docs/decisions/ and exits
// non-zero if it finds an undismissed contradiction. Invoked by
// .githooks/pre-commit (see that file's own CV-46 step) - see this
// package's own README for why that wiring isn't in this PR yet.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"conclave/internal/reporeview"
)

func main() {
	label := flag.String("label", "staged changes", "a short label for this run's report, e.g. a commit subject")
	cliCommand := flag.String("cli", os.Getenv("CONCLAVE_REVIEW_CLI"), "the LLM CLI to invoke (codex or claude); defaults to $CONCLAVE_REVIEW_CLI, then codex")
	flag.Parse()

	if err := run(*label, *cliCommand); err != nil {
		fmt.Fprintln(os.Stderr, "reporeview:", err)
		os.Exit(2)
	}
}

func run(label, cliCommand string) error {
	repoRoot, err := repoRoot()
	if err != nil {
		return fmt.Errorf("find repo root: %w", err)
	}

	diff, err := stagedDiff(repoRoot)
	if err != nil {
		return fmt.Errorf("read staged diff: %w", err)
	}
	if strings.TrimSpace(diff) == "" {
		fmt.Println("reporeview: nothing staged, skipping")
		return nil
	}

	reviewDir := filepath.Join(repoRoot, ".conclave-review")
	dismissalPath := filepath.Join(reviewDir, "dismissals.json")
	store, err := reporeview.LoadDismissalStore(dismissalPath)
	if err != nil {
		return fmt.Errorf("load dismissal store: %w", err)
	}

	reviewer := reporeview.CLIReviewer{Command: cliCommand, WorkDir: repoRoot}
	now := time.Now().UTC()

	report, err := reporeview.Pipeline(context.Background(), filepath.Join(repoRoot, "docs", "decisions"), diff, label, reviewer, store, now)
	if err != nil {
		return fmt.Errorf("run review pipeline: %w", err)
	}

	runID := now.Format("20060102T150405Z")
	jsonPath := filepath.Join(reviewDir, "reports", runID+".json")
	if err := report.WriteJSON(jsonPath); err != nil {
		return fmt.Errorf("write report json: %w", err)
	}
	html, err := reporeview.RenderHTML(report)
	if err != nil {
		return fmt.Errorf("render report html: %w", err)
	}
	htmlPath := filepath.Join(reviewDir, "reports", runID+".html")
	if err := os.WriteFile(htmlPath, []byte(html), 0o644); err != nil {
		return fmt.Errorf("write report html: %w", err)
	}

	if !report.Blocked() {
		fmt.Printf("reporeview: clean (%d dismissed finding(s) carried, report: %s)\n", len(report.Findings), jsonPath)
		return nil
	}

	fmt.Fprintf(os.Stderr, "reporeview: found %d undismissed finding(s) against recorded decisions - see %s\n", countUndismissed(report), htmlPath)
	for _, f := range report.Findings {
		if f.Dismissed {
			continue
		}
		fmt.Fprintf(os.Stderr, "  - %s (%s / %s): %s [id %s]\n", f.File, f.DecisionDoc, f.Section, f.Description, f.ID)
	}
	fmt.Fprintln(os.Stderr, "If a finding is a false positive, dismiss it explicitly rather than bypassing this check.")
	os.Exit(1)
	return nil
}

func countUndismissed(r reporeview.Report) int {
	n := 0
	for _, f := range r.Findings {
		if !f.Dismissed {
			n++
		}
	}
	return n
}

func repoRoot() (string, error) {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func stagedDiff(repoRoot string) (string, error) {
	cmd := exec.Command("git", "diff", "--cached", "--unified=3")
	cmd.Dir = repoRoot
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}
