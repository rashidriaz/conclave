package db

import (
	"context"
	"slices"
	"testing"

	"github.com/pgvector/pgvector-go"
)

// TestMigrateAndEmbeddingRoundTrip applies all migrations against a native
// Postgres and confirms pgvector actually round-trips an embedding column.
// It is the Phase 1 gate check from Issue #2 made executable: if pgvector
// isn't usable, this test fails.
func TestMigrateAndEmbeddingRoundTrip(t *testing.T) {
	pool := TestPool(t)
	ctx := context.Background()

	var projectID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO projects (name) VALUES ($1) RETURNING id`, "smoke-test",
	).Scan(&projectID); err != nil {
		t.Fatalf("insert project: %v", err)
	}

	embedding := make([]float32, 384)
	embedding[0] = 1
	var requirementID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO requirements (project_id, title, body, embedding)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		projectID, "req", "body", pgvector.NewVector(embedding),
	).Scan(&requirementID); err != nil {
		t.Fatalf("insert requirement with embedding: %v", err)
	}

	var got pgvector.Vector
	if err := pool.QueryRow(ctx,
		`SELECT embedding FROM requirements WHERE id = $1`, requirementID,
	).Scan(&got); err != nil {
		t.Fatalf("select embedding: %v", err)
	}
	if !slices.Equal(got.Slice(), embedding) {
		t.Fatalf("round-tripped embedding differs: got %v, want %v", got.Slice(), embedding)
	}
}
