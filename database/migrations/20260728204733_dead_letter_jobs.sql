-- +goose Up
CREATE TABLE dead_letter_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    queue_name VARCHAR(64) NOT NULL,
    task_type VARCHAR(128) NOT NULL,
    payload JSONB NOT NULL,
    failed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    retries_attempted INT NOT NULL,
    final_error TEXT NOT NULL
);

CREATE INDEX idx_dlq_task_type ON dead_letter_jobs (task_type);

-- +goose Down
DROP TABLE dead_letter_jobs;
