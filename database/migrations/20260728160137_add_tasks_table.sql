-- +goose Up
CREATE TYPE task_status AS ENUM (
    'PENDING', 
    'QUEUED', 
    'RUNNING', 
    'COMPLETED', 
    'FAILED', 
    'RETRYING', 
    'DEAD'
);

CREATE TABLE tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    queue_name VARCHAR(64) NOT NULL DEFAULT 'DEFAULT_QUEUE',
    task_type VARCHAR(255) NOT NULL,
    payload JSONB NOT NULL,
    priority INT NOT NULL DEFAULT 0,
    max_retries INT NOT NULL DEFAULT 3,
    retries_failed INT NOT NULL DEFAULT 0,
    status task_status NOT NULL DEFAULT 'PENDING',
    scheduled_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tasks_status_queue ON tasks (status, queue_name);
CREATE INDEX idx_tasks_scheduled ON tasks (scheduled_at) WHERE status = 'PENDING';

-- +goose Down
DROP TABLE tasks;
DROP TYPE task_status;
