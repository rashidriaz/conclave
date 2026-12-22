package db

import (
	"context"
	"os"
	"slices"
	"testing"

	"github.com/pgvector/pgvector-go"
)

// pgvectorDirEnvVar points this test at a CI-built pgvector extension
// (vector.<so|dll|dylib>, vector.control, sql/*.sql, as produced by
// .github/workflows/pgvector-build.yml). Without it, there is no pgvector
// to install on a clean machine and the test skips rather than failing on
// migration 0002's CREATE EXTENSION.
const pgvectorDirEnvVar = "CONCLAVE_PGVECTOR_DIR"

// TestMigrateAndEmbeddingRoundTrip provisions a real embedded Postgres,
// applies all migrations, and confirms pgvector actually round-trips an
// embedding column. It is the Phase 1 gate check from Issue #2 made
// executable: if pgvector isn't usable on this machine, this test fails.
func TestMigrateAndEmbeddingRoundTrip(t *testing.T) {
	pgvectorDir := os.Getenv(pgvectorDirEnvVar)
	if pgvectorDir == "" {
		t.Skipf("%s not set; point it at a CI-built pgvector extension to run this test", pgvectorDirEnvVar)
	}

	ctx := context.Background()
	dataDir := t.TempDir()

	instance, err := Start(dataDir)
	if err != nil {
		t.Fatalf("start embedded postgres: %v", err)
	}
	t.Cleanup(func() { instance.Stop() })

	if err := InstallExtension(instance.BinariesPath(), pgvectorDir); err != nil {
		t.Fatalf("install pgvector extension: %v", err)
	}

	pool, err := instance.Pool(ctx)
	if err != nil {
		t.Fatalf("open pool: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	var projectID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO projects (name) VALUES ($1) RETURNING id`, "smoke-test",
	).Scan(&projectID); err != nil {
		t.Fatalf("insert project: %v", err)
	}

	embedding := make([]float32, 1536)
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
