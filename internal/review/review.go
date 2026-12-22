// Package review implements the cross-agent review council: a run's
// reviewer is always the opposite CLI provider from its author, and
// roles are provider-agnostic - which CLI fills a role is a separate
// column, not baked into the role name.
package review

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Providers Conclave orchestrates.
const (
	ProviderClaude = "claude"
	ProviderCodex  = "codex"
)

// AssignReviewProvider returns the provider that must review work
// authored by authorProvider - always the other one. This is the whole
// "cross-agent" rule: a structural pairing function, not a configurable
// policy a run could opt out of.
func AssignReviewProvider(authorProvider string) (string, error) {
	switch authorProvider {
	case ProviderClaude:
		return ProviderCodex, nil
	case ProviderCodex:
		return ProviderClaude, nil
	default:
		return "", fmt.Errorf("unknown provider %q", authorProvider)
	}
}

// RecordAssignment records who (which provider) is filling which role
// for runID.
func RecordAssignment(ctx context.Context, pool *pgxpool.Pool, runID, role, provider string) (id string, err error) {
	if err := pool.QueryRow(ctx,
		`INSERT INTO review_assignments (run_id, role, provider) VALUES ($1, $2, $3) RETURNING id`,
		runID, role, provider,
	).Scan(&id); err != nil {
		return "", fmt.Errorf("record review assignment: %w", err)
	}
	return id, nil
}

// RecordVerdict records a reviewer's verdict on an assignment.
func RecordVerdict(ctx context.Context, pool *pgxpool.Pool, assignmentID, verdict string) error {
	tag, err := pool.Exec(ctx,
		`UPDATE review_assignments SET verdict = $1, verdict_at = now() WHERE id = $2`,
		verdict, assignmentID,
	)
	if err != nil {
		return fmt.Errorf("record review verdict: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("review assignment %s not found", assignmentID)
	}
	return nil
}
