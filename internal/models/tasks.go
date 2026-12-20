package models

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

// TaskStatus is the current status of a Task.
//
// TaskDone and TaskFailed are final statuses.
type TaskStatus uint8

const (
	// TaskCreated is a status for newly created tasks that will be claimed.
	//
	// It's the default status.
	TaskCreated TaskStatus = iota

	// TaskDone is a status for successfully processed tasks.
	//
	// It's a final status.
	TaskDone

	// TaskFailed is a status for tasks that failed.
	// A task fails if all of its attempts fail.
	//
	// It's a final status.
	TaskFailed
)

// Task represents a single tracked task in the pipeline.
//
// It is claimable/visible if its Status is not final, VisibleAt <= now()
// and Attempts are not maxed.
// When a Task is claimed, its Attempts are incremented and it temporarily
// becomes invisible.
//
// It is sweepable if its Status is not final, VisibleAt <= now()
// and Attempts are maxed.
// When a Task is sweeped, its Status is set to TaskFailed, FailedAt to now()
// and LastError to "retries exceeded".
type Task struct {
	UUID      uuid.UUID
	S3Path    string
	Status    TaskStatus
	Attempts  uint
	VisibleAt time.Time
	FailedAt  sql.NullTime
	LastError sql.NullString
}

// TaskRepository defines the storage operations available for tasks.
//
// All of the methods return ErrInternal on SQLite failures.
type TaskRepository interface {
	// Enqueue adds a new created task (TaskCreated) record to the database.
	//
	// It returns ErrInvalidValue when status is not created,
	// attempts are not 0, failed at or last error are present.
	Enqueue(ctx context.Context, task *Task) error

	// ClaimNext claims up to limit visible tasks to be processed and returns them.
	// It increments their attempts and updates visibility based on retry.
	// The visibility deadline (timestamp + retry) is rounded up to the next whole second.
	ClaimNext(ctx context.Context, limit int, timestamp time.Time, retry time.Duration) ([]Task, error)

	// MarkDone marks a task as done (TaskDone).
	// Only created (TaskCreated) tasks can be marked as done.
	//
	// It returns ErrNotFound if a task with such uuid and created status
	// does not exist.
	MarkDone(ctx context.Context, uuid uuid.UUID) error

	// MarkFailed marks a task as failed (TaskFailed) and sets its
	// failed time and error message.
	// Only created (TaskCreated) tasks can be marked as failed.
	//
	// It returns ErrNotFound if a task with such uuid and created status
	// does not exist.
	MarkFailed(ctx context.Context, uuid uuid.UUID, lastError string) error

	// SweepExpired marks all tasks with maxed failed retries
	// as failed (TaskFailed) and sets their error message to"retries exceeded".
	// It returns an array of UUIDs.
	SweepExpired(ctx context.Context, timestamp time.Time) ([]Task, error)
}
