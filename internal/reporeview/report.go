package reporeview

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ReportedFinding is one Finding as it appeared in a specific run, with
// whether it was already dismissed at the time the run checked.
type ReportedFinding struct {
	Finding
	Dismissed bool `json:"dismissed"`
}

// Report is one complete review run's record: committed under
// .conclave-review/reports/ (decision 0018, resolved to shared/committed
// per the user's wish to keep a durable, cross-session review history
// rather than a per-machine one - see decision 0022's follow-up note).
type Report struct {
	RunAt         time.Time         `json:"runAt"`
	CommitSubject string            `json:"commitSubject"`
	Findings      []ReportedFinding `json:"findings"`
}

// Blocked reports whether this run should block the commit: true when at
// least one finding is new (not dismissed).
func (r Report) Blocked() bool {
	for _, f := range r.Findings {
		if !f.Dismissed {
			return true
		}
	}
	return false
}

// WriteJSON writes r as indented JSON to path, creating parent
// directories as needed.
func (r Report) WriteJSON(path string) error {
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal report: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create report dir: %w", err)
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

// ReadReportJSON reads a Report previously written by WriteJSON - used to
// re-render any stored run's HTML on demand without re-running the review.
func ReadReportJSON(path string) (Report, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Report{}, fmt.Errorf("read report %s: %w", path, err)
	}
	var r Report
	if err := json.Unmarshal(raw, &r); err != nil {
		return Report{}, fmt.Errorf("parse report %s: %w", path, err)
	}
	return r, nil
}

var reportHTMLTemplate = template.Must(template.New("report").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Repo-review: {{.CommitSubject}}</title>
<style>
body { font-family: system-ui, sans-serif; max-width: 72ch; margin: 2rem auto; color: #1a1a1a; }
h1 { font-size: 1.1rem; }
.finding { border-left: 3px solid #c0392b; padding: 0.5rem 1rem; margin: 1rem 0; background: #fdf3f2; }
.finding.dismissed { border-left-color: #999; background: #f4f4f4; opacity: 0.7; }
.meta { color: #666; font-size: 0.85rem; }
.clean { color: #1e7e34; }
</style>
</head>
<body>
<h1>Repo review — {{.CommitSubject}}</h1>
<p class="meta">Run at {{.RunAt}}</p>
{{if not .Findings}}
<p class="clean">No findings.</p>
{{else}}
{{range .Findings}}
<div class="finding{{if .Dismissed}} dismissed{{end}}">
  <strong>{{.DecisionDoc}} — {{.Section}}</strong>{{if .Dismissed}} <em>(dismissed)</em>{{end}}
  <p>{{.Description}}</p>
  <p class="meta">File: {{.File}} · Finding id: {{.ID}}</p>
</div>
{{end}}
{{end}}
</body>
</html>
`))

// RenderHTML renders r as a standalone HTML document.
func RenderHTML(r Report) (string, error) {
	var b strings.Builder
	if err := reportHTMLTemplate.Execute(&b, r); err != nil {
		return "", fmt.Errorf("render report html: %w", err)
	}
	return b.String(), nil
}
