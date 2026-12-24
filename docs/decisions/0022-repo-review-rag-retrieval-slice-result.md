# 0022 — Repo-review RAG skill: retrieval-quality validation result (decision 0018's vertical slice)

## Context

Decision 0018 proposed a repo-review RAG skill but flagged it "proposed — pending user review,"
and named its own first real step: "a small vertical slice (index `docs/decisions/` only, one
hard-coded test diff, no hook wiring yet) to validate the retrieval-quality assumption before
building the full pre-commit-blocking pipeline." This decision records that slice's result.

## What was built

`internal/reporeview` (new package):

- `ChunkDecisions`/`chunkOneDoc` — splits every `docs/decisions/*.md` file into one chunk per
  `## ` section (Context, Decision, Alternatives, Consequences), keeping the doc's own H1 title
  alongside each chunk for better signal.
- `RankByRelevance` — embeds every chunk and a query string with `internal/retrieval.Embedder`
  (decision 0013's feature-hashing embedder — reused, not reinvented) and ranks by cosine
  similarity (a plain dot product, since the embedder's vectors are already L2-normalized).
  Deliberately **in-memory, no DB round trip** for this slice: the question being tested is
  whether the embedding technique itself surfaces the right decision, not whether a pgvector
  query plan is correct — `internal/retrieval.RankBySimilarity` is schema-bound to a user's own
  project data (tickets/requirements/sub-tasks), not this repo's own `docs/decisions/`, so this
  slice doesn't reuse that function directly; it reuses the embedder underneath it.

## Result: retrieval quality holds for the one hard-coded test diff

Two test diffs, neither a real git diff (plain representative text, matching 0018's "one
hard-coded test diff"):

- A diff shaped like a commit that reintroduces embedded-Postgres self-provisioning — exactly
  what decision 0015 removed. Ranked against all 14 decision docs' chunks, decision 0015's
  `Decision` section lands in the top 3 by cosine similarity.
- A control diff about an unrelated frontend fix (Tabs reconciliation), to prove the ranking
  discriminates rather than always surfacing 0015 regardless of query — it does not rank 0015
  first for this one.

Both assertions are enforced as tests (`internal/reporeview/retrieve_test.go`), not just a
one-off manual check, so this result stays verified as the decision set grows.

## Consequences

- The feature-hashing embedder (decision 0013), built for a different purpose (a user's own
  project RAG), is good enough for this purpose too — no new embedding model or infra needed to
  proceed.
- Next step per decision 0018, now unblocked: the full indexing/review/blocking/dismissal
  pipeline (an LLM call over the retrieved decisions, the pre-commit hook, the dismissal store).
  Still not built here — this decision only closes out the validation step.
- Revisit if: the decision set grows large enough that keyword-overlap-driven ranking stops
  reliably surfacing the right entry (the same caveat decision 0013 already names for its
  intended use) — swap the embedder behind the same `Embedder` interface, nothing in
  `internal/reporeview` would need to change.
