-- Issue #11's observability v1 baseline: token consumption/cost per run,
-- recorded per provider so usage can be broken down, aggregated into
-- spikes/peak-off-peak/downtime/resource-use views entirely in Postgres
-- - VictoriaMetrics/Grafana stays optional/additive, not a day-one
-- dependency, per the issue.
CREATE TABLE token_usage (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id           uuid NOT NULL REFERENCES runs (id) ON DELETE CASCADE,
    provider         text NOT NULL CHECK (provider IN ('claude', 'codex')),
    -- Caller-supplied identity for the one usage event this row represents
    -- (e.g. the provider CLI's own turn/request id) - a redelivered report
    -- of the same event must not double-count tokens/cost.
    idempotency_key  text NOT NULL,
    input_tokens     integer NOT NULL,
    output_tokens    integer NOT NULL,
    cost_usd         numeric(12, 6) NOT NULL DEFAULT 0,
    recorded_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (run_id, provider, idempotency_key)
);
CREATE INDEX idx_token_usage_run_id ON token_usage (run_id);
CREATE INDEX idx_token_usage_recorded_at ON token_usage (recorded_at);
