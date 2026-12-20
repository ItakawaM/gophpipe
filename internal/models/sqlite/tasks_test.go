package sqlite

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/ItakawaM/gophpipe/internal/database/databasetest"
	"github.com/ItakawaM/gophpipe/internal/models"
	"github.com/ItakawaM/gophpipe/internal/testutil"
	"github.com/google/uuid"
)

// maxAttempts is the default max retry attempts for a task.
const maxAttempts = 3

// TestNewSQLiteTaskRepository tests repository creation and params validation.
func TestNewSQLiteTaskRepository(t *testing.T) {
	_, writer := databasetest.NewMigratedSQLite(t, 2)

	tests := []struct {
		name        string
		db          *sql.DB
		maxAttempts int
		wantPanic   bool
	}{
		{
			name:        "valid params",
			db:          writer,
			maxAttempts: maxAttempts,
		},
		{
			name:        "nil db",
			db:          nil,
			maxAttempts: maxAttempts,
			wantPanic:   true,
		},
		{
			name:        "zero max attempts",
			db:          writer,
			maxAttempts: 0,
			wantPanic:   true,
		},
		{
			name:        "negative max attempts",
			db:          writer,
			maxAttempts: -1,
			wantPanic:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				testutil.AssertPanic(t, recover(), tt.wantPanic)
			}()

			_ = NewSQLiteTaskRepository(tt.db, tt.maxAttempts)
		})
	}
}

// TestEnqueue tests that a task is inserted correctly.
func TestEnqueue(t *testing.T) {
	readers, writer := databasetest.NewMigratedSQLite(t, 2)
	repo := NewSQLiteTaskRepository(writer, maxAttempts)

	tests := []struct {
		name string
		task *models.Task
		err  error
	}{
		{
			name: "valid insert",
			task: &models.Task{
				UUID:      uuid.Must(uuid.NewV7()),
				S3Path:    "some/path",
				Status:    models.TaskCreated,
				VisibleAt: time.Now(),
			},
		},
		{
			name: "broken constraint: empty s3_path",
			task: &models.Task{
				UUID:      uuid.Must(uuid.NewV7()),
				S3Path:    "",
				Status:    models.TaskCreated,
				VisibleAt: time.Now(),
			},
			err: models.ErrInvalidValue,
		},
		{
			name: "broken constraint: invalid status",
			task: &models.Task{
				UUID:      uuid.Must(uuid.NewV7()),
				S3Path:    "some/path",
				Status:    models.TaskStatus(255),
				VisibleAt: time.Now(),
			},
			err: models.ErrInvalidValue,
		},
		{
			name: "broken constraint: valid status that is not created",
			task: &models.Task{
				UUID:      uuid.Must(uuid.NewV7()),
				S3Path:    "some/path",
				Status:    models.TaskFailed,
				VisibleAt: time.Now(),
			},
			err: models.ErrInvalidValue,
		},
		{
			name: "broken constraint: non-positive visible_at",
			task: &models.Task{
				UUID:      uuid.Must(uuid.NewV7()),
				S3Path:    "some/path",
				Status:    models.TaskCreated,
				VisibleAt: time.Time{},
			},
			err: models.ErrInvalidValue,
		},
		{
			name: "broken constraint: attempts present",
			task: &models.Task{
				UUID:      uuid.Must(uuid.NewV7()),
				S3Path:    "some/path",
				Status:    models.TaskCreated,
				VisibleAt: time.Now(),
				Attempts:  1,
			},
			err: models.ErrInvalidValue,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()

			err := repo.Enqueue(ctx, tt.task)
			testutil.AssertError(t, err, tt.err)
			if tt.err != nil {
				return
			}

			var (
				task      models.Task
				visibleAt int64
			)

			if err = readers.QueryRowContext(ctx, "SELECT uuid, s3_path, status, attempts, visible_at FROM tasks WHERE uuid = ?", tt.task.UUID[:]).
				Scan(&task.UUID, &task.S3Path, &task.Status, &task.Attempts, &visibleAt); err != nil {
				t.Fatalf("Scan() error = %v", err)
			}

			testutil.AssertEqual(t, task.UUID, tt.task.UUID)
			testutil.AssertEqual(t, task.S3Path, tt.task.S3Path)
			testutil.AssertEqual(t, task.Status, tt.task.Status)
			testutil.AssertEqual(t, task.Attempts, 0)
			testutil.AssertEqual(t, visibleAt, tt.task.VisibleAt.Unix())
		})
	}

	t.Run("duplicate uuid", func(t *testing.T) {
		ctx := t.Context()

		task := &models.Task{
			UUID:      uuid.Must(uuid.NewV7()),
			S3Path:    "some/path",
			Status:    models.TaskCreated,
			VisibleAt: time.Now(),
		}
		if err := repo.Enqueue(ctx, task); err != nil {
			t.Fatalf("Insert() error = %v", err)
		}

		err := repo.Enqueue(ctx, task)
		testutil.AssertError(t, err, models.ErrAlreadyExists)
	})

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		task := &models.Task{
			UUID:      uuid.Must(uuid.NewV7()),
			S3Path:    "some/path",
			Status:    models.TaskCreated,
			VisibleAt: time.Now(),
		}
		err := repo.Enqueue(ctx, task)
		testutil.AssertError(t, err, context.Canceled)
	})
}

