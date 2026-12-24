# retrieval

Context assembly + RAG for the orchestrator's agent turns. Bounded-hop document-graph
traversal, pgvector similarity ranking, token-budget-aware fill.

## What it does

- `TraverseGraph` walks the `links` table (undirected, hop-limited, row-capped, cycle-safe) from
  a seed node.
- `RankBySimilarity` scores candidate decisions/requirements/tickets/sub-tasks by pgvector
  cosine distance, scoped strictly to the project (defense against a stray cross-project link).
- `AssembleContext` greedily fills a token budget: project playbooks first in full, then ranked
  candidates, preferring a retention summary over the full original content once one exists.
- `NewLocalEmbedder` is a CPU-only feature-hashing embedder (decision 0013) - no ONNX runtime or
  model weights bundled.
- `RunPeriodicRetentionSweep` summarizes aging rows on a ticker, mirroring `internal/git`'s sync
  loop pattern.

## API

See the package's own doc comments on `graph.go`, `rank.go`, `budget.go`, `embed.go`,
`retention.go` - `AssembleContext(ctx, pool, AssembleParams{...})` is the main entry point most
callers want.

## Usage

Not yet wired into a running orchestrator (Phase 2/3's `internal/orchestrator`/`internal/api`
don't exist on this branch's real git ancestry - see CONTEXT.md "Stack ancestry"). Built and
tested standalone, ready to call once that wiring lands.
