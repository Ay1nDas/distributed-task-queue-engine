-- name: CreateTask :one
INSERT INTO tasks (id, queue_name, task_type, payload, priority, max_retries, status)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetTaskByID :one
SELECT * FROM tasks WHERE id = $1;

-- name: UpdateTaskStatus :exec
UPDATE tasks 
SET status = $1, updated_at = NOW() 
WHERE id = $2;
