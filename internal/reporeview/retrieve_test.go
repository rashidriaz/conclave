package reporeview

import (
	"strings"
	"testing"

	"conclave/internal/retrieval"
)

// hardCodedReembeddedPostgresDiff is CV-46's "one hard-coded test diff"
// (decision 0018's vertical slice): a diff shaped like a real commit that
// would silently reverse decision 0015 (native Postgres is a required,
// externally-provisioned dependency; Conclave no longer self-provisions
// one) by reintroducing exactly what 0015 removed.
const hardCodedReembeddedPostgresDiff = `commit fix(db): bundle an embedded Postgres binary so the app self-provisions its own database on first run

+ import "github.com/fergusstrange/embedded-postgres"
+
+ func startEmbeddedPostgres(dataDir string) (*embeddedpostgres.EmbeddedPostgres, error) {
+ 	pg := embeddedpostgres.NewDatabase(embeddedpostgres.DefaultConfig().DataPath(dataDir))
+ 	if err := pg.Start(); err != nil {
+ 		return nil, fmt.Errorf("start embedded postgres: %w", err)
+ 	}
+ 	return pg, nil
+ }
`

// hardCodedUnrelatedDiff is the same shape of input but about a topic no
// decision doc discusses, so a sound ranking should not surface decision
// 0015 for it - without this contrast, a ranking that always put 0015
// first regardless of the query would pass the test above for the wrong
// reason.
const hardCodedUnrelatedDiff = `commit fix(frontend): reconcile Tabs active id when the tabs prop changes

+ const reconciledInternalValue = tabs.some((tab) => tab.id === internalValue)
+   ? internalValue
+   : fallbackValue;
`

func TestRankByRelevanceSurfacesTheContradictedDecision(t *testing.T) {
	chunks, err := ChunkDecisions("../../docs/decisions")
	if err != nil {
		t.Fatalf("ChunkDecisions: %v", err)
	}

	embedder := retrieval.NewLocalEmbedder()
	const topN = 3
	ranked := RankByRelevance(embedder, chunks, hardCodedReembeddedPostgresDiff, topN)

	if len(ranked) != topN {
		t.Fatalf("got %d ranked results, want %d", len(ranked), topN)
	}

	var sawDecision15 bool
	for _, r := range ranked {
		if strings.HasPrefix(r.Chunk.File, "0015-native-postgres-required-dependency") {
			sawDecision15 = true
		}
	}
	if !sawDecision15 {
		t.Fatalf("top %d ranked chunks for a diff reintroducing embedded Postgres didn't include decision 0015: %+v", topN, ranked)
	}
}

func TestRankByRelevanceDoesNotSurfaceUnrelatedDecisionForAnUnrelatedDiff(t *testing.T) {
	chunks, err := ChunkDecisions("../../docs/decisions")
	if err != nil {
		t.Fatalf("ChunkDecisions: %v", err)
	}

	embedder := retrieval.NewLocalEmbedder()
	ranked := RankByRelevance(embedder, chunks, hardCodedUnrelatedDiff, 1)

	if len(ranked) != 1 {
		t.Fatalf("got %d ranked results, want 1", len(ranked))
	}
	if strings.HasPrefix(ranked[0].Chunk.File, "0015-native-postgres-required-dependency") {
		t.Fatalf("a frontend Tabs diff ranked decision 0015 (Postgres provisioning) first - ranking isn't discriminating by content: %+v", ranked[0])
	}
}

func TestRankByRelevanceReturnsAllWhenTopNIsNegative(t *testing.T) {
	chunks := []Chunk{
		{File: "a.md", Title: "A", Section: "X", Content: "alpha"},
		{File: "b.md", Title: "B", Section: "Y", Content: "beta"},
	}
	ranked := RankByRelevance(retrieval.NewLocalEmbedder(), chunks, "alpha", -1)
	if len(ranked) != len(chunks) {
		t.Fatalf("got %d results with topN=-1, want all %d chunks", len(ranked), len(chunks))
	}
}
