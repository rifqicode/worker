CREATE TABLE IF NOT EXISTS jobs (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    type TEXT NOT NULL,
    runner TEXT NOT NULL,
    priority TEXT NOT NULL DEFAULT 'normal',
    topic TEXT NOT NULL,

    status TEXT NOT NULL DEFAULT 'created',
    source JSONB NULL,
    action JSONB NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP NULL
);

CREATE INDEX IF NOT EXISTS idx_jobs_status ON jobs (status);
CREATE INDEX IF NOT EXISTS idx_jobs_priority ON jobs (priority);
CREATE INDEX IF NOT EXISTS idx_jobs_topic ON jobs (topic);
CREATE INDEX IF NOT EXISTS idx_jobs_runner ON jobs (runner);
CREATE INDEX IF NOT EXISTS idx_jobs_deleted_at ON jobs (deleted_at);