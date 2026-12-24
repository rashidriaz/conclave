// Package retrieval assembles the context window for a run: graph
// traversal, pgvector similarity ranking, token-budget fill, and the
// retention-horizon summarization job (Issue #7).
package retrieval

import (
	"hash/fnv"
	"math"
	"strings"
)

// EmbeddingDim is the fixed vector width every embedding column in the
// schema uses (see migration 0004 and decision 0013).
const EmbeddingDim = 384

// Embedder turns text into a fixed-width vector for pgvector similarity
// ranking.
type Embedder interface {
	Embed(text string) []float32
}

// hashEmbedder is decision 0013's local, CPU-only embedder: feature
// hashing (the "hashing trick") over lowercased whitespace tokens, L2-
// normalized. It needs no model weights or native runtime, unlike a real
// sentence-transformer. ponytail: keyword-overlap quality only, not deep
// semantics; swap for an ONNX MiniLM model behind this same Embedder
// interface if retrieval quality becomes a real complaint.
type hashEmbedder struct{}

// NewLocalEmbedder returns decision 0013's local embedder.
func NewLocalEmbedder() Embedder { return hashEmbedder{} }

func (hashEmbedder) Embed(text string) []float32 {
	vec := make([]float32, EmbeddingDim)
	for _, tok := range strings.Fields(strings.ToLower(text)) {
		h := fnv.New32a()
		h.Write([]byte(tok))
		sum := h.Sum32()
		sign := float32(1)
		if sum&0x100 != 0 {
			sign = -1
		}
		vec[sum%EmbeddingDim] += sign
	}
	l2Normalize(vec)
	return vec
}

func l2Normalize(v []float32) {
	var sumSq float64
	for _, x := range v {
		sumSq += float64(x) * float64(x)
	}
	if sumSq == 0 {
		return
	}
	norm := float32(math.Sqrt(sumSq))
	for i := range v {
		v[i] /= norm
	}
}
