-- Issue #8's HITL decision log: one row per orchestrator-level pause
-- point between agent turns. "decisions" (0001) is the architecture
-- decision log (ADRs) - an unrelated concept with the same English word;
-- this is the human-in-the-loop approval/judgment log.
CREATE TABLE approval_requests (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id      uuid NOT NULL REFERENCES runs (id) ON DELETE CASCADE,
    summary     text NOT NULL,
    hitl_on     boolean NOT NULL,
    status      text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected', 'logged')),
    decided_by  text,
    decided_at  timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_approval_requests_run_id ON approval_requests (run_id);

-- The cross-agent review council: one row per role assigned to a run.
-- "provider" is the CLI (claude/codex) actually filling the role, kept
-- separate from "role" so the pairing rule (reviewer's provider must
-- differ from the author's) is a plain column comparison, not something
-- encoded in the role name itself.
CREATE TABLE review_assignments (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id      uuid NOT NULL REFERENCES runs (id) ON DELETE CASCADE,
    role        text NOT NULL CHECK (role IN ('author', 'reviewer')),
    provider    text NOT NULL CHECK (provider IN ('claude', 'codex')),
    verdict     text CHECK (verdict IN ('approve', 'changes_requested')),
    verdict_at  timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_review_assignments_run_id ON review_assignments (run_id);
