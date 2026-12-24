package hitl

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"conclave/internal/db"
)

const pgvectorDirEnvVar = "CONCLAVE_PGVECTOR_DIR"

// setupRun provisions a real embedded Postgres with every migration
// applied and one run row to attach approval requests to. Skips (not
// fails) without CONCLAVE_PGVECTOR_DIR, same as internal/retrieval's
// tests - migration 0002 needs the pgvector extension to apply at all,
// even for a table that has nothing to do with vectors.
func setupRun(t *testing.T) (*pgxpool.Pool, string) {
	t.Helper()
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
	if err := pool.QueryRow(ctx, `INSERT INTO projects (name) VALUES ($1) RETURNING id`, "hitl-test").Scan(&projectID); err != nil {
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
	return pool, runID
}

func TestGateHITLOnAlwaysBlocksAndStaysPending(t *testing.T) {
	pool, runID := setupRun(t)
	ctx := context.Background()
	gate := NewGate(pool, true, nil)

	id, blocking, err := gate.RequestApproval(ctx, runID, "merge this PR")
	if err != nil {
		t.Fatalf("request approval: %v", err)
	}
	if !blocking {
		t.Fatal("HITL on should always block")
	}

	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM approval_requests WHERE id = $1`, id).Scan(&status); err != nil {
		t.Fatalf("select status: %v", err)
	}
	if status != "pending" {
		t.Fatalf("status = %q, want pending", status)
	}

	if err := gate.Decide(ctx, id, "alice", true); err != nil {
		t.Fatalf("decide: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM approval_requests WHERE id = $1`, id).Scan(&status); err != nil {
		t.Fatalf("select status after decide: %v", err)
	}
	if status != "approved" {
		t.Fatalf("status after decide = %q, want approved", status)
	}

	if err := gate.Decide(ctx, id, "alice", true); err == nil {
		t.Fatal("deciding an already-decided request should error")
	}
}

func TestGateHITLOffLogsJudgmentOnlyAndNeverBlocks(t *testing.T) {
	pool, runID := setupRun(t)
	ctx := context.Background()

	isJudgment := func(summary string) bool { return summary == "judgment call" }
	gate := NewGate(pool, false, isJudgment)

	id, blocking, err := gate.RequestApproval(ctx, runID, "routine turn")
	if err != nil {
		t.Fatalf("request approval (routine): %v", err)
	}
	if blocking {
		t.Fatal("HITL off should never block")
	}
	if id != "" {
		t.Fatalf("a non-judgment request with HITL off should not be logged at all, got id %q", id)
	}

	id, blocking, err = gate.RequestApproval(ctx, runID, "judgment call")
	if err != nil {
		t.Fatalf("request approval (judgment): %v", err)
	}
	if blocking {
		t.Fatal("HITL off should never block, even for a judgment-level request")
	}
	if id == "" {
		t.Fatal("a judgment-level request with HITL off should still be logged")
	}

	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM approval_requests WHERE id = $1`, id).Scan(&status); err != nil {
		t.Fatalf("select status: %v", err)
	}
	if status != "logged" {
		t.Fatalf("status = %q, want logged", status)
	}
}
