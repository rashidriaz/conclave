# metrics

Token/cost recording per run and provider, with aggregation entirely in Postgres + Go.

## What it does

- `RecordTokenUsage`: logs one run's input/output tokens and cost for a provider.
- `TokenUsageSummary`: per-provider totals.
- `HourlyUsage` + `DetectSpikes`: hourly token buckets and a pure mean-times-multiplier spike
  detector.
- `PeakOffPeakBreakdown`: 24-hour-of-day usage distribution.
- `Downtime`: gaps between consecutive runs past a minimum threshold.
- `ResourceUse`: per-provider total run duration (de-duplicated per run via `DISTINCT ON`, so a
  run touching multiple providers isn't double-counted).

For the infra behind a dashboard (scrape endpoint, Grafana/Loki/Prometheus), see
[docs/observability/](../../observability/README.md) and `internal/observability` - this
package aggregates in Postgres; that one exposes a `/metrics` endpoint for Prometheus.

## API

See `record.go`, `aggregate.go`, `downtime.go`, `resource.go`.

## Usage

Not yet wired into a running orchestrator (same Phase 2/3 gap noted across these modules - see
CONTEXT.md "Stack ancestry").
