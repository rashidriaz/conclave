// Package lifecycle implements Issue #10: per-project TTL, archiving a
// terminal run's bulky file artifacts once that TTL elapses, lazy
// decompress-on-reopen, and crash recovery for an archive/restore that
// didn't finish.
package lifecycle

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5/pgxpool"
)

// CreateArtifact records a bulky file artifact (a worktree, logs) that
// belongs to runID, at path, so the lifecycle sweep can find it once
// its run goes terminal.
func CreateArtifact(ctx context.Context, pool *pgxpool.Pool, runID, kind, path string) (id string, err error) {
	if err := pool.QueryRow(ctx,
		`INSERT INTO artifacts (run_id, kind, path) VALUES ($1, $2, $3) RETURNING id`,
		runID, kind, path,
	).Scan(&id); err != nil {
		return "", fmt.Errorf("record artifact: %w", err)
	}
	return id, nil
}

// ArchiveDue finds every live artifact whose run is terminal
// (runs.finished_at is set) and whose owning project's TTL has elapsed
// since that run finished (or since it was last restored, if later),
// compresses each into its project's configured archive_path, and
// deletes the original. A project with an empty archive_path (not yet
// configured in Settings) is skipped, not treated as an error - Issue
// #10 makes the archive path a Settings value, not something this job
// should default silently.
func ArchiveDue(ctx context.Context, pool *pgxpool.Pool) error {
	rows, err := pool.Query(ctx, `
		SELECT a.id, a.path, p.archive_path
		FROM artifacts a
		JOIN runs r ON r.id = a.run_id
		JOIN tickets t ON t.id = r.ticket_id
		JOIN projects p ON p.id = t.project_id
		WHERE a.status = 'live'
		  AND r.finished_at IS NOT NULL
		  AND p.archive_path <> ''
		  AND now() > COALESCE(a.restored_at, r.finished_at) + (p.ttl_days || ' days')::interval
	`)
	if err != nil {
		return fmt.Errorf("query due artifacts: %w", err)
	}

	type candidate struct {
		id, path, archiveRoot string
	}
	var candidates []candidate
	for rows.Next() {
		var c candidate
		if err := rows.Scan(&c.id, &c.path, &c.archiveRoot); err != nil {
			rows.Close()
			return fmt.Errorf("scan due artifact: %w", err)
		}
		candidates = append(candidates, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, c := range candidates {
		if err := archiveOne(ctx, pool, c.id, c.path, c.archiveRoot); err != nil {
			return fmt.Errorf("archive artifact %s: %w", c.id, err)
		}
	}
	return nil
}

func archiveOne(ctx context.Context, pool *pgxpool.Pool, id, path, archiveRoot string) error {
	tag, err := pool.Exec(ctx, `UPDATE artifacts SET status = 'archiving' WHERE id = $1 AND status = 'live'`, id)
	if err != nil {
		return fmt.Errorf("mark archiving: %w", err)
	}
	if tag.RowsAffected() == 0 {
		// A concurrent sweep already claimed this artifact between
		// ArchiveDue's SELECT and this call - not an error, just lost
		// the race to archive it.
		return nil
	}

	if err := os.MkdirAll(archiveRoot, 0o755); err != nil {
		return fmt.Errorf("create archive root: %w", err)
	}
	blobPath := filepath.Join(archiveRoot, id+".tar.gz")
	if err := compressDir(path, blobPath); err != nil {
		return err
	}
	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("remove original after archiving: %w", err)
	}

	if _, err := pool.Exec(ctx,
		`UPDATE artifacts SET status = 'archived', archived_at = now(), archive_blob_path = $1 WHERE id = $2`,
		blobPath, id,
	); err != nil {
		return fmt.Errorf("mark archived: %w", err)
	}
	return nil
}

// RestoreArtifact lazily decompresses an archived artifact back to its
// original path on reopen, and restarts its TTL clock (restored_at)
// per Issue #10's "restarting that project's own TTL".
func RestoreArtifact(ctx context.Context, pool *pgxpool.Pool, artifactID string) error {
	var path, blobPath string
	if err := pool.QueryRow(ctx,
		`SELECT path, archive_blob_path FROM artifacts WHERE id = $1 AND status = 'archived'`,
		artifactID,
	).Scan(&path, &blobPath); err != nil {
		return fmt.Errorf("load archived artifact %s: %w", artifactID, err)
	}

	tag, err := pool.Exec(ctx, `UPDATE artifacts SET status = 'restoring' WHERE id = $1 AND status = 'archived'`, artifactID)
	if err != nil {
		return fmt.Errorf("mark restoring: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("artifact %s is no longer archived (concurrent restore or archive?)", artifactID)
	}

	if err := decompressDir(blobPath, path); err != nil {
		return err
	}
	if err := os.Remove(blobPath); err != nil {
		return fmt.Errorf("remove archive blob after restore: %w", err)
	}

	if _, err := pool.Exec(ctx,
		`UPDATE artifacts SET status = 'live', restored_at = now(), archive_blob_path = NULL WHERE id = $1`,
		artifactID,
	); err != nil {
		return fmt.Errorf("mark live after restore: %w", err)
	}
	return nil
}

// RecoverIncomplete is a startup sweep for an archive or restore that
// was interrupted mid-flight (process crash, forced shutdown): any
// artifact still flagged "archiving" or "restoring" gets finished if
// the filesystem shows the operation actually completed, or rolled back
// to its prior state otherwise.
func RecoverIncomplete(ctx context.Context, pool *pgxpool.Pool) error {
	rows, err := pool.Query(ctx,
		`SELECT id, path, archive_blob_path, status FROM artifacts WHERE status IN ('archiving', 'restoring')`,
	)
	if err != nil {
		return fmt.Errorf("query incomplete artifacts: %w", err)
	}

	type incomplete struct {
		id, path, status string
		blobPath         *string
	}
	var pending []incomplete
	for rows.Next() {
		var p incomplete
		if err := rows.Scan(&p.id, &p.path, &p.blobPath, &p.status); err != nil {
			rows.Close()
			return fmt.Errorf("scan incomplete artifact: %w", err)
		}
		pending = append(pending, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, p := range pending {
		if err := recoverOne(ctx, pool, p.id, p.path, p.blobPath, p.status); err != nil {
			return fmt.Errorf("recover artifact %s: %w", p.id, err)
		}
	}
	return nil
}

func recoverOne(ctx context.Context, pool *pgxpool.Pool, id, path string, blobPath *string, status string) error {
	originalExists := pathExists(path)
	blobExists := blobPath != nil && pathExists(*blobPath)

	switch status {
	case "archiving":
		if blobExists {
			// compressDir writes via temp-file+atomic-rename (compress.go), so
			// blobExists is NEVER a sign of a half-written blob - only that
			// compression fully completed. The crash happened after that, during
			// the os.RemoveAll(path) that follows it in archiveOne, which is not
			// atomic for a directory: it can leave `path` partially deleted while
			// os.Stat(path) still succeeds (originalExists == true). Once the blob
			// is complete, the artifact's only valid copy IS the blob - finish the
			// delete (idempotent / safe to re-run against an already-fully-deleted
			// or partially-deleted directory) and mark archived. Never roll back to
			// `live` here: that would present a partially-destroyed directory as the
			// intact live artifact.
			if err := os.RemoveAll(path); err != nil {
				return fmt.Errorf("finish removing original after archiving: %w", err)
			}
			_, err := pool.Exec(ctx, `UPDATE artifacts SET status = 'archived', archived_at = now() WHERE id = $1`, id)
			return err
		}
		// No blob at all - nothing finished; roll back to live. The original is
		// still there (compress never got far enough to matter).
		_, err := pool.Exec(ctx, `UPDATE artifacts SET status = 'live' WHERE id = $1`, id)
		return err
	case "restoring":
		if originalExists && !blobExists {
			_, err := pool.Exec(ctx, `UPDATE artifacts SET status = 'live', restored_at = now(), archive_blob_path = NULL WHERE id = $1`, id)
			return err
		}
		_, err := pool.Exec(ctx, `UPDATE artifacts SET status = 'archived' WHERE id = $1`, id)
		return err
	default:
		return fmt.Errorf("unexpected status %q for incomplete artifact", status)
	}
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