// TestClaimNext tests that up to a limit of tasks are claimed correctly.
func TestClaimNext(t *testing.T) {
	readers, writer := databasetest.NewMigratedSQLite(t, 2)
	repo := NewSQLiteTaskRepository(writer, maxAttempts)

	// seeded tasks that can be claimed
	var (
		cat       = uuid.MustParse("0193D8A0000070008000000000000001")
		dog       = uuid.MustParse("0193D8A0000070008000000000000002")
		report    = uuid.MustParse("0193D8A0000070008000000000000003")
		retried   = uuid.MustParse("0193D8A0000070008000000000000004")
		landscape = uuid.MustParse("0193D8A0000070008000000000000011")
		intro     = uuid.MustParse("0193D8A0000070008000000000000012")
	)

	// seeds are relative to now: use a whole second so that fractions are explicit
	now := time.Now().Truncate(time.Second)

	tests := []struct {
		name          string
		limit         int
		timestamp     time.Time
		retry         time.Duration
		want          map[uuid.UUID]uint // attempts after the claim
		wantVisibleAt time.Time
		err           error
	}{
		{
			name:          "claim all",
			limit:         20,
			timestamp:     now,
			retry:         30 * time.Second,
			want:          map[uuid.UUID]uint{cat: 1, dog: 1, report: 1, retried: 2},
			wantVisibleAt: now.Add(30 * time.Second),
		},
		{
			name:          "sub-second retry within the same second",
			limit:         20,
			timestamp:     now.Add(100 * time.Millisecond),
			retry:         200 * time.Millisecond,
			want:          map[uuid.UUID]uint{cat: 1, dog: 1, report: 1, retried: 2},
			wantVisibleAt: now.Add(time.Second),
		},
		{
			name:          "sub-second retry crossing a second",
			limit:         20,
			timestamp:     now.Add(900 * time.Millisecond),
			retry:         200 * time.Millisecond,
			want:          map[uuid.UUID]uint{cat: 1, dog: 1, report: 1, retried: 2},
			wantVisibleAt: now.Add(2 * time.Second),
		},
		{
			name:          "whole second retry with fractional timestamp",
			limit:         20,
			timestamp:     now.Add(900 * time.Millisecond),
			retry:         time.Second,
			want:          map[uuid.UUID]uint{cat: 1, dog: 1, report: 1, retried: 2},
			wantVisibleAt: now.Add(2 * time.Second),
		},
		{
			name:          "claim 2 oldest",
			limit:         2,
			timestamp:     now,
			retry:         30 * time.Second,
			want:          map[uuid.UUID]uint{cat: 1, dog: 1},
			wantVisibleAt: now.Add(30 * time.Second),
		},
		{
			name:      "claim 0",
			limit:     0,
			timestamp: now,
			retry:     30 * time.Second,
			want:      map[uuid.UUID]uint{},
		},
		{
			name:          "claim expired processing without maxed attempts",
			limit:         20,
			timestamp:     now.Add(2 * time.Hour),
			retry:         30 * time.Second,
			want:          map[uuid.UUID]uint{cat: 1, dog: 1, report: 1, retried: 2, landscape: 2, intro: 3},
			wantVisibleAt: now.Add(2*time.Hour + 30*time.Second),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()

			seedDB(t, writer)

			tasks, err := repo.ClaimNext(ctx, tt.limit, tt.timestamp, tt.retry)
			testutil.AssertError(t, err, tt.err)
			if tt.err != nil {
				return
			}

			testutil.AssertEqual(t, len(tasks), len(tt.want))

			for _, task := range tasks {
				wantAttempts, ok := tt.want[task.UUID]
				if !ok {
					t.Errorf("unexpected claimed task: %v", task.UUID)
					continue
				}

				var (
					stored    models.Task
					visibleAt int64
				)

				if err := readers.QueryRowContext(ctx, "SELECT s3_path, status, attempts, visible_at FROM tasks WHERE uuid = ?", task.UUID[:]).
					Scan(&stored.S3Path, &stored.Status, &stored.Attempts, &visibleAt); err != nil {
					t.Fatalf("Scan() error = %v", err)
				}

				testutil.AssertEqual(t, task.S3Path, stored.S3Path)
				testutil.AssertEqual(t, stored.Status, models.TaskCreated)
				testutil.AssertEqual(t, stored.Attempts, wantAttempts)
				testutil.AssertEqual(t, visibleAt, tt.wantVisibleAt.Unix())
			}
		})
	}

	t.Run("repeated claim at the same timestamp", func(t *testing.T) {
		ctx := t.Context()

		seedDB(t, writer)

		timestamp := now.Add(100 * time.Millisecond)
		retry := 200 * time.Millisecond

		tasks, err := repo.ClaimNext(ctx, 20, timestamp, retry)
		if err != nil {
			t.Fatalf("ClaimNext() error = %v", err)
		}

		testutil.AssertEqual(t, len(tasks), 4)

		tasks, err = repo.ClaimNext(ctx, 20, timestamp, retry)
		if err != nil {
			t.Fatalf("ClaimNext() error = %v", err)
		}

		testutil.AssertEqual(t, len(tasks), 0)
	})

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		seedDB(t, writer)

		_, err := repo.ClaimNext(ctx, 2, time.Now(), 2*time.Second)
		testutil.AssertError(t, err, context.Canceled)
	})
}

