# Prometheus

Config: `deploy/observability/prometheus.yml`. Scrapes `internal/observability.Registry`'s
`/metrics` endpoint every 15s.

**Placeholder scrape target**: `host.docker.internal:8080`. No Go service's HTTP server runs yet
on this branch (orchestrator/API wiring still blocked - see CONTEXT.md "Stack ancestry"). Update
the target once a real service mounts `observability.Registry.Handler()`.

## Metrics exposed

| Metric | Type | Labels |
|---|---|---|
| `conclave_goroutines` | gauge | - |
| `conclave_heap_alloc_bytes` | gauge | - |
| `conclave_http_requests_total` | counter | `method`, `path`, `status` |
| `conclave_http_request_duration_seconds_sum` | counter | `method`, `path`, `status` |

The last two are fed by `internal/middleware.Metrics`.
