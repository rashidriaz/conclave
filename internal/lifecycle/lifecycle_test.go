package lifecycle

import (
	"context"
	"os"
	"path/filepath"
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

// setupTerminalRun inserts a project (with the given ttl/archive
// config), a ticket, and a run already marked finished at finishedAt,
// returning the run's id.
func setupTerminalRun(t *testing.T, pool *pgxpool.Pool, ttlDays int, archivePath string, finishedAt time.Time) string {
	t.Helper()
	ctx := context.Background()

	var projectID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO projects (name, ttl_days, archive_path) VALUES ($1, $2, $3) RETURNING id`,
		"lifecycle-test", ttlDays, archivePath,
	).Scan(&projectID); err != nil {
		t.Fatalf("insert project: %v", err)
	}
	var ticketID string
	if err := pool.QueryRow(ctx, `INSERT INTO tickets (project_id, title) VALUES ($1, $2) RETURNING id`, projectID, "t").Scan(&ticketID); err != nil {
		t.Fatalf("insert ticket: %v", err)
	}
	var runID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO runs (ticket_id, kind, finished_at) VALUES ($1, $2, $3) RETURNING id`,
		ticketID, "test", finishedAt,
	).Scan(&runID); err != nil {
		t.Fatalf("insert run: %v", err)
	}
	return runID
}

func writeArtifactDir(t *testing.T, content string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "worktree")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir artifact dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "file.txt"), []byte(content), 0o644); err != nil {
		t.Fatalf("write artifact file: %v", err)
	}
	return dir
}

func TestArchiveDueCompressesAndRemovesExpiredArtifact(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()
	archiveRoot := filepath.Join(t.TempDir(), "archive")

	runID := setupTerminalRun(t, pool, 1, archiveRoot, time.Now().Add(-48*time.Hour))
	artifactPath := writeArtifactDir(t, "worktree contents")
	artifactID, err := CreateArtifact(ctx, pool, runID, "worktree", artifactPath)
	if err != nil {
		t.Fatalf("create artifact: %v", err)
	}

	if err := ArchiveDue(ctx, pool); err != nil {
		t.Fatalf("archive due: %v", err)
	}

	if _, err := os.Stat(artifactPath); !os.IsNotExist(err) {
		t.Fatalf("original artifact path still exists after archiving: %v", err)
	}

	var status string
	var blobPath *string
	if err := pool.QueryRow(ctx, `SELECT status, archive_blob_path FROM artifacts WHERE id = $1`, artifactID).Scan(&status, &blobPath); err != nil {
		t.Fatalf("select artifact: %v", err)
	}
	if status != "archived" || blobPath == nil {
		t.Fatalf("artifact status = %q, blob = %v; want archived with a blob path", status, blobPath)
	}
	if _, err := os.Stat(*blobPath); err != nil {
		t.Fatalf("archive blob missing: %v", err)
	}
}

func TestArchiveDueSkipsArtifactsNotYetDue(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()
	archiveRoot := filepath.Join(t.TempDir(), "archive")

	runID := setupTerminalRun(t, pool, 90, archiveRoot, time.Now())
	artifactPath := writeArtifactDir(t, "fresh contents")
	artifactID, err := CreateArtifact(ctx, pool, runID, "worktree", artifactPath)
	if err != nil {
		t.Fatalf("create artifact: %v", err)
	}

	if err := ArchiveDue(ctx, pool); err != nil {
		t.Fatalf("archive due: %v", err)
	}

	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM artifacts WHERE id = $1`, artifactID).Scan(&status); err != nil {
		t.Fatalf("select artifact: %v", err)
	}
	if status != "live" {
		t.Fatalf("status = %q, want live (not yet due)", status)
	}
	if _, err := os.Stat(artifactPath); err != nil {
		t.Fatalf("artifact that isn't due yet should still exist: %v", err)
	}
}

func TestArchiveDueSkipsProjectsWithoutAnArchivePath(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()

	runID := setupTerminalRun(t, pool, 1, "", time.Now().Add(-48*time.Hour))
	artifactPath := writeArtifactDir(t, "unconfigured project")
	artifactID, err := CreateArtifact(ctx, pool, runID, "worktree", artifactPath)
	if err != nil {
		t.Fatalf("create artifact: %v", err)
	}

	if err := ArchiveDue(ctx, pool); err != nil {
		t.Fatalf("archive due: %v", err)
	}

	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM artifacts WHERE id = $1`, artifactID).Scan(&status); err != nil {
		t.Fatalf("select artifact: %v", err)
	}
	if status != "live" {
		t.Fatalf("status = %q, want live (no archive_path configured)", status)
	}
}