// TestMarkDone tests that a created task is marked done.
func TestMarkDone(t *testing.T) {
	readers, writer := databasetest.NewMigratedSQLite(t, 2)
	repo := NewSQLiteTaskRepository(writer, maxAttempts)

	tests := []struct {
		name string
		uuid uuid.UUID
		err  error
	}{
		{
			name: "valid mark done",
			uuid: uuid.MustParse("0193D8A0000070008000000000000001"),
		},
		{
			name: "missing: uuid does not match",
			uuid: uuid.MustParse("0193D8A0000070008000000000000052"),
			err:  models.ErrNotFound,
		},
		{
			name: "missing: already marked",
			uuid: uuid.MustParse("0193D8A0000070008000000000000023"),
			err:  models.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()

			seedDB(t, writer)

			err := repo.MarkDone(ctx, tt.uuid)
			testutil.AssertError(t, err, tt.err)
			if tt.err != nil {
				return
			}

			var task models.Task
			if err := readers.QueryRowContext(ctx, "SELECT uuid, status FROM tasks WHERE uuid = ?", tt.uuid[:]).
				Scan(&task.UUID, &task.Status); err != nil {
				t.Fatalf("Scan() error = %v", err)
			}

			testutil.AssertEqual(t, task.UUID, tt.uuid)
			testutil.AssertEqual(t, task.Status, models.TaskDone)
		})
	}

	t.Run("missing: already done", func(t *testing.T) {
		ctx := t.Context()

		seedDB(t, writer)

		id := uuid.MustParse("0193D8A0000070008000000000000001")
		if err := repo.MarkDone(ctx, id); err != nil {
			t.Fatalf("MarkDone() error = %v", err)
		}

		err := repo.MarkDone(ctx, id)
		testutil.AssertError(t, err, models.ErrNotFound)
	})

	t.Run("canceled context", func(t *testing.T) {
		seedDB(t, writer)

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		err := repo.MarkDone(ctx, uuid.Must(uuid.NewV7()))
		testutil.AssertError(t, err, context.Canceled)
	})
}

