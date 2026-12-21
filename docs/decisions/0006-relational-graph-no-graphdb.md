# 0006 — Relational tables + recursive CTEs for the document graph, not a graph DB

## Context

Tickets, decisions, requirements, tests and tasks reference each other —
"the graph need" — and context assembly must traverse those references
within a bounded hop limit.

## Hypothesis

A bounded-hop traversal (a small, fixed maximum depth) expressed as a
recursive CTE over ordinary foreign-key tables will meet the actual need —
graph-shaped queries over a small, bounded neighborhood — without the
operational cost of running and supervising a separate graph database
server, since Conclave never needs unbounded-depth graph queries like
full Cypher pattern matching.

## Decision

Plain relational tables with foreign keys, traversed via recursive CTEs,
hop-limited. The candidate-row count is also capped before ranking so a
high-fan-out neighborhood can't make retrieval cost unbounded as the corpus
grows.

## Alternatives considered

- **Apache AGE** (Cypher-on-Postgres extension): adds real graph-query
  power (variable-length paths, pattern matching) but is unneeded weight
  for bounded-hop traversal, which recursive CTEs already express. Kept
  as an explicit future option — see Consequences.
- **A standalone graph DB server** (Neo4j etc.): same reasoning as a
  separate vector DB in [0005](0005-pgvector-vector-search.md) — a second
  process to supervise for a workload the single embedded Postgres
  instance already covers.

## Consequences

- Easier: one database, ordinary SQL, no new query language to operate;
  traversal cost is explicitly bounded by both hop limit and row cap.
- Harder: a genuine need for unbounded-depth or complex pattern-matching
  graph queries would require either much more elaborate recursive SQL or
  revisiting this decision.
- Revisit if: a real use case needs Cypher-style pattern matching that
  recursive CTEs can't express reasonably — AGE can be added later as just
  another extension on the same Postgres instance, not a new service.
