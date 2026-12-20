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
	_, writer := databasetest.NewMigratedSQLite(t, context.Background(), 2)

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
	readers, writer := databasetest.NewMigratedSQLite(t, context.Background(), 2)
	repo := NewSQLiteTaskRepository(writer, maxAttempts)

	canceledCtx, cancel := context.WithCancel(t.Context())
	cancel()

	tests := []struct {
		name string
		ctx  context.Context
		task *models.Task
		err  error
	}{
		{
			name: "valid insert",
			ctx:  context.Background(),
			task: &models.Task{
				UUID:      uuid.Must(uuid.NewV7()),
				S3Path:    "some/path",
				Status:    models.TaskCreated,
				VisibleAt: time.Now(),
			},
		},
		{
			name: "canceled context",
			ctx:  canceledCtx,
			task: &models.Task{
				UUID:      uuid.Must(uuid.NewV7()),
				S3Path:    "some/path",
				Status:    models.TaskCreated,
				VisibleAt: time.Now(),
			},
			err: context.Canceled,
		},
		{
			name: "broken constraint: empty s3_path",
			ctx:  context.Background(),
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
			ctx:  context.Background(),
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
			ctx:  context.Background(),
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
			ctx:  context.Background(),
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
			ctx:  context.Background(),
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
			err := repo.Enqueue(tt.ctx, tt.task)
			testutil.AssertError(t, err, tt.err)
			if tt.err != nil {
				return
			}

			var (
				task      models.Task
				visibleAt int64
			)

			if err = readers.QueryRowContext(tt.ctx, "SELECT uuid, s3_path, status, attempts, visible_at FROM tasks WHERE uuid = ?", tt.task.UUID[:]).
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
		task := &models.Task{
			UUID:      uuid.Must(uuid.NewV7()),
			S3Path:    "some/path",
			Status:    models.TaskCreated,
			VisibleAt: time.Now(),
		}
		if err := repo.Enqueue(context.Background(), task); err != nil {
			t.Fatalf("Insert() error = %v", err)
		}

		err := repo.Enqueue(context.Background(), task)
		testutil.AssertError(t, err, models.ErrAlreadyExists)
	})
}

// TestClaimNext tests that up to a limit of tasks are claimed correctly.
func TestClaimNext(t *testing.T) {
	readers, writer := databasetest.NewMigratedSQLite(t, context.Background(), 2)
	repo := NewSQLiteTaskRepository(writer, maxAttempts)

	canceledCtx, cancel := context.WithCancel(t.Context())
	cancel()

	// seeded tasks that can be claimed
	var (
		cat       = uuid.MustParse("0193D8A0000070008000000000000001")
		dog       = uuid.MustParse("0193D8A0000070008000000000000002")
		report    = uuid.MustParse("0193D8A0000070008000000000000003")
		retried   = uuid.MustParse("0193D8A0000070008000000000000004")
		landscape = uuid.MustParse("0193D8A0000070008000000000000011")
		intro     = uuid.MustParse("0193D8A0000070008000000000000012")
	)

	tests := []struct {
		name      string
		ctx       context.Context
		limit     int
		timestamp time.Time
		retry     time.Duration
		want      map[uuid.UUID]uint // attempts after the claim
		err       error
	}{
		{
			name:      "claim all",
			ctx:       context.Background(),
			limit:     20,
			timestamp: time.Now(),
			retry:     30 * time.Second,
			want:      map[uuid.UUID]uint{cat: 1, dog: 1, report: 1, retried: 2},
		},
		{
			name:      "claim 2 oldest",
			ctx:       context.Background(),
			limit:     2,
			timestamp: time.Now(),
			retry:     30 * time.Second,
			want:      map[uuid.UUID]uint{cat: 1, dog: 1},
		},
		{
			name:      "claim 0",
			ctx:       context.Background(),
			limit:     0,
			timestamp: time.Now(),
			retry:     30 * time.Second,
			want:      map[uuid.UUID]uint{},
		},
		{
			name:      "claim expired processing without maxed attempts",
			ctx:       context.Background(),
			limit:     20,
			timestamp: time.Now().Add(2 * time.Hour),
			retry:     30 * time.Second,
			want:      map[uuid.UUID]uint{cat: 1, dog: 1, report: 1, retried: 2, landscape: 2, intro: 3},
		},
		{
			name:      "canceled context",
			ctx:       canceledCtx,
			limit:     4,
			timestamp: time.Now(),
			retry:     30 * time.Second,
			err:       context.Canceled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seedDB(t, writer)

			tasks, err := repo.ClaimNext(tt.ctx, tt.limit, tt.timestamp, tt.retry)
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

				if err := readers.QueryRowContext(tt.ctx, "SELECT s3_path, status, attempts, visible_at FROM tasks WHERE uuid = ?", task.UUID[:]).
					Scan(&stored.S3Path, &stored.Status, &stored.Attempts, &visibleAt); err != nil {
					t.Fatalf("Scan() error = %v", err)
				}

				testutil.AssertEqual(t, task.S3Path, stored.S3Path)
				testutil.AssertEqual(t, stored.Status, models.TaskCreated)
				testutil.AssertEqual(t, stored.Attempts, wantAttempts)
				testutil.AssertEqual(t, visibleAt, tt.timestamp.Add(tt.retry).Unix())
			}
		})
	}
}

