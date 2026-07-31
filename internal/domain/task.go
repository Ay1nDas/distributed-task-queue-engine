package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Domain Errors
var (
	ErrEmptyTaskType     = errors.New("task type cannot be empty")
	ErrInvalidPriority   = errors.New("invalid task priority level")
	ErrMaxRetriesReached = errors.New("maximum retry attempts reached")
)

// Represents the lifecycle of Task Status
type TaskStatus string

const (
	StatusPending    TaskStatus = "PENDING"
	StatusProcessing TaskStatus = "PROCESSING"
	StatusCompleted  TaskStatus = "COMPLETED"
	StatusFailed     TaskStatus = "FAILED"
	StatusRetrying   TaskStatus = "RETRYING"
	StatusCancelled  TaskStatus = "CANCELLED"
)

// Represents the priority & execution order of Task
type TaskPriority int

const (
	PriorityLow      TaskPriority = 1
	PriorityNormal   TaskPriority = 2
	PriorityHigh     TaskPriority = 3
	PriorityCritical TaskPriority = 4
)

type Task struct {
	ID            string          `json:"id" db:"id"`
	Queue         string          `json:"queue_name" db:"queue_name"`
	Type          string          `json:"task_type" db:"task_type"`
	Payload       json.RawMessage `json:"payload" db:"payload"`
	Priority      TaskPriority    `json:"priority" db:"priority"`
	MaxRetries    int             `json:"max_retries" db:"max_retries"`
	RetriesFailed int             `json:"retries_failed" db:"retries_failed"`
	Status        TaskStatus      `json:"status" db:"status"`
	ScheduledAt   time.Time       `json:"scheduled_at" db:"scheduled_at"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at" db:"updated_at"`
}

func NewTask(queue string, taskType string, payload any, priority TaskPriority, maxRetries int) (*Task, error) {
	if taskType == "" {
		return nil, ErrEmptyTaskType
	}
	if queue == "" {
		queue = "DEFAULT_QUEUE"
	}

	payloadBytes, err := json.Marshal(payload)

	if err != nil {
		return nil, fmt.Errorf("failed to serialize task payload: %w", err)
	}

	now := time.Now().UTC()
	return &Task{
		ID:            uuid.New().String(),
		Queue:         queue,
		Type:          taskType,
		Payload:       payloadBytes,
		Priority:      priority,
		MaxRetries:    maxRetries,
		RetriesFailed: 0,
		Status:        StatusPending,
		ScheduledAt:   now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

func (t *Task) IsTerminal() bool {
	return t.Status == StatusCompleted || t.Status == StatusFailed || t.Status == StatusCancelled
}

func (t *Task) canRetry() bool {
	return t.RetriesFailed < t.MaxRetries
}

// Sets a specific execution timestamp in the future.
func (t *Task) ScheduleAt(at time.Time) *Task {
	t.ScheduledAt = at.UTC()
	return t
}

// Schedules the task to run after a specified duration from now.
func (t *Task) Delay(d time.Duration) *Task {
	t.ScheduledAt = time.Now().UTC().Add(d)
	return t
}
