# Observability

Additive infra behind `internal/metrics`' Postgres-side aggregation: a Prometheus-scrapeable
metrics endpoint and a Grafana/Loki/Prometheus stack. See [decision 0016](../decisions/0016-observability-infra.md)
for why it's hand-rolled rather than `prometheus/client_golang`, and why Promtail tails Docker's
log driver instead of app-side log shipping.

Run it: `docker compose -f deploy/observability/docker-compose.yml up`

- [prometheus.md](prometheus.md) - scrape config, the metrics it collects
- [loki.md](loki.md) - log shipping (Promtail + Docker's log driver)
- [grafana/](grafana/) - one file per dashboard

Nothing in Conclave's baseline experience depends on this stack running.