// TestMarkDone tests that a created task is marked done.
func TestMarkDone(t *testing.T) {
	readers, writer := databasetest.NewMigratedSQLite(t, context.Background(), 2)
	repo := NewSQLiteTaskRepository(writer, maxAttempts)

	canceledCtx, cancel := context.WithCancel(t.Context())
	cancel()

	tests := []struct {
		name string
		ctx  context.Context
		uuid uuid.UUID
		err  error
	}{
		{
			name: "valid mark done",
			ctx:  context.Background(),
			uuid: uuid.MustParse("0193D8A0000070008000000000000001"),
		},
		{
			name: "missing: uuid does not match",
			ctx:  context.Background(),
			uuid: uuid.MustParse("0193D8A0000070008000000000000052"),
			err:  models.ErrNotFound,
		},
		{
			name: "missing: already marked",
			ctx:  context.Background(),
			uuid: uuid.MustParse("0193D8A0000070008000000000000023"),
			err:  models.ErrNotFound,
		},
		{
			name: "canceled context",
			ctx:  canceledCtx,
			uuid: uuid.Must(uuid.NewV7()),
			err:  context.Canceled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seedDB(t, writer)

			err := repo.MarkDone(tt.ctx, tt.uuid)
			testutil.AssertError(t, err, tt.err)
			if tt.err != nil {
				return
			}

			var task models.Task
			if err := readers.QueryRowContext(tt.ctx, "SELECT uuid, status FROM tasks WHERE uuid = ?", tt.uuid[:]).
				Scan(&task.UUID, &task.Status); err != nil {
				t.Fatalf("Scan() error = %v", err)
			}

			testutil.AssertEqual(t, task.UUID, tt.uuid)
			testutil.AssertEqual(t, task.Status, models.TaskDone)
		})
	}

	t.Run("missing: already done", func(t *testing.T) {
		seedDB(t, writer)

		id := uuid.MustParse("0193D8A0000070008000000000000001")
		if err := repo.MarkDone(context.Background(), id); err != nil {
			t.Fatalf("MarkDone() error = %v", err)
		}

		err := repo.MarkDone(context.Background(), id)
		testutil.AssertError(t, err, models.ErrNotFound)
	})
}

// TestMarkFailed tests that a created task is marked failed.
func TestMarkFailed(t *testing.T) {
	readers, writer := databasetest.NewMigratedSQLite(t, context.Background(), 2)
	repo := NewSQLiteTaskRepository(writer, maxAttempts)

	canceledCtx, cancel := context.WithCancel(t.Context())
	cancel()

	tests := []struct {
		name      string
		ctx       context.Context
		uuid      uuid.UUID
		lastError string
		err       error
	}{
		{
			name:      "valid mark failed",
			ctx:       context.Background(),
			uuid:      uuid.MustParse("0193D8A0000070008000000000000001"),
			lastError: "unprocessable entity",
		},
		{
			name: "missing: uuid does not match",
			ctx:  context.Background(),
			uuid: uuid.MustParse("0193D8A0000070008000000000000052"),
			err:  models.ErrNotFound,
		},
		{
			name: "missing: already marked",
			ctx:  context.Background(),
			uuid: uuid.MustParse("0193D8A0000070008000000000000023"),
			err:  models.ErrNotFound,
		},
		{
			name: "canceled context",
			ctx:  canceledCtx,
			uuid: uuid.Must(uuid.NewV7()),
			err:  context.Canceled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seedDB(t, writer)

			err := repo.MarkFailed(tt.ctx, tt.uuid, tt.lastError)
			testutil.AssertError(t, err, tt.err)
			if tt.err != nil {
				return
			}

			var (
				task     models.Task
				failedAt sql.NullInt64
			)

			if err := readers.QueryRowContext(tt.ctx, "SELECT uuid, status, failed_at, last_error FROM tasks WHERE uuid = ?", tt.uuid[:]).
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
		seedDB(t, writer)

		id := uuid.MustParse("0193D8A0000070008000000000000001")
		if err := repo.MarkDone(context.Background(), id); err != nil {
			t.Fatalf("MarkDone() error = %v", err)
		}

		err := repo.MarkFailed(context.Background(), id, "too late")
		testutil.AssertError(t, err, models.ErrNotFound)
	})
}

// TestSweepExpired tests that eligible tasks are sweeped and marked failed.
func TestSweepExpired(t *testing.T) {
	readers, writer := databasetest.NewMigratedSQLite(t, context.Background(), 2)
	repo := NewSQLiteTaskRepository(writer, 1)

	canceledCtx, cancel := context.WithCancel(t.Context())
	cancel()

	tests := []struct {
		name      string
		ctx       context.Context
		timestamp time.Time
		wantTasks int
		err       error
	}{
		{
			name:      "sweep single expired",
			ctx:       context.Background(),
			timestamp: time.Now(),
			wantTasks: 1,
		},
		{
			name:      "nothing expired",
			ctx:       context.Background(),
			timestamp: time.Now().Add(-time.Hour),
			wantTasks: 0,
		},
		{
			name:      "sweep expired processing",
			ctx:       context.Background(),
			timestamp: time.Now().Add(2 * time.Hour),
			wantTasks: 4,
		},
		{
			name:      "canceled context",
			ctx:       canceledCtx,
			timestamp: time.Now(),
			err:       context.Canceled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seedDB(t, writer)

			tasks, err := repo.SweepExpired(tt.ctx, tt.timestamp)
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
			if err := readers.QueryRowContext(tt.ctx, query, args...).Scan(&count); err != nil {
				t.Fatalf("Scan() error = %v", err)
			}

			testutil.AssertEqual(t, count, tt.wantTasks)
		})
	}
}
