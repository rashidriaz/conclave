# Dashboard: Conclave overview

File: `deploy/observability/grafana/dashboards/conclave-overview.json` (uid `conclave-overview`).
Auto-provisioned into the "Conclave" folder on Grafana startup.

## Panels

| Panel | Query |
|---|---|
| Goroutines | `conclave_goroutines` |
| Heap allocated (bytes) | `conclave_heap_alloc_bytes` |
| HTTP requests by status | `sum by (status) (rate(conclave_http_requests_total[1m]))` |

## Datasource

Prometheus (provisioned in `grafana/provisioning/datasources/datasources.yaml`, uid
`Prometheus`).

Starter dashboard - add a panel here as new metrics show up, rather than opening a new one per
metric.
