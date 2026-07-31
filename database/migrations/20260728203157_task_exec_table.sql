-- +goose Up
CREATE TABLE task_executions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    worker_id VARCHAR(128) NOT NULL,
    attempt_number INT NOT NULL,
    error_message TEXT,
    stack_trace TEXT,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ
);

CREATE INDEX idx_task_executions_task_id ON task_executions (task_id);

-- +goose Down
DROP TABLE task_executions;

