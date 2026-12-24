package retrieval

import "testing"

func TestHashEmbedderDeterministicAndNormalized(t *testing.T) {
	e := NewLocalEmbedder()

	a := e.Embed("the quick brown fox")
	b := e.Embed("the quick brown fox")
	if len(a) != EmbeddingDim {
		t.Fatalf("got dim %d, want %d", len(a), EmbeddingDim)
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("embedding not deterministic at index %d: %v vs %v", i, a[i], b[i])
		}
	}

	c := e.Embed("totally unrelated sentence about oranges")
	if slicesEqual(a, c) {
		t.Fatal("different texts produced identical embeddings")
	}

	var sumSq float64
	for _, x := range a {
		sumSq += float64(x) * float64(x)
	}
	if sumSq < 0.99 || sumSq > 1.01 {
		t.Fatalf("embedding not L2-normalized: sum of squares = %v", sumSq)
	}
}

func TestHashEmbedderEmptyText(t *testing.T) {
	e := NewLocalEmbedder()
	v := e.Embed("")
	for i, x := range v {
		if x != 0 {
			t.Fatalf("empty text produced nonzero vector at index %d: %v", i, x)
		}
	}
}

func slicesEqual(a, b []float32) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
