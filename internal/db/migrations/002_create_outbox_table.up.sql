CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE outboxes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    created_at TIMESTAMP WITH TIME ZONE,
    updated_at TIMESTAMP WITH TIME ZONE,
    deleted_at TIMESTAMP WITH TIME ZONE,

    identifier VARCHAR(255) NOT NULL UNIQUE,
    handler VARCHAR(255) NOT NULL,
    failed_count INTEGER DEFAULT 0,
    last_error TEXT,
    last_processed_at TIMESTAMP WITH TIME ZONE,
    prioritize BOOLEAN DEFAULT FALSE,
    status VARCHAR(128) DEFAULT "QUEUED",
    data JSONB
);

CREATE INDEX idx_outboxes_deleted_at ON outboxes (deleted_at);