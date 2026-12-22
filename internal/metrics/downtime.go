package metrics

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DowntimeWindow is a gap between two runs with no activity in between.
type DowntimeWindow struct {
	Start, End time.Time
	Duration   time.Duration
}

// Downtime finds every gap of at least minGap between one run's
// finished_at and the next run's started_at, for projectID, since the
// given time - the v1 baseline's "downtime" view: idle time between
// runs, not external-provider-outage detection.
func Downtime(ctx context.Context, pool *pgxpool.Pool, projectID string, since time.Time, minGap time.Duration) ([]DowntimeWindow, error) {
	rows, err := pool.Query(ctx, `
		SELECT r.started_at, r.finished_at
		FROM runs r
		JOIN tickets t ON t.id = r.ticket_id
		WHERE t.project_id = $1::uuid
		  AND r.started_at IS NOT NULL
		  AND r.started_at >= $2
		ORDER BY r.started_at`,
		projectID, since,
	)
	if err != nil {
		return nil, fmt.Errorf("query runs for downtime: %w", err)
	}
	defer rows.Close()

	type span struct {
		started  time.Time
		finished *time.Time
	}
	var spans []span
	for rows.Next() {
		var s span
		if err := rows.Scan(&s.started, &s.finished); err != nil {
			return nil, fmt.Errorf("scan run span: %w", err)
		}
		spans = append(spans, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var windows []DowntimeWindow
	for i := 1; i < len(spans); i++ {
		prevFinished := spans[i-1].finished
		if prevFinished == nil {
			// The previous run never finished (still running, or was
			// abandoned) - there's no defined end to measure a gap from.
			continue
		}
		gapStart := *prevFinished
		gapEnd := spans[i].started
		if gapEnd.After(gapStart) {
			if d := gapEnd.Sub(gapStart); d >= minGap {
				windows = append(windows, DowntimeWindow{Start: gapStart, End: gapEnd, Duration: d})
			}
		}
	}
	return windows, nil
}
