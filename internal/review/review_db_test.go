package review

import (
	"context"
	"os"
	"testing"

	"conclave/internal/db"
)

const pgvectorDirEnvVar = "CONCLAVE_PGVECTOR_DIR"

func TestRecordAssignmentAndVerdict(t *testing.T) {
	if os.Getenv(pgvectorDirEnvVar) == "" {
		t.Skipf("%s not set; point it at a CI-built pgvector extension to run this test", pgvectorDirEnvVar)
	}

	ctx := context.Background()
	instance, err := db.Start(t.TempDir())
	if err != nil {
		t.Fatalf("start embedded postgres: %v", err)
	}
	t.Cleanup(func() { instance.Stop() })
	if err := db.InstallExtension(instance.BinariesPath(), os.Getenv(pgvectorDirEnvVar)); err != nil {
		t.Fatalf("install pgvector extension: %v", err)
	}
	pool, err := instance.Pool(ctx)
	if err != nil {
		t.Fatalf("open pool: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	var projectID string
	if err := pool.QueryRow(ctx, `INSERT INTO projects (name) VALUES ($1) RETURNING id`, "review-test").Scan(&projectID); err != nil {
		t.Fatalf("insert project: %v", err)
	}
	var ticketID string
	if err := pool.QueryRow(ctx, `INSERT INTO tickets (project_id, title) VALUES ($1, $2) RETURNING id`, projectID, "t").Scan(&ticketID); err != nil {
		t.Fatalf("insert ticket: %v", err)
	}
	var runID string
	if err := pool.QueryRow(ctx, `INSERT INTO runs (ticket_id, kind) VALUES ($1, $2) RETURNING id`, ticketID, "test").Scan(&runID); err != nil {
		t.Fatalf("insert run: %v", err)
	}

	authorProvider := ProviderClaude
	reviewerProvider, err := AssignReviewProvider(authorProvider)
	if err != nil {
		t.Fatalf("assign review provider: %v", err)
	}

	if _, err := RecordAssignment(ctx, pool, runID, "author", authorProvider); err != nil {
		t.Fatalf("record author assignment: %v", err)
	}
	reviewerID, err := RecordAssignment(ctx, pool, runID, "reviewer", reviewerProvider)
	if err != nil {
		t.Fatalf("record reviewer assignment: %v", err)
	}

	if err := RecordVerdict(ctx, pool, reviewerID, "changes_requested"); err != nil {
		t.Fatalf("record verdict: %v", err)
	}

	var verdict string
	if err := pool.QueryRow(ctx, `SELECT verdict FROM review_assignments WHERE id = $1`, reviewerID).Scan(&verdict); err != nil {
		t.Fatalf("select verdict: %v", err)
	}
	if verdict != "changes_requested" {
		t.Fatalf("verdict = %q, want changes_requested", verdict)
	}

	if err := RecordVerdict(ctx, pool, "00000000-0000-0000-0000-000000000000", "approve"); err == nil {
		t.Fatal("recording a verdict for a nonexistent assignment should error")
	}
}
