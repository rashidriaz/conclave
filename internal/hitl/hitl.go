// Package hitl implements Issue #8's human-in-the-loop decision log:
// orchestrator-level pauses between agent turns, not CLI interactive
// prompts, defaulting on.
package hitl

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Gate decides whether a run pauses for human approval between turns.
// HITL defaults on; turning it off does not skip logging - it changes
// what gets logged, from every pause to judgment-level decisions only.
type Gate struct {
	pool       *pgxpool.Pool
	hitlOn     bool
	isJudgment func(summary string) bool
}

// DefaultIsJudgment treats every request as judgment-level unless told
// otherwise - the safe default when HITL is off: log everything rather
// than risk silently dropping something that mattered.
func DefaultIsJudgment(string) bool { return true }

// NewGate returns a Gate. hitlOn defaults true at the call site that
// constructs the orchestrator's run loop, per Issue #8 - this
// constructor takes it explicitly rather than hardcoding true so a test
// or an explicit user setting can still turn it off.
func NewGate(pool *pgxpool.Pool, hitlOn bool, isJudgment func(summary string) bool) *Gate {
	if isJudgment == nil {
		isJudgment = DefaultIsJudgment
	}
	return &Gate{pool: pool, hitlOn: hitlOn, isJudgment: isJudgment}
}

// RequestApproval records a pause point for runID. With HITL on, it
// always logs as "pending" and the caller must block on Decide. With
// HITL off, a non-judgment-level summary is skipped entirely (not
// logged at all) and a judgment-level one is logged as "logged" - never
// blocking either way.
func (g *Gate) RequestApproval(ctx context.Context, runID, summary string) (id string, blocking bool, err error) {
	if !g.hitlOn && !g.isJudgment(summary) {
		return "", false, nil
	}

	status := "pending"
	if !g.hitlOn {
		status = "logged"
	}

	if err := g.pool.QueryRow(ctx,
		`INSERT INTO approval_requests (run_id, summary, hitl_on, status) VALUES ($1, $2, $3, $4) RETURNING id`,
		runID, summary, g.hitlOn, status,
	).Scan(&id); err != nil {
		return "", false, fmt.Errorf("record approval request: %w", err)
	}
	return id, g.hitlOn, nil
}

// Decide resolves a pending approval request. Only meaningful for a
// request RequestApproval returned as blocking.
func (g *Gate) Decide(ctx context.Context, requestID, decidedBy string, approved bool) error {
	status := "approved"
	if !approved {
		status = "rejected"
	}
	tag, err := g.pool.Exec(ctx,
		`UPDATE approval_requests SET status = $1, decided_by = $2, decided_at = now()
		 WHERE id = $3 AND status = 'pending'`,
		status, decidedBy, requestID,
	)
	if err != nil {
		return fmt.Errorf("decide approval request: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("approval request %s is not pending", requestID)
	}
	return nil
}
