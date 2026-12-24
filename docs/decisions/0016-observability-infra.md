# 0016 — Observability infra: hand-rolled metrics exporter, Docker-log-driven shipping

**Status: proposed — pending user approval.** The decision to add Grafana/Loki/Prometheus is
user-directed (CV-42); the specific technical choices below (hand-rolled exporter vs.
`prometheus/client_golang`, Docker-log-driven shipping vs. an app-side Loki client) are this
session's own engineering judgment, made under the "don't block, log it, discuss in the
morning" directive, not something the user specified. Revisit on review.

## Context

CV-42 asks for real infra behind CV-16's app-level dashboard (`internal/metrics`, which
aggregates entirely in Postgres): a metrics endpoint per Go service, and Grafana/Loki/Prometheus
to visualize it. Two open questions: what exposes the `/metrics` endpoint, and how do logs reach
Loki.

## Decision

- **`internal/observability`** hand-rolls a minimal Prometheus text-exposition writer (a few
  gauges, a generic request-count+duration-sum registry keyed by method/path/status) rather than
  adding `prometheus/client_golang`. That library isn't already a dependency of this module, and
  the metric shapes this phase needs don't need its full registry/label-cardinality machinery.
- **`internal/middleware.Metrics`** feeds the registry from any service that includes it
  alongside the existing `Logging` middleware (CV-41) - order between the two doesn't matter,
  since each only reads what the handler already wrote.
- **Promtail tails Docker's own JSON log driver output** (via `docker_sd_configs` against the
  Docker socket) instead of Conclave writing to a file or pushing to Loki itself. Every Go
  service's structured JSON logs (`internal/clog`, decision via CV-39) already go to stdout;
  Docker captures that as JSON Lines on disk, and Promtail reads it directly - no app-side
  log-shipping code needed.
- The whole stack (`deploy/observability/docker-compose.yml` + configs) is additive: nothing in
  Conclave's baseline experience depends on it running. `prometheus.yml`'s scrape target is a
  placeholder (`host.docker.internal:8080`) since no Go service's HTTP server runs yet on this
  branch - update it once the Phase 2/3 orchestrator wiring (still blocked, see CONTEXT.md
  "Stack ancestry") stands one up.

## Alternatives considered

- **`prometheus/client_golang`**: the standard choice for a growing metrics surface, with proper
  label-cardinality safety and histogram support this hand-rolled version lacks. Revisit once
  Conclave's metric surface grows past a few gauges and one counter/sum pair.
- **App-side log shipping (a Loki client library, pushing directly)**: rejected - couples every
  service to Loki's availability and adds a dependency + retry/buffering logic for something
  Docker's log driver + Promtail already solve for free, given structured logs already exist.

## Consequences

- Easier: no new Go dependency for metrics; no log-shipping code in any service at all.
- Harder: the hand-rolled exporter has no histogram (percentile latency needs a client library
  or a change here); Promtail's Docker-socket access needs a privileged-ish mount
  (`/var/run/docker.sock`), a real but standard tradeoff for Docker-log scraping.
- Revisit if: Conclave's metric surface outgrows gauges + counter/sum (switch to
  `prometheus/client_golang`), or a non-Docker deployment target (e.g. a bare-metal service) is
  added, where Promtail would need a different scrape config (file-based, not Docker-socket).
