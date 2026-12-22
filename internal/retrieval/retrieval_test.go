package retrieval

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"

	"conclave/internal/db"
)

const pgvectorDirEnvVar = "CONCLAVE_PGVECTOR_DIR"

// setupPool provisions a real embedded Postgres with pgvector and every
// migration applied, skipping the test (not failing it) when no CI-built
// pgvector extension is available - the same pattern internal/db/db_test.go
// uses for its own pgvector-dependent test.
func setupPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pgvectorDir := os.Getenv(pgvectorDirEnvVar)
	if pgvectorDir == "" {
		t.Skipf("%s not set; point it at a CI-built pgvector extension to run this test", pgvectorDirEnvVar)
	}

	ctx := context.Background()
	instance, err := db.Start(t.TempDir())
	if err != nil {
		t.Fatalf("start embedded postgres: %v", err)
	}
	t.Cleanup(func() { instance.Stop() })

	if err := db.InstallExtension(instance.BinariesPath(), pgvectorDir); err != nil {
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
	return pool
}

func insertProject(t *testing.T, pool *pgxpool.Pool, name string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO projects (name) VALUES ($1) RETURNING id`, name,
	).Scan(&id); err != nil {
		t.Fatalf("insert project: %v", err)
	}
	return id
}

func insertDecision(t *testing.T, pool *pgxpool.Pool, projectID, title, body string, emb []float32) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO decisions (project_id, title, context, embedding) VALUES ($1, $2, $3, $4) RETURNING id`,
		projectID, title, body, pgvector.NewVector(emb),
	).Scan(&id); err != nil {
		t.Fatalf("insert decision: %v", err)
	}
	return id
}

