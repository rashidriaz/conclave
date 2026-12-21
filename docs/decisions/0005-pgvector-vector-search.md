# 0005 — pgvector for similarity search, not hand-rolled cosine

## Context

Context assembly (Phase 6) ranks candidate documents/decisions by embedding
similarity within a bounded-hop graph traversal.

## Hypothesis

Postgres' native `pgvector` extension (ANN indexing, native distance
operators) will outperform and outlast a hand-rolled cosine-similarity scan
in application code, at every corpus size the single-user, single-machine
deployment will realistically reach.

## Decision

`pgvector`, as a native Postgres extension on the same embedded instance
decided in [0004](0004-embedded-postgres.md). Similarity ranking is a SQL
query (`<=>` distance operator), not an application-level loop over rows.

## Alternatives considered

- **Hand-rolled cosine similarity in Go**: avoids the extension-provisioning
  risk flagged in 0004, but reimplements indexing/ranking that `pgvector`
  already solves, and scales linearly with corpus size with no index
  acceleration.
- **A dedicated vector database** (e.g. a standalone ANN service): adds a
  second database process to supervise for a workload `pgvector` already
  covers inside the single embedded Postgres instance.

## Consequences

- Easier: one database to supervise, back up, and reason about
  transactionally; ranking is ordinary SQL joined against the relational
  graph tables.
- Harder: depends entirely on 0004's `pgvector`-provisioning check passing
  on all three target OSes — this decision has no fallback of its own if
  that check fails.
- Revisit if: 0004 is revisited.
