package metrics

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Summary is a project's token/cost totals for one provider over a
// window.
type Summary struct {
	Provider     string
	InputTokens  int64
	OutputTokens int64
	CostUSD      float64
	RunCount     int64
}

// TokenUsageSummary totals token_usage for projectID since the given
// time, grouped by provider.
func TokenUsageSummary(ctx context.Context, pool *pgxpool.Pool, projectID string, since time.Time) ([]Summary, error) {
	rows, err := pool.Query(ctx, `
		SELECT tu.provider,
		       SUM(tu.input_tokens), SUM(tu.output_tokens), SUM(tu.cost_usd),
		       COUNT(DISTINCT tu.run_id)
		FROM token_usage tu
		JOIN runs r ON r.id = tu.run_id
		JOIN tickets t ON t.id = r.ticket_id
		WHERE t.project_id = $1::uuid AND tu.recorded_at >= $2
		GROUP BY tu.provider`,
		projectID, since,
	)
	if err != nil {
		return nil, fmt.Errorf("query token usage summary: %w", err)
	}
	defer rows.Close()

	var summaries []Summary
	for rows.Next() {
		var s Summary
		if err := rows.Scan(&s.Provider, &s.InputTokens, &s.OutputTokens, &s.CostUSD, &s.RunCount); err != nil {
			return nil, fmt.Errorf("scan token usage summary: %w", err)
		}
		summaries = append(summaries, s)
	}
	return summaries, rows.Err()
}

// HourlyBucket is one hour's total token usage.
type HourlyBucket struct {
	Hour        time.Time
	TotalTokens int64
}

// HourlyUsage buckets projectID's token usage into hourly totals since
// the given time - the raw series spike detection and peak/off-peak
// analysis both build on.
func HourlyUsage(ctx context.Context, pool *pgxpool.Pool, projectID string, since time.Time) ([]HourlyBucket, error) {
	rows, err := pool.Query(ctx, `
		SELECT date_trunc('hour', tu.recorded_at AT TIME ZONE 'UTC') AS hour,
		       SUM(tu.input_tokens + tu.output_tokens)
		FROM token_usage tu
		JOIN runs r ON r.id = tu.run_id
		JOIN tickets t ON t.id = r.ticket_id
		WHERE t.project_id = $1::uuid AND tu.recorded_at >= $2
		GROUP BY hour
		ORDER BY hour`,
		projectID, since,
	)
	if err != nil {
		return nil, fmt.Errorf("query hourly usage: %w", err)
	}
	defer rows.Close()

	var buckets []HourlyBucket
	for rows.Next() {
		var b HourlyBucket
		if err := rows.Scan(&b.Hour, &b.TotalTokens); err != nil {
			return nil, fmt.Errorf("scan hourly bucket: %w", err)
		}
		buckets = append(buckets, b)
	}
	return buckets, rows.Err()
}

// DetectSpikes flags every bucket whose usage exceeds multiplier times
// the mean of all buckets. A pure function over buckets (not the DB)
// so it's testable without a dataset, and reusable by HourlyUsage's
// caller for any multiplier it wants. ponytail: mean * multiplier is a
// simple threshold, not a real anomaly-detection model - swap in
// something like a rolling z-score if false positives/negatives become
// a real complaint.
func DetectSpikes(buckets []HourlyBucket, multiplier float64) []HourlyBucket {
	if len(buckets) == 0 {
		return nil
	}
	var total int64
	for _, b := range buckets {
		total += b.TotalTokens
	}
	mean := float64(total) / float64(len(buckets))
	threshold := mean * multiplier

	var spikes []HourlyBucket
	for _, b := range buckets {
		if float64(b.TotalTokens) > threshold {
			spikes = append(spikes, b)
		}
	}
	return spikes
}

// PeakOffPeak buckets usage by hour-of-day (0-23, UTC) and reports which
// hours are at or above the average across all 24 - a simple baseline
// for "peak/off-peak", not a statistical model.
type PeakOffPeak struct {
	ByHour    [24]int64
	PeakHours []int
}

// PeakOffPeakBreakdown computes projectID's PeakOffPeak since the given
// time.
func PeakOffPeakBreakdown(ctx context.Context, pool *pgxpool.Pool, projectID string, since time.Time) (PeakOffPeak, error) {
	rows, err := pool.Query(ctx, `
		SELECT EXTRACT(HOUR FROM tu.recorded_at AT TIME ZONE 'UTC')::int,
		       SUM(tu.input_tokens + tu.output_tokens)
		FROM token_usage tu
		JOIN runs r ON r.id = tu.run_id
		JOIN tickets t ON t.id = r.ticket_id
		WHERE t.project_id = $1::uuid AND tu.recorded_at >= $2
		GROUP BY 1`,
		projectID, since,
	)
	if err != nil {
		return PeakOffPeak{}, fmt.Errorf("query peak/off-peak breakdown: %w", err)
	}
	defer rows.Close()

	var result PeakOffPeak
	for rows.Next() {
		var hour int
		var total int64
		if err := rows.Scan(&hour, &total); err != nil {
			return PeakOffPeak{}, fmt.Errorf("scan peak/off-peak row: %w", err)
		}
		result.ByHour[hour] = total
	}
	if err := rows.Err(); err != nil {
		return PeakOffPeak{}, err
	}

	var total int64
	for _, v := range result.ByHour {
		total += v
	}
	average := float64(total) / 24
	for hour, v := range result.ByHour {
		if float64(v) >= average && v > 0 {
			result.PeakHours = append(result.PeakHours, hour)
		}
	}
	return result, nil
}
