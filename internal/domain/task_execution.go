package domain

import (
	"time"

	"github.com/google/uuid"
)

// TaskExecution represents a single attempt to run a task by a worker.
type TaskExecution struct {
	ID            string     `json:"id" db:"id"`
	TaskID        string     `json:"task_id" db:"task_id"`
	WorkerID      string     `json:"worker_id" db:"worker_id"`
	AttemptNumber int        `json:"attempt_number" db:"attempt_number"`
	ErrorMessage  string     `json:"error_message,omitempty" db:"error_message"`
	StackTrace    string     `json:"stack_trace,omitempty" db:"stack_trace"`
	StartedAt     time.Time  `json:"started_at" db:"started_at"`
	CompletedAt   *time.Time `json:"completed_at,omitempty" db:"completed_at"`
}

type WorkerConfig struct {
	WorkerID        string
	Concurrency     int
	PollInterval    time.Duration
	ShutdownTimeout time.Duration
}

// Initialize a record when a worker picks up a task.
func NewExecution(taskID, workerID string, attemptNumber int) *TaskExecution {
	return &TaskExecution{
		ID:            uuid.New().String(),
		TaskID:        taskID,
		WorkerID:      workerID,
		AttemptNumber: attemptNumber,
		StartedAt:     time.Now().UTC(),
	}
}

// Mark the execution attempt as successful.
func (e *TaskExecution) Complete() {
	now := time.Now().UTC()
	e.CompletedAt = &now
}

// Record the error and stack trace when an attempt fails.
func (e *TaskExecution) Fail(err error, stackTrace string) {
	now := time.Now().UTC()
	e.CompletedAt = &now
	if err != nil {
		e.ErrorMessage = err.Error()
	}
	e.StackTrace = stackTrace
}
