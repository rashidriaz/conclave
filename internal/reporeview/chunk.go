// Package reporeview is CV-46's vertical slice (decision 0018): chunking
// docs/decisions/ and ranking chunks against a diff by embedding
// similarity, reusing internal/retrieval's embedder rather than inventing
// a second one. This slice validates the retrieval-quality assumption
// only - no hook wiring, no dismissal store, no LLM call yet.
package reporeview

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Chunk is one section of one decision doc: the smallest unit this
// package ranks against a diff.
type Chunk struct {
	File    string // base filename, e.g. "0015-native-postgres-required-dependency.md"
	Title   string // the doc's own H1 title, without the leading "# "
	Section string // the "## " heading this chunk is under (e.g. "Decision"), or "" for text before the first "## "
	Content string
}

var h1Pattern = regexp.MustCompile(`^#\s+(.+)$`)
var h2Pattern = regexp.MustCompile(`^##\s+(.+)$`)

// ChunkDecisions reads every *.md file directly under dir and splits each
// into one Chunk per "## " section (plus a leading chunk for any text
// before the first "## ", typically empty once a doc's single H1 and
// blank line are stripped). Non-.md entries and subdirectories are
// skipped.
func ChunkDecisions(dir string) ([]Chunk, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read decisions dir: %w", err)
	}

	var chunks []Chunk
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", e.Name(), err)
		}
		chunks = append(chunks, chunkOneDoc(e.Name(), string(raw))...)
	}
	return chunks, nil
}

func chunkOneDoc(filename, content string) []Chunk {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")

	var title string
	var out []Chunk
	var section string
	var body []string

	flush := func() {
		text := strings.TrimSpace(strings.Join(body, "\n"))
		if text == "" {
			return
		}
		out = append(out, Chunk{File: filename, Title: title, Section: section, Content: text})
		body = nil
	}

	for _, line := range lines {
		if m := h1Pattern.FindStringSubmatch(line); m != nil && title == "" {
			title = strings.TrimSpace(m[1])
			continue
		}
		if m := h2Pattern.FindStringSubmatch(line); m != nil {
			flush()
			section = strings.TrimSpace(m[1])
			continue
		}
		body = append(body, line)
	}
	flush()
	return out
}
