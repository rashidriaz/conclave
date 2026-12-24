package reporeview

import "testing"

func TestChunkOneDocSplitsByH2Headers(t *testing.T) {
	doc := "# 0099 - Example decision\n\n" +
		"## Context\n\n" +
		"Some context text.\n\n" +
		"## Decision\n\n" +
		"The actual decision.\n" +
		"Second line.\n\n" +
		"## Consequences\n\n" +
		"What follows.\n"

	chunks := chunkOneDoc("0099-example.md", doc)

	if len(chunks) != 3 {
		t.Fatalf("got %d chunks, want 3 (Context, Decision, Consequences), got %+v", len(chunks), chunks)
	}
	want := []struct {
		section, content string
	}{
		{"Context", "Some context text."},
		{"Decision", "The actual decision.\nSecond line."},
		{"Consequences", "What follows."},
	}
	for i, w := range want {
		if chunks[i].Title != "0099 - Example decision" {
			t.Fatalf("chunk %d title = %q, want %q", i, chunks[i].Title, "0099 - Example decision")
		}
		if chunks[i].Section != w.section {
			t.Fatalf("chunk %d section = %q, want %q", i, chunks[i].Section, w.section)
		}
		if chunks[i].Content != w.content {
			t.Fatalf("chunk %d content = %q, want %q", i, chunks[i].Content, w.content)
		}
	}
}

func TestChunkOneDocDropsEmptySections(t *testing.T) {
	doc := "# Title\n\n## Context\n\n## Decision\n\nReal content.\n"
	chunks := chunkOneDoc("x.md", doc)
	if len(chunks) != 1 {
		t.Fatalf("got %d chunks, want 1 (empty Context section dropped), got %+v", len(chunks), chunks)
	}
	if chunks[0].Section != "Decision" {
		t.Fatalf("surviving chunk section = %q, want Decision", chunks[0].Section)
	}
}

func TestChunkOneDocHandlesNoH1(t *testing.T) {
	doc := "## Context\n\nNo title line before this.\n"
	chunks := chunkOneDoc("x.md", doc)
	if len(chunks) != 1 || chunks[0].Title != "" {
		t.Fatalf("chunks = %+v, want one chunk with empty Title", chunks)
	}
}

func TestChunkDecisionsReadsRealDecisionsDirectory(t *testing.T) {
	chunks, err := ChunkDecisions("../../docs/decisions")
	if err != nil {
		t.Fatalf("ChunkDecisions: %v", err)
	}
	if len(chunks) == 0 {
		t.Fatal("got 0 chunks from the real docs/decisions directory - chunking found nothing")
	}

	var found bool
	for _, c := range chunks {
		if c.File == "0015-native-postgres-required-dependency.md" && c.Section == "Decision" {
			found = true
			if c.Content == "" {
				t.Fatal("decision 0015's Decision section chunked to empty content")
			}
		}
	}
	if !found {
		t.Fatal("expected a Decision-section chunk from decision 0015, found none - chunking missed a real file/section")
	}
}