func TestRestoreArtifactDecompressesAndRestartsTTL(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()
	archiveRoot := filepath.Join(t.TempDir(), "archive")

	runID := setupTerminalRun(t, pool, 1, archiveRoot, time.Now().Add(-48*time.Hour))
	artifactPath := writeArtifactDir(t, "restore me")
	artifactID, err := CreateArtifact(ctx, pool, runID, "worktree", artifactPath)
	if err != nil {
		t.Fatalf("create artifact: %v", err)
	}
	if err := ArchiveDue(ctx, pool); err != nil {
		t.Fatalf("archive due: %v", err)
	}

	if err := RestoreArtifact(ctx, pool, artifactID); err != nil {
		t.Fatalf("restore artifact: %v", err)
	}

	got, err := os.ReadFile(filepath.Join(artifactPath, "file.txt"))
	if err != nil || string(got) != "restore me" {
		t.Fatalf("restored file = %q, %v; want \"restore me\", nil", got, err)
	}

	var status string
	var restoredAt *time.Time
	if err := pool.QueryRow(ctx, `SELECT status, restored_at FROM artifacts WHERE id = $1`, artifactID).Scan(&status, &restoredAt); err != nil {
		t.Fatalf("select artifact: %v", err)
	}
	if status != "live" || restoredAt == nil {
		t.Fatalf("status = %q, restored_at = %v; want live with a restored_at", status, restoredAt)
	}

	// Immediately after restoring, the TTL clock has restarted - it
	// should not be due again right away even though the run's
	// original finished_at is long past.
	if err := ArchiveDue(ctx, pool); err != nil {
		t.Fatalf("archive due after restore: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM artifacts WHERE id = $1`, artifactID).Scan(&status); err != nil {
		t.Fatalf("select artifact after second sweep: %v", err)
	}
	if status != "live" {
		t.Fatalf("status after restore = %q, want live (TTL restarted)", status)
	}
}

func TestRecoverIncompleteFinishesACompletedArchive(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()
	archiveRoot := filepath.Join(t.TempDir(), "archive")

	runID := setupTerminalRun(t, pool, 1, archiveRoot, time.Now().Add(-48*time.Hour))
	artifactPath := writeArtifactDir(t, "crash after compress")
	artifactID, err := CreateArtifact(ctx, pool, runID, "worktree", artifactPath)
	if err != nil {
		t.Fatalf("create artifact: %v", err)
	}

	// Simulate a crash right after the compress+delete succeeded but
	// before the final status update landed.
	if err := os.MkdirAll(archiveRoot, 0o755); err != nil {
		t.Fatalf("mkdir archive root: %v", err)
	}
	blobPath := filepath.Join(archiveRoot, artifactID+".tar.gz")
	if err := compressDir(artifactPath, blobPath); err != nil {
		t.Fatalf("compress: %v", err)
	}
	if err := os.RemoveAll(artifactPath); err != nil {
		t.Fatalf("remove original: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE artifacts SET status = 'archiving' WHERE id = $1`, artifactID); err != nil {
		t.Fatalf("mark archiving: %v", err)
	}

	if err := RecoverIncomplete(ctx, pool); err != nil {
		t.Fatalf("recover incomplete: %v", err)
	}

	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM artifacts WHERE id = $1`, artifactID).Scan(&status); err != nil {
		t.Fatalf("select artifact: %v", err)
	}
	if status != "archived" {
		t.Fatalf("status = %q, want archived (the compress had actually finished)", status)
	}
}

func TestRecoverIncompleteRollsBackAnUnfinishedArchive(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()
	archiveRoot := filepath.Join(t.TempDir(), "archive")

	runID := setupTerminalRun(t, pool, 1, archiveRoot, time.Now().Add(-48*time.Hour))
	artifactPath := writeArtifactDir(t, "crash before compress finished")
	artifactID, err := CreateArtifact(ctx, pool, runID, "worktree", artifactPath)
	if err != nil {
		t.Fatalf("create artifact: %v", err)
	}
	// Simulate a crash before anything actually happened on disk.
	if _, err := pool.Exec(ctx, `UPDATE artifacts SET status = 'archiving' WHERE id = $1`, artifactID); err != nil {
		t.Fatalf("mark archiving: %v", err)
	}

	if err := RecoverIncomplete(ctx, pool); err != nil {
		t.Fatalf("recover incomplete: %v", err)
	}

	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM artifacts WHERE id = $1`, artifactID).Scan(&status); err != nil {
		t.Fatalf("select artifact: %v", err)
	}
	if status != "live" {
		t.Fatalf("status = %q, want live (nothing had actually completed)", status)
	}
	if _, err := os.Stat(artifactPath); err != nil {
		t.Fatalf("original should still exist after rollback: %v", err)
	}
}

func TestRecoverIncompleteFinishesAnArchiveWithLeftoverOriginal(t *testing.T) {
	pool := setupPool(t)
	ctx := context.Background()
	archiveRoot := filepath.Join(t.TempDir(), "archive")

	runID := setupTerminalRun(t, pool, 1, archiveRoot, time.Now().Add(-48*time.Hour))
	artifactPath := writeArtifactDir(t, "crash mid-delete, blob already complete")
	artifactID, err := CreateArtifact(ctx, pool, runID, "worktree", artifactPath)
	if err != nil {
		t.Fatalf("create artifact: %v", err)
	}

	// Simulate a crash between the compress finishing (blob complete, atomically
	// renamed into place) and os.RemoveAll(artifactPath) finishing - the original
	// is left behind entirely, the sharpest case of RemoveAll's non-atomicity.
	// Before the fix, recoverOne saw blobExists && originalExists and rolled this
	// back to "live", presenting the (here, fully intact, in general partially
	// destroyed) original as the live artifact even though a complete blob exists.
	if err := os.MkdirAll(archiveRoot, 0o755); err != nil {
		t.Fatalf("mkdir archive root: %v", err)
	}
	blobPath := filepath.Join(archiveRoot, artifactID+".tar.gz")
	if err := compressDir(artifactPath, blobPath); err != nil {
		t.Fatalf("compress: %v", err)
	}
	// artifactPath is deliberately NOT removed here - that's the crash.
	if _, err := pool.Exec(ctx, `UPDATE artifacts SET status = 'archiving' WHERE id = $1`, artifactID); err != nil {
		t.Fatalf("mark archiving: %v", err)
	}

	if err := RecoverIncomplete(ctx, pool); err != nil {
		t.Fatalf("recover incomplete: %v", err)
	}

	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM artifacts WHERE id = $1`, artifactID).Scan(&status); err != nil {
		t.Fatalf("select artifact: %v", err)
	}
	if status != "archived" {
		t.Fatalf("status = %q, want archived (the blob was already complete - must finish, never roll back to live)", status)
	}
	if _, err := os.Stat(artifactPath); !os.IsNotExist(err) {
		t.Fatalf("original should have been removed once recovery finished the archive, stat err = %v", err)
	}
}
