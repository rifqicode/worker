CREATE TABLE IF NOT EXISTS job_queues (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    job_id UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    data JSONB NOT NULL,
    action JSONB NOT NULL,
    attempts INTEGER NOT NULL DEFAULT 0,
    result JSONB NULL,
    status TEXT NOT NULL DEFAULT 'created',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP NULL
);

CREATE INDEX IF NOT EXISTS idx_job_queues_job_id ON job_queues (job_id);
CREATE INDEX IF NOT EXISTS idx_job_queues_status ON job_queues (status);