// TestMarkFailed tests that a created task is marked failed.
func TestMarkFailed(t *testing.T) {
	readers, writer := databasetest.NewMigratedSQLite(t, 2)
	repo := NewSQLiteTaskRepository(writer, maxAttempts)

	tests := []struct {
		name      string
		uuid      uuid.UUID
		lastError string
		err       error
	}{
		{
			name:      "valid mark failed",
			uuid:      uuid.MustParse("0193D8A0000070008000000000000001"),
			lastError: "unprocessable entity",
		},
		{
			name: "missing: uuid does not match",
			uuid: uuid.MustParse("0193D8A0000070008000000000000052"),
			err:  models.ErrNotFound,
		},
		{
			name: "missing: already marked",
			uuid: uuid.MustParse("0193D8A0000070008000000000000023"),
			err:  models.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()

			seedDB(t, writer)

			err := repo.MarkFailed(ctx, tt.uuid, tt.lastError)
			testutil.AssertError(t, err, tt.err)
			if tt.err != nil {
				return
			}

			var (
				task     models.Task
				failedAt sql.NullInt64
			)

			if err := readers.QueryRowContext(ctx, "SELECT uuid, status, failed_at, last_error FROM tasks WHERE uuid = ?", tt.uuid[:]).
				Scan(&task.UUID, &task.Status, &failedAt, &task.LastError); err != nil {
				t.Fatalf("Scan() error = %v", err)
			}

			testutil.AssertEqual(t, task.UUID, tt.uuid)
			testutil.AssertEqual(t, task.Status, models.TaskFailed)
			testutil.AssertEqual(t, failedAt.Valid, true)
			testutil.AssertEqual(t, task.LastError.String, tt.lastError)
		})
	}

	t.Run("missing: already done", func(t *testing.T) {
		ctx := t.Context()

		seedDB(t, writer)

		id := uuid.MustParse("0193D8A0000070008000000000000001")
		if err := repo.MarkDone(ctx, id); err != nil {
			t.Fatalf("MarkDone() error = %v", err)
		}

		err := repo.MarkFailed(ctx, id, "too late")
		testutil.AssertError(t, err, models.ErrNotFound)
	})

	t.Run("canceled context", func(t *testing.T) {
		seedDB(t, writer)

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		err := repo.MarkFailed(ctx, uuid.Must(uuid.NewV7()), "too late")
		testutil.AssertError(t, err, context.Canceled)
	})
}

// TestSweepExpired tests that eligible tasks are sweeped and marked failed.
func TestSweepExpired(t *testing.T) {
	readers, writer := databasetest.NewMigratedSQLite(t, 2)
	repo := NewSQLiteTaskRepository(writer, 1)

	tests := []struct {
		name      string
		timestamp time.Time
		wantTasks int
		err       error
	}{
		{
			name:      "sweep single expired",
			timestamp: time.Now(),
			wantTasks: 1,
		},
		{
			name:      "nothing expired",
			timestamp: time.Now().Add(-time.Hour),
			wantTasks: 0,
		},
		{
			name:      "sweep expired processing",
			timestamp: time.Now().Add(2 * time.Hour),
			wantTasks: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()

			seedDB(t, writer)

			tasks, err := repo.SweepExpired(ctx, tt.timestamp)
			testutil.AssertError(t, err, tt.err)
			if tt.err != nil {
				return
			}

			testutil.AssertEqual(t, len(tasks), tt.wantTasks)
			if len(tasks) == 0 {
				return
			}

			args := []any{models.TaskFailed, tt.timestamp.Unix(), retriesExceeded}
			for _, task := range tasks {
				args = append(args, task.UUID[:])
			}

			placeholders := strings.TrimSuffix(strings.Repeat("?, ", len(tasks)), ", ")
			query := `
				SELECT COUNT(*) FROM tasks
				WHERE status = ? AND failed_at = ? AND last_error = ?
				AND uuid IN (` + placeholders + `)
			`

			var count int
			if err := readers.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
				t.Fatalf("Scan() error = %v", err)
			}

			testutil.AssertEqual(t, count, tt.wantTasks)
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		seedDB(t, writer)

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		_, err := repo.SweepExpired(ctx, time.Now())
		testutil.AssertError(t, err, context.Canceled)
	})
}
