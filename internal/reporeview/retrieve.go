package reporeview

import (
	"sort"

	"conclave/internal/retrieval"
)

// Scored pairs a Chunk with its cosine similarity to a query (the diff
// being reviewed). Higher Score is more similar; 1.0 is identical.
type Scored struct {
	Chunk Chunk
	Score float32
}

// RankByRelevance embeds every chunk and the query text with embedder and
// returns the topN chunks most similar to the query, highest first. This
// is deliberately the same in-memory technique end to end (no DB round
// trip) so this slice can validate retrieval quality on its own before
// internal/retrieval.RankBySimilarity's pgvector-backed path - built for
// a user's own project data, not this repo's own docs/decisions/ - is
// reused or adapted for this purpose.
func RankByRelevance(embedder retrieval.Embedder, chunks []Chunk, query string, topN int) []Scored {
	queryVec := embedder.Embed(query)

	scored := make([]Scored, len(chunks))
	for i, c := range chunks {
		vec := embedder.Embed(c.Title + ": " + c.Section + "\n" + c.Content)
		scored[i] = Scored{Chunk: c, Score: dot(queryVec, vec)}
	}

	sort.Slice(scored, func(i, j int) bool { return scored[i].Score > scored[j].Score })
	if topN >= 0 && len(scored) > topN {
		scored = scored[:topN]
	}
	return scored
}

// dot computes the dot product of two equal-length vectors. Both of
// retrieval.Embedder's vectors are already L2-normalized, so this is
// exactly cosine similarity, matching how internal/retrieval itself scores
// (pgvector's <=> cosine-distance operator on normalized vectors reduces
// to the same comparison).
func dot(a, b []float32) float32 {
	var sum float32
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		sum += a[i] * b[i]
	}
	return sum
}
