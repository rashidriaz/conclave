-- Local CPU-only embeddings (decision 0013) use a fixed 384-dim hashed
-- vector, not the 1536-dim OpenAI shape migration 0002 assumed before any
-- embedding-writing code existed.
DROP INDEX idx_requirements_embedding;
ALTER TABLE requirements DROP COLUMN embedding;
ALTER TABLE requirements ADD COLUMN embedding vector(384);
CREATE INDEX idx_requirements_embedding ON requirements
    USING hnsw (embedding vector_cosine_ops);

ALTER TABLE requirements ADD COLUMN summary text;
ALTER TABLE requirements ADD COLUMN summarized_at timestamptz;

ALTER TABLE decisions ADD COLUMN embedding vector(384);
ALTER TABLE decisions ADD COLUMN summary text;
ALTER TABLE decisions ADD COLUMN summarized_at timestamptz;
CREATE INDEX idx_decisions_embedding ON decisions
    USING hnsw (embedding vector_cosine_ops);

ALTER TABLE tickets ADD COLUMN embedding vector(384);
ALTER TABLE tickets ADD COLUMN summary text;
ALTER TABLE tickets ADD COLUMN summarized_at timestamptz;
CREATE INDEX idx_tickets_embedding ON tickets
    USING hnsw (embedding vector_cosine_ops);

ALTER TABLE sub_tasks ADD COLUMN embedding vector(384);
ALTER TABLE sub_tasks ADD COLUMN summary text;
ALTER TABLE sub_tasks ADD COLUMN summarized_at timestamptz;
CREATE INDEX idx_sub_tasks_embedding ON sub_tasks
    USING hnsw (embedding vector_cosine_ops);

-- Playbook content gets fed to the main agent in full, ahead of any
-- ranked candidate (Issue #8), so it has no retention/summary columns.
CREATE TABLE playbooks (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    title      text NOT NULL,
    body       text NOT NULL,
    embedding  vector(384),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_playbooks_project_id ON playbooks (project_id);
CREATE INDEX idx_playbooks_embedding ON playbooks
    USING hnsw (embedding vector_cosine_ops);

-- The document graph (decision 0006): plain foreign-key-shaped edges
-- between any two entities, traversed via a bounded-hop recursive CTE
-- rather than a graph database. A link is undirected for traversal
-- purposes; src/dst only record which side created the reference.
-- ponytail: src_id/dst_id are not FKs (polymorphic across 5 tables, no
-- single column to reference) so a link can point at a deleted row or,
-- if ever inserted carelessly, a different project's row; retrieval.rank
-- re-checks project_id when it reads content back, so a stray link can
-- surface no other project's data even if one existed. Add per-type FK
-- trigger validation if dangling links become a real operational problem.
CREATE TABLE links (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    src_type   text NOT NULL CHECK (src_type IN ('ticket', 'sub_task', 'decision', 'requirement', 'playbook')),
    src_id     uuid NOT NULL,
    dst_type   text NOT NULL CHECK (dst_type IN ('ticket', 'sub_task', 'decision', 'requirement', 'playbook')),
    dst_id     uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_links_src ON links (project_id, src_type, src_id);
CREATE INDEX idx_links_dst ON links (project_id, dst_type, dst_id);