func insertTicket(t *testing.T, pool *pgxpool.Pool, projectID, title string, emb []float32, createdAt time.Time) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO tickets (project_id, title, embedding, created_at) VALUES ($1, $2, $3, $4) RETURNING id`,
		projectID, title, pgvector.NewVector(emb), createdAt,
	).Scan(&id); err != nil {
		t.Fatalf("insert ticket: %v", err)
	}
	return id
}

func insertLink(t *testing.T, pool *pgxpool.Pool, projectID, srcType, srcID, dstType, dstID string) {
	t.Helper()
	if _, err := pool.Exec(context.Background(),
		`INSERT INTO links (project_id, src_type, src_id, dst_type, dst_id) VALUES ($1, $2, $3, $4, $5)`,
		projectID, srcType, srcID, dstType, dstID,
	); err != nil {
		t.Fatalf("insert link: %v", err)
	}
}

func TestTraverseGraphHopLimitAndCycles(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()
	projectID := insertProject(t, pool, "graph-test")

	// Links are undirected for traversal: A-B-C-D plus a D-B edge closing
	// a cycle that does not touch the seed A directly, so shallow-hop
	// expectations stay simple while a cycle is still present.
	zero := make([]float32, EmbeddingDim)
	a := insertDecision(t, pool, projectID, "A", "root", zero)
	b := insertTicket(t, pool, projectID, "B", zero, time.Now())
	c := insertTicket(t, pool, projectID, "C", zero, time.Now())
	d := insertTicket(t, pool, projectID, "D", zero, time.Now())

	insertLink(t, pool, projectID, "decision", a, "ticket", b)
	insertLink(t, pool, projectID, "ticket", b, "ticket", c)
	insertLink(t, pool, projectID, "ticket", c, "ticket", d)
	insertLink(t, pool, projectID, "ticket", d, "ticket", b)

	oneHop, err := TraverseGraph(ctx, pool, projectID, "decision", a, 1, 100)
	if err != nil {
		t.Fatalf("traverse 1 hop: %v", err)
	}
	if len(oneHop) != 1 || oneHop[0].ID != b {
		t.Fatalf("1-hop traversal = %+v, want only B", oneHop)
	}

	twoHop, err := TraverseGraph(ctx, pool, projectID, "decision", a, 2, 100)
	if err != nil {
		t.Fatalf("traverse 2 hops: %v", err)
	}
	got := map[string]bool{}
	for _, n := range twoHop {
		got[n.ID] = true
	}
	if len(twoHop) != 3 || !got[b] || !got[c] || !got[d] {
		t.Fatalf("2-hop traversal = %+v, want exactly B, C and D (seed A excluded despite the D-B-...-A cycle)", twoHop)
	}

	capped, err := TraverseGraph(ctx, pool, projectID, "decision", a, 5, 1)
	if err != nil {
		t.Fatalf("traverse with row cap: %v", err)
	}
	if len(capped) != 1 {
		t.Fatalf("row-capped traversal returned %d nodes, want 1", len(capped))
	}
}

func TestRankBySimilarityOrdersByDistance(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()
	projectID := insertProject(t, pool, "rank-test")

	embedder := NewLocalEmbedder()
	closeEmb := embedder.Embed("database migration rollback plan")
	farEmb := embedder.Embed("completely different topic about weather")

	closeID := insertTicket(t, pool, projectID, "close", closeEmb, time.Now())
	farID := insertTicket(t, pool, projectID, "far", farEmb, time.Now())

	nodes := []Node{{Type: "ticket", ID: closeID}, {Type: "ticket", ID: farID}}
	candidates, err := RankBySimilarity(ctx, pool, projectID, nodes, embedder.Embed("database migration rollback plan"), 10)
	if err != nil {
		t.Fatalf("rank: %v", err)
	}
	if len(candidates) != 2 {
		t.Fatalf("got %d candidates, want 2", len(candidates))
	}
	if candidates[0].ID != closeID {
		t.Fatalf("closest candidate = %s, want %s", candidates[0].ID, closeID)
	}
}

func TestRankBySimilarityCandidateCap(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()
	projectID := insertProject(t, pool, "cap-test")
	embedder := NewLocalEmbedder()

	var nodes []Node
	for i := 0; i < 5; i++ {
		id := insertTicket(t, pool, projectID, "t", embedder.Embed("ticket content"), time.Now())
		nodes = append(nodes, Node{Type: "ticket", ID: id})
	}

	candidates, err := RankBySimilarity(ctx, pool, projectID, nodes, embedder.Embed("ticket content"), 2)
	if err != nil {
		t.Fatalf("rank: %v", err)
	}
	if len(candidates) != 2 {
		t.Fatalf("got %d candidates, want cap of 2", len(candidates))
	}
}

func TestRankBySimilarityScopesToProject(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()
	embedder := NewLocalEmbedder()

	projectA := insertProject(t, pool, "project-a")
	projectB := insertProject(t, pool, "project-b")
	emb := embedder.Embed("shared content")
	ticketA := insertTicket(t, pool, projectA, "A's ticket", emb, time.Now())
	ticketB := insertTicket(t, pool, projectB, "B's ticket", emb, time.Now())

	// A node list that (by bug or a stray cross-project link) names a
	// row from another project must never leak that row's content.
	nodes := []Node{{Type: "ticket", ID: ticketA}, {Type: "ticket", ID: ticketB}}
	candidates, err := RankBySimilarity(ctx, pool, projectA, nodes, emb, 10)
	if err != nil {
		t.Fatalf("rank: %v", err)
	}
	if len(candidates) != 1 || candidates[0].ID != ticketA {
		t.Fatalf("got %+v, want only project A's ticket", candidates)
	}
}

func TestAssembleContextPlaybookPriorityAndBudget(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()
	projectID := insertProject(t, pool, "assemble-test")
	embedder := NewLocalEmbedder()

	var playbookID string
	playbookBody := "Always write tests. Always use dependency injection."
	if err := pool.QueryRow(ctx,
		`INSERT INTO playbooks (project_id, title, body, embedding) VALUES ($1, $2, $3, $4) RETURNING id`,
		projectID, "Coding standards", playbookBody, pgvector.NewVector(embedder.Embed(playbookBody)),
	).Scan(&playbookID); err != nil {
		t.Fatalf("insert playbook: %v", err)
	}

	seed := insertTicket(t, pool, projectID, "seed ticket", embedder.Embed("seed ticket"), time.Now())
	related := insertTicket(t, pool, projectID, "payment gateway integration details here", embedder.Embed("payment gateway integration details here"), time.Now())
	insertLink(t, pool, projectID, "ticket", seed, "ticket", related)

	items, err := AssembleContext(ctx, pool, AssembleParams{
		ProjectID:    projectID,
		SeedType:     "ticket",
		SeedID:       seed,
		Query:        "payment gateway integration",
		MaxHops:      2,
		RowCap:       100,
		CandidateCap: 10,
		TokenBudget:  10000,
		Embedder:     embedder,
	})
	if err != nil {
		t.Fatalf("assemble context: %v", err)
	}
	if len(items) == 0 {
		t.Fatal("got no context items")
	}
	if items[0].Type != "playbook" || items[0].ID != playbookID {
		t.Fatalf("first item = %+v, want the playbook first", items[0])
	}

	tiny, err := AssembleContext(ctx, pool, AssembleParams{
		ProjectID:    projectID,
		SeedType:     "ticket",
		SeedID:       seed,
		Query:        "payment gateway integration",
		MaxHops:      2,
		RowCap:       100,
		CandidateCap: 10,
		TokenBudget:  1,
		Embedder:     embedder,
	})
	if err != nil {
		t.Fatalf("assemble context with tiny budget: %v", err)
	}
	if len(tiny) != 0 {
		t.Fatalf("got %d items under a 1-token budget, want 0 (playbook alone exceeds it)", len(tiny))
	}
}

func TestRunRetentionSweepSummarizesOldRowsOnly(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()
	projectID := insertProject(t, pool, "retention-test")
	zero := make([]float32, EmbeddingDim)

	old := insertTicket(t, pool, projectID, "an old ticket that is well past the horizon", zero, time.Now().Add(-48*time.Hour))
	fresh := insertTicket(t, pool, projectID, "a brand new ticket", zero, time.Now())

	if err := RunRetentionSweep(ctx, pool, NewTruncateSummarizer(10), 24*time.Hour); err != nil {
		t.Fatalf("run retention sweep: %v", err)
	}

	var oldSummary, freshSummary *string
	if err := pool.QueryRow(ctx, `SELECT summary FROM tickets WHERE id = $1`, old).Scan(&oldSummary); err != nil {
		t.Fatalf("select old summary: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT summary FROM tickets WHERE id = $1`, fresh).Scan(&freshSummary); err != nil {
		t.Fatalf("select fresh summary: %v", err)
	}
	if oldSummary == nil {
		t.Fatal("old ticket past the horizon has no summary")
	}
	if freshSummary != nil {
		t.Fatalf("fresh ticket within the horizon got summarized: %q", *freshSummary)
	}

	if err := RunRetentionSweep(ctx, pool, NewTruncateSummarizer(10), 24*time.Hour); err != nil {
		t.Fatalf("second retention sweep: %v", err)
	}
	var oldSummaryAgain *string
	if err := pool.QueryRow(ctx, `SELECT summary FROM tickets WHERE id = $1`, old).Scan(&oldSummaryAgain); err != nil {
		t.Fatalf("select old summary again: %v", err)
	}
	if *oldSummaryAgain != *oldSummary {
		t.Fatalf("re-sweeping changed an already-summarized row: %q -> %q", *oldSummary, *oldSummaryAgain)
	}
}

func TestTruncateSummarizer(t *testing.T) {
	s := NewTruncateSummarizer(5)
	if got := s.Summarize("hi"); got != "hi" {
		t.Fatalf("short content truncated: got %q", got)
	}
	if got := s.Summarize("hello world"); got != "hello…" {
		t.Fatalf("long content = %q, want truncated with ellipsis", got)
	}
}
