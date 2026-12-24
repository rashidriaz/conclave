-- Issue #10's per-project TTL and archive path, configurable in
-- Settings. Default 90 days, per the issue.
ALTER TABLE projects
    ADD COLUMN ttl_days     integer NOT NULL DEFAULT 90,
    ADD COLUMN archive_path text    NOT NULL DEFAULT '';

-- One row per bulky file artifact a run produced (a worktree, logs).
-- The TTL clock starts at the owning run's terminal state - reusing
-- runs.finished_at rather than adding a second "terminal" concept, since
-- a run is already terminal exactly when finished_at is set. restored_at
-- lets a reopened artifact's TTL restart from the restore, not the
-- original finish, without touching runs.finished_at itself.
-- "archiving"/"restoring" are the named intermediate-state flags a
-- startup crash-recovery sweep looks for.
CREATE TABLE artifacts (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id           uuid NOT NULL REFERENCES runs (id) ON DELETE CASCADE,
    kind             text NOT NULL,
    path             text NOT NULL,
    status           text NOT NULL DEFAULT 'live' CHECK (status IN ('live', 'archiving', 'archived', 'restoring')),
    archive_blob_path text,
    archived_at      timestamptz,
    restored_at      timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_artifacts_run_id ON artifacts (run_id);
CREATE INDEX idx_artifacts_status ON artifacts (status);
