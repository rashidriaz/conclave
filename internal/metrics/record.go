// Package metrics implements Issue #11's observability v1 baseline:
// token consumption/cost recording and the aggregations an in-app
// dashboard needs (spikes, peak/off-peak, downtime, resource use) -
// entirely in Postgres, since VictoriaMetrics/Grafana stays
// optional/additive rather than a day-one dependency.
package metrics

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// RecordTokenUsage records one provider's token/cost usage for a run.
// idempotencyKey must identify the one usage event being reported (e.g. the
// provider CLI's own turn/request id) - a second call with the same
// (runID, provider, idempotencyKey) is a no-op that returns the
// already-recorded row's id instead of inserting a duplicate, so a
// redelivered usage report never double-counts tokens or cost.
func RecordTokenUsage(ctx context.Context, pool *pgxpool.Pool, runID, provider, idempotencyKey string, inputTokens, outputTokens int, costUSD float64) (id string, err error) {
	if err := pool.QueryRow(ctx,
		`INSERT INTO token_usage (run_id, provider, idempotency_key, input_tokens, output_tokens, cost_usd)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (run_id, provider, idempotency_key) DO UPDATE SET id = token_usage.id
		 RETURNING id`,
		runID, provider, idempotencyKey, inputTokens, outputTokens, costUSD,
	).Scan(&id); err != nil {
		return "", fmt.Errorf("record token usage: %w", err)
	}
	return id, nil
}
