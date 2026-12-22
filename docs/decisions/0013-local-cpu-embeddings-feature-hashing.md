# 0013 — Feature-hashing for the local, CPU-only embedding model

## Context

Issue #7 asks for a local embedding model (CPU-only) for RAG similarity
ranking - no network call to an embeddings API, no GPU dependency.

## Hypothesis

A real local sentence-transformer (e.g. MiniLM) needs an ONNX (or similar)
runtime and model weights bundled per OS, the same cross-platform-binary
problem decisions 0008-0011 worked through for pgvector - a multi-day
infra task on its own. The feature-hashing trick (hash each token into a
fixed-width vector, signed, L2-normalized) is a legitimate local, CPU-only,
pure-Go embedding technique with no native dependency, and is good enough
for v1's keyword-overlap-driven retrieval.

## Decision

Ship `internal/retrieval.NewLocalEmbedder`, a feature-hashing embedder,
behind the package's `Embedder` interface. `EmbeddingDim = 384` (migration
0004) was picked to match a typical small sentence-transformer's output
width, so swapping the implementation later needs no new migration.

## Alternatives considered

- **ONNX Runtime + a MiniLM model**: real semantic embeddings, but adds a
  native runtime and per-OS model-weight bundling comparable in scope to
  the pgvector CI-build project. Deferred, not ruled out - the `Embedder`
  interface exists specifically so this can replace `hashEmbedder` without
  touching any caller.
- **A hosted embeddings API**: rejected outright - Issue #7 requires local,
  CPU-only, and a network dependency for every context assembly would also
  work against Conclave's offline-first orchestration model.

## Consequences

- Easier: zero new dependencies, deterministic, fast, no model weights to
  ship or version.
- Harder: similarity ranking only reflects keyword/n-gram overlap, not
  deep semantics - two paraphrased sentences with no shared words rank as
  unrelated.
- Revisit if: retrieval quality on real usage shows this ceiling matters in
  practice; swap `hashEmbedder` for an ONNX-backed implementation behind
  the same `Embedder` interface.
