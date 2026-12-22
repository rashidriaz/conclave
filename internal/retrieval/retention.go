package retrieval

import (
	"context"
	"fmt"
	"log"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Summarizer compresses a piece of content for retention.
type Summarizer interface {
	Summarize(content string) string
}

// truncateSummarizer is a ponytail stand-in for Summarizer: it truncates
// rather than calling an LLM. Swap for a real CLI-subprocess-driven
// summarizer (claude/codex exec) once the orchestrator integration point
// from Phases 2/3 exists on this branch - same gap Phase 5's git package
// already flags for its own wiring.
type truncateSummarizer struct {
	maxChars int
}

// NewTruncateSummarizer returns the ponytail stand-in Summarizer.
func NewTruncateSummarizer(maxChars int) Summarizer {
	if maxChars < 0 {
		maxChars = 0
	}
	return truncateSummarizer{maxChars: maxChars}
}

func (t truncateSummarizer) Summarize(content string) string {
	if utf8.RuneCountInString(content) <= t.maxChars {
		return content
	}
	runes := []rune(content)
	return string(runes[:t.maxChars]) + "…"
}

// retentionTarget names one content table and the SQL expression that
// builds its summarizable content. Both are fixed, compile-time values,
// never user input, so building SQL with fmt.Sprintf here carries no
// injection risk.
type retentionTarget struct {
	table      string
	contentSQL string
}

var retentionTargets = []retentionTarget{
	{"decisions", "title || ': ' || context"},
	{"requirements", "title || ': ' || body"},
	{"tickets", "title"},
	{"sub_tasks", "title"},
}

// RunRetentionSweep summarizes every row older than horizon that has no
// summary yet (Issue #7's retention-horizon summarization job). It never
// deletes or overwrites the original row - summary/summarized_at are
// additive columns context assembly can prefer once a row crosses the
// horizon, without losing the source.
func RunRetentionSweep(ctx context.Context, pool *pgxpool.Pool, summarizer Summarizer, horizon time.Duration) error {
	cutoff := time.Now().Add(-horizon)
	for _, target := range retentionTargets {
		if err := sweepTarget(ctx, pool, summarizer, target, cutoff); err != nil {
			return err
		}
	}
	return nil
}

func sweepTarget(ctx context.Context, pool *pgxpool.Pool, summarizer Summarizer, target retentionTarget, cutoff time.Time) error {
	rows, err := pool.Query(ctx,
		fmt.Sprintf(`SELECT id, %s FROM %s WHERE created_at < $1 AND summary IS NULL`, target.contentSQL, target.table),
		cutoff,
	)
	if err != nil {
		return fmt.Errorf("query %s for retention: %w", target.table, err)
	}

	type pendingRow struct {
		id      string
		content string
	}
	var pending []pendingRow
	for rows.Next() {
		var p pendingRow
		if err := rows.Scan(&p.id, &p.content); err != nil {
			rows.Close()
			return fmt.Errorf("scan %s row for retention: %w", target.table, err)
		}
		pending = append(pending, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, p := range pending {
		summary := summarizer.Summarize(p.content)
		if _, err := pool.Exec(ctx,
			// summary IS NULL guards against a concurrent sweep (or a
			// retry) that already summarized this row between the
			// SELECT above and this UPDATE, so neither overwrites the
			// other's result.
			fmt.Sprintf(`UPDATE %s SET summary = $1, summarized_at = now() WHERE id = $2 AND summary IS NULL`, target.table),
			summary, p.id,
		); err != nil {
			return fmt.Errorf("update %s summary: %w", target.table, err)
		}
	}
	return nil
}

// RunPeriodicRetentionSweep calls RunRetentionSweep on the given interval
// until ctx is cancelled, the same ticker-loop shape as internal/git's
// RunPeriodicSync. A sweep failure is logged and retried next tick, never
// fatal.
func RunPeriodicRetentionSweep(ctx context.Context, pool *pgxpool.Pool, summarizer Summarizer, horizon, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := RunRetentionSweep(ctx, pool, summarizer, horizon); err != nil {
				log.Printf("retrieval: retention sweep: %v", err)
			}
		}
	}
}
