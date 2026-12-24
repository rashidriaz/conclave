CREATE EXTENSION IF NOT EXISTS vector;

ALTER TABLE requirements ADD COLUMN embedding vector(1536);

CREATE INDEX idx_requirements_embedding ON requirements
    USING hnsw (embedding vector_cosine_ops);
