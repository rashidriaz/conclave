# Loki

Config: `deploy/observability/loki-config.yaml` (Loki) + `promtail-config.yaml` (Promtail).

No app-side log-shipping code exists or is needed: every Go service's structured JSON logs
(`internal/clog`) already go to stdout, Docker captures that via its own JSON log driver, and
Promtail tails it directly via `docker_sd_configs` against the Docker socket - no file paths or
Loki client library wired into any service.

## Querying

In Grafana's Loki datasource, filter by the `container` label Promtail attaches
(`{container="<name>"}`), then parse the JSON body for `service`, `correlation_id`, `level`,
`msg`, and (for Error-level records) `error`/`stack`.

## Retention

168h (7 days), set in `loki-config.yaml`'s `limits_config.retention_period`.
