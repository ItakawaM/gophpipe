package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/ItakawaM/gophpipe/internal/database"
	"github.com/ItakawaM/gophpipe/internal/models"
	"github.com/google/uuid"
	sqlite3 "modernc.org/sqlite/lib"
)

const (
	// retriesExceeded is an error message for sweeped tasks.
	retriesExceeded string = "retries exceeded"
)

var _ models.TaskRepository = (*sqliteTaskRepository)(nil)

// sqliteTaskRepository implements models.TaskRepository for SQLite.
type sqliteTaskRepository struct {
	db          *sql.DB
	maxAttempts int
}

// NewSQLiteTaskRepository initializes models.TaskRepository for SQLite.
//
// It panics when db is nil or maxAttempts is less than 1.
func NewSQLiteTaskRepository(db *sql.DB, maxAttempts int) models.TaskRepository {
	if db == nil {
		panic("newSQLiteTaskRepository: db is nil")
	}

	if maxAttempts < 1 {
		panic("newSQLiteTaskRepository: maxAttempts is less than 1")
	}

	return &sqliteTaskRepository{
		db:          db,
		maxAttempts: maxAttempts,
	}
}

// insertTaskSQL inserts a new task.
const insertTaskSQL = `
	INSERT INTO tasks (uuid, s3_path, status, visible_at)
	VALUES (?, ?, ?, ?);
`

// Enqueue implements models.TaskRepository.
func (s *sqliteTaskRepository) Enqueue(ctx context.Context, task *models.Task) error {
	if task.Status != models.TaskCreated {
		return fmt.Errorf("%w: only created tasks can be enqueued", models.ErrInvalidValue)
	}

	if task.Attempts != 0 || task.FailedAt.Valid || task.LastError.Valid {
		return fmt.Errorf("%w: attempts, failed_at and last_error must be unset on insert", models.ErrInvalidValue)
	}

	args := []any{task.UUID[:], task.S3Path, task.Status, task.VisibleAt.Unix()}

	_, err := s.db.ExecContext(
		ctx,
		insertTaskSQL,
		args...,
	)
	if err != nil {
		switch {
		case database.IsErrCode(err, sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY):
			return fmt.Errorf("%w: %w", models.ErrAlreadyExists, err)

		case database.IsErrCode(err, sqlite3.SQLITE_CONSTRAINT_CHECK):
			return fmt.Errorf("%w: %w", models.ErrInvalidValue, err)

		default:
			return fmt.Errorf("%w: %w", models.ErrInternal, err)
		}
	}

	return nil
}

// claimNextTasksSQL claims up to limit visible tasks.
const claimNextTasksSQL = `
	UPDATE tasks
	SET 
	    attempts = attempts + 1,
		visible_at = ? -- now()
	WHERE uuid IN (
	    SELECT uuid FROM tasks
	    WHERE status = ? AND attempts < ? AND visible_at <= ? -- now()
	    ORDER BY visible_at
	    LIMIT ?
	) 
	RETURNING uuid, s3_path;
`

// ClaimNext implements models.TaskRepository.
func (s *sqliteTaskRepository) ClaimNext(ctx context.Context, limit int, timestamp time.Time, retry time.Duration) ([]models.Task, error) {
	if limit <= 0 {
		return []models.Task{}, nil
	}

	// visible_at is stored in whole seconds: round up to never retry early
	visibleAt := timestamp.Add(retry)
	if visibleAt.Nanosecond() > 0 {
		visibleAt = visibleAt.Truncate(time.Second).Add(time.Second)
	}

	args := []any{visibleAt.Unix(), models.TaskCreated, s.maxAttempts, timestamp.Unix(), limit}

	rows, err := s.db.QueryContext(
		ctx,
		claimNextTasksSQL,
		args...,
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", models.ErrInternal, err)
	}
	defer func(rows *sql.Rows) {
		_ = rows.Close()
	}(rows)

	tasks := make([]models.Task, 0, limit)
	for rows.Next() {
		var task models.Task
		if err := rows.Scan(
			&task.UUID,
			&task.S3Path,
		); err != nil {
			return nil, fmt.Errorf("%w: %w", models.ErrInternal, err)
		}

		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: %w", models.ErrInternal, err)
	}

	return tasks, nil
}

// markTaskDoneSQL marks a created task as done.
const markTaskDoneSQL = `
	UPDATE tasks
	SET status = ?
	WHERE uuid = ? AND status = ?;
`

// MarkDone implements models.TaskRepository.
func (s *sqliteTaskRepository) MarkDone(ctx context.Context, uuid uuid.UUID) error {
	args := []any{models.TaskDone, uuid[:], models.TaskCreated}

	result, err := s.db.ExecContext(
		ctx,
		markTaskDoneSQL,
		args...,
	)
	if err != nil {
		return fmt.Errorf("%w: %w", models.ErrInternal, err)
	}

	// modernc RowsAffected does not error
	n, _ := result.RowsAffected()
	if n == 0 {
		return models.ErrNotFound
	}

	return nil
}

// markTaskFailedSQL marks a created task as failed.
const markTaskFailedSQL = `
	UPDATE tasks
	SET 
	    status = ?,
		failed_at = ?,
		last_error = ?
	WHERE uuid = ? AND status = ?;
`

// MarkFailed implements models.TaskRepository.
func (s *sqliteTaskRepository) MarkFailed(ctx context.Context, uuid uuid.UUID, lastError string) error {
	args := []any{models.TaskFailed, time.Now().Unix(), lastError, uuid[:], models.TaskCreated}

	result, err := s.db.ExecContext(
		ctx,
		markTaskFailedSQL,
		args...,
	)
	if err != nil {
		return fmt.Errorf("%w: %w", models.ErrInternal, err)
	}

	// modernc RowsAffected does not error
	n, _ := result.RowsAffected()
	if n == 0 {
		return models.ErrNotFound
	}

	return nil
}

// sweepExpiredTasksSQL sweeps tasks that failed all of their retries.
const sweepExpiredTasksSQL = `
	UPDATE tasks
	SET 
	    status = ?,
		failed_at = ?,
		last_error = ?
	WHERE status = ? AND attempts >= ? AND visible_at <= ? -- now()
	RETURNING uuid;
`

// SweepExpired implements models.TaskRepository.
func (s *sqliteTaskRepository) SweepExpired(ctx context.Context, timestamp time.Time) ([]models.Task, error) {
	args := []any{models.TaskFailed, timestamp.Unix(), retriesExceeded, models.TaskCreated, s.maxAttempts, timestamp.Unix()}

	rows, err := s.db.QueryContext(
		ctx,
		sweepExpiredTasksSQL,
		args...,
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", models.ErrInternal, err)
	}
	defer func(rows *sql.Rows) {
		_ = rows.Close()
	}(rows)

	tasks := make([]models.Task, 0)
	for rows.Next() {
		var task models.Task
		if err := rows.Scan(&task.UUID); err != nil {
			return nil, fmt.Errorf("%w: %w", models.ErrInternal, err)
		}

		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: %w", models.ErrInternal, err)
	}

	return tasks, nil
}
