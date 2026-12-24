package metrics

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ResourceUsage is one provider's total wall-clock run time over a
// window - the v1 baseline's "resource use" view.
type ResourceUsage struct {
	Provider      string
	TotalDuration time.Duration
	RunCount      int64
}

// ResourceUse sums each provider's completed runs' wall-clock duration
// for projectID since the given time. A run's provider is taken from
// its earliest-recorded token_usage row - a run normally has one
// provider throughout, so this avoids double-counting a run's duration
// across multiple usage rows without needing a separate runs.provider
// column.
func ResourceUse(ctx context.Context, pool *pgxpool.Pool, projectID string, since time.Time) ([]ResourceUsage, error) {
	rows, err := pool.Query(ctx, `
		SELECT provider, SUM(duration_seconds), COUNT(*)
		FROM (
			SELECT DISTINCT ON (r.id)
			       r.id,
			       tu.provider,
			       EXTRACT(EPOCH FROM (r.finished_at - r.started_at)) AS duration_seconds
			FROM runs r
			JOIN tickets t ON t.id = r.ticket_id
			JOIN token_usage tu ON tu.run_id = r.id
			WHERE t.project_id = $1::uuid
			  AND r.started_at IS NOT NULL
			  AND r.finished_at IS NOT NULL
			  AND r.started_at >= $2
			ORDER BY r.id, tu.recorded_at
		) per_run
		GROUP BY provider`,
		projectID, since,
	)
	if err != nil {
		return nil, fmt.Errorf("query resource use: %w", err)
	}
	defer rows.Close()

	var usages []ResourceUsage
	for rows.Next() {
		var provider string
		var totalSeconds float64
		var runCount int64
		if err := rows.Scan(&provider, &totalSeconds, &runCount); err != nil {
			return nil, fmt.Errorf("scan resource use row: %w", err)
		}
		usages = append(usages, ResourceUsage{
			Provider:      provider,
			TotalDuration: time.Duration(totalSeconds * float64(time.Second)),
			RunCount:      runCount,
		})
	}
	return usages, rows.Err()
}
