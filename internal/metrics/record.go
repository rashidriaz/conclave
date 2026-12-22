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
func RecordTokenUsage(ctx context.Context, pool *pgxpool.Pool, runID, provider string, inputTokens, outputTokens int, costUSD float64) (id string, err error) {
	if err := pool.QueryRow(ctx,
		`INSERT INTO token_usage (run_id, provider, input_tokens, output_tokens, cost_usd)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		runID, provider, inputTokens, outputTokens, costUSD,
	).Scan(&id); err != nil {
		return "", fmt.Errorf("record token usage: %w", err)
	}
	return id, nil
}
