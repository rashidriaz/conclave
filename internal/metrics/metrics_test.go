package metrics

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"conclave/internal/db"
)

const pgvectorDirEnvVar = "CONCLAVE_PGVECTOR_DIR"

func setupPool(t *testing.T) *pgxpool.Pool {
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
	return pool
}

func setupProject(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var projectID string
	if err := pool.QueryRow(context.Background(), `INSERT INTO projects (name) VALUES ($1) RETURNING id`, "metrics-test").Scan(&projectID); err != nil {
		t.Fatalf("insert project: %v", err)
	}
	return projectID
}

func insertRun(t *testing.T, pool *pgxpool.Pool, projectID string, started, finished time.Time) string {
	t.Helper()
	ctx := context.Background()
	var ticketID string
	if err := pool.QueryRow(ctx, `INSERT INTO tickets (project_id, title) VALUES ($1, $2) RETURNING id`, projectID, "t").Scan(&ticketID); err != nil {
		t.Fatalf("insert ticket: %v", err)
	}
	var runID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO runs (ticket_id, kind, started_at, finished_at) VALUES ($1, $2, $3, $4) RETURNING id`,
		ticketID, "test", started, finished,
	).Scan(&runID); err != nil {
		t.Fatalf("insert run: %v", err)
	}
	return runID
}

func TestRecordTokenUsageAndSummary(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()
	projectID := setupProject(t, pool)
	runID := insertRun(t, pool, projectID, time.Now(), time.Now())

	if _, err := RecordTokenUsage(ctx, pool, runID, "claude", "turn-1", 100, 50, 0.01); err != nil {
		t.Fatalf("record claude usage: %v", err)
	}
	if _, err := RecordTokenUsage(ctx, pool, runID, "codex", "turn-1", 200, 75, 0.02); err != nil {
		t.Fatalf("record codex usage: %v", err)
	}

	summaries, err := TokenUsageSummary(ctx, pool, projectID, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if len(summaries) != 2 {
		t.Fatalf("got %d summaries, want 2", len(summaries))
	}
	byProvider := map[string]Summary{}
	for _, s := range summaries {
		byProvider[s.Provider] = s
	}
	claude := byProvider["claude"]
	if claude.InputTokens != 100 || claude.OutputTokens != 50 || claude.RunCount != 1 {
		t.Fatalf("claude summary = %+v, want input=100 output=50 runs=1", claude)
	}
}

func TestTokenUsageSummaryRespectsSinceWindow(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()
	projectID := setupProject(t, pool)
	runID := insertRun(t, pool, projectID, time.Now(), time.Now())

	if _, err := RecordTokenUsage(ctx, pool, runID, "claude", "turn-1", 100, 50, 0.01); err != nil {
		t.Fatalf("record usage: %v", err)
	}

	summaries, err := TokenUsageSummary(ctx, pool, projectID, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if len(summaries) != 0 {
		t.Fatalf("got %d summaries for a since-window in the future, want 0", len(summaries))
	}
}

func TestHourlyUsageAndPeakOffPeak(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()
	projectID := setupProject(t, pool)
	runID := insertRun(t, pool, projectID, time.Now(), time.Now())

	if _, err := RecordTokenUsage(ctx, pool, runID, "claude", "turn-1", 1000, 0, 0); err != nil {
		t.Fatalf("record usage: %v", err)
	}

	buckets, err := HourlyUsage(ctx, pool, projectID, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("hourly usage: %v", err)
	}
	if len(buckets) != 1 || buckets[0].TotalTokens != 1000 {
		t.Fatalf("buckets = %+v, want one bucket with 1000 tokens", buckets)
	}

	breakdown, err := PeakOffPeakBreakdown(ctx, pool, projectID, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("peak/off-peak: %v", err)
	}
	if len(breakdown.PeakHours) != 1 {
		t.Fatalf("peak hours = %v, want exactly 1 (the only hour with usage)", breakdown.PeakHours)
	}
}

func TestDowntimeFindsGapsBetweenRuns(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()
	projectID := setupProject(t, pool)

	base := time.Now().Add(-10 * time.Hour)
	insertRun(t, pool, projectID, base, base.Add(10*time.Minute))
	insertRun(t, pool, projectID, base.Add(3*time.Hour), base.Add(3*time.Hour+10*time.Minute))

	windows, err := Downtime(ctx, pool, projectID, base.Add(-time.Minute), time.Hour)
	if err != nil {
		t.Fatalf("downtime: %v", err)
	}
	if len(windows) != 1 {
		t.Fatalf("got %d downtime windows, want 1", len(windows))
	}
	if windows[0].Duration < 2*time.Hour {
		t.Fatalf("downtime duration = %v, want at least ~2h50m", windows[0].Duration)
	}
}

func TestDowntimeIgnoresGapsShorterThanMinGap(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()
	projectID := setupProject(t, pool)

	base := time.Now().Add(-time.Hour)
	insertRun(t, pool, projectID, base, base.Add(time.Minute))
	insertRun(t, pool, projectID, base.Add(5*time.Minute), base.Add(6*time.Minute))

	windows, err := Downtime(ctx, pool, projectID, base.Add(-time.Minute), time.Hour)
	if err != nil {
		t.Fatalf("downtime: %v", err)
	}
	if len(windows) != 0 {
		t.Fatalf("got %d downtime windows for a short gap below minGap, want 0", len(windows))
	}
}

func TestResourceUseSumsDurationPerProvider(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()
	projectID := setupProject(t, pool)

	start := time.Now().Add(-time.Hour)
	runID := insertRun(t, pool, projectID, start, start.Add(30*time.Minute))
	if _, err := RecordTokenUsage(ctx, pool, runID, "claude", "turn-1", 10, 10, 0); err != nil {
		t.Fatalf("record usage: %v", err)
	}

	usages, err := ResourceUse(ctx, pool, projectID, start.Add(-time.Minute))
	if err != nil {
		t.Fatalf("resource use: %v", err)
	}
	if len(usages) != 1 || usages[0].Provider != "claude" {
		t.Fatalf("usages = %+v, want one claude entry", usages)
	}
	if usages[0].TotalDuration < 29*time.Minute || usages[0].TotalDuration > 31*time.Minute {
		t.Fatalf("duration = %v, want ~30m", usages[0].TotalDuration)
	}
}

func TestRecordTokenUsageIsIdempotentOnRedelivery(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()
	projectID := setupProject(t, pool)
	runID := insertRun(t, pool, projectID, time.Now(), time.Now())

	firstID, err := RecordTokenUsage(ctx, pool, runID, "claude", "turn-1", 100, 50, 0.01)
	if err != nil {
		t.Fatalf("record usage (first delivery): %v", err)
	}

	secondID, err := RecordTokenUsage(ctx, pool, runID, "claude", "turn-1", 100, 50, 0.01)
	if err != nil {
		t.Fatalf("record usage (redelivery): %v", err)
	}
	if secondID != firstID {
		t.Fatalf("redelivery returned id %q, want the original %q", secondID, firstID)
	}

	summaries, err := TokenUsageSummary(ctx, pool, projectID, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if len(summaries) != 1 {
		t.Fatalf("got %d summaries after a redelivered usage report, want 1 (no duplicate row)", len(summaries))
	}
	if summaries[0].InputTokens != 100 || summaries[0].RunCount != 1 {
		t.Fatalf("summary = %+v, want input=100 runs=1 (redelivery must not double-count)", summaries[0])
	}

	if _, err := RecordTokenUsage(ctx, pool, runID, "claude", "turn-2", 100, 50, 0.01); err != nil {
		t.Fatalf("record usage (different idempotency key): %v", err)
	}
	summaries, err = TokenUsageSummary(ctx, pool, projectID, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("summary after turn-2: %v", err)
	}
	if len(summaries) != 1 || summaries[0].InputTokens != 200 {
		t.Fatalf("summary after a genuinely new event = %+v, want one row with input=200", summaries)
	}
}
