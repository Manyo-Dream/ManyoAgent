-- ManyoAgent RAG — 初始化 pgvector 扩展和表结构
CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE IF NOT EXISTS documents (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agent_name TEXT NOT NULL DEFAULT 'shared',
    source     TEXT NOT NULL,
    title      TEXT NOT NULL,
    content    TEXT,
    hash       TEXT NOT NULL,
    metadata   JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_documents_hash
    ON documents (hash) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS chunks (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id  UUID REFERENCES documents(id) ON DELETE CASCADE,
    agent_name   TEXT NOT NULL DEFAULT 'shared',
    chunk_index  INT NOT NULL,
    content      TEXT NOT NULL,
    content_hash TEXT,
    token_count  INT,
    embedding    VECTOR(1024),
    metadata     JSONB DEFAULT '{}',
    created_at   TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_chunks_doc_order
    ON chunks (document_id, chunk_index);
CREATE INDEX IF NOT EXISTS idx_chunks_agent
    ON chunks (agent_name);
