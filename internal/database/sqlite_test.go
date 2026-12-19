package database_test

import (
	"context"
	"errors"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"github.com/ItakawaM/gophpipe/internal/database"
	"github.com/ItakawaM/gophpipe/internal/database/databasetest"
	"github.com/ItakawaM/gophpipe/internal/testutil"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// TestSQLiteParamsString tests SQLite DSN construction and parsing.
func TestSQLiteParamsString(t *testing.T) {
	tests := []struct {
		name string
		p    database.SQLiteParams
		want []string
	}{
		{
			name: "reader pool 3 second busy timeout",
			p: database.SQLiteParams{
				Path:        "data/app.db",
				BusyTimeout: 3 * time.Second,
				ReadOnly:    true,
				Connections: 8,
			},
			want: []string{"busy_timeout(3000)", "journal_mode(WAL)", "synchronous(NORMAL)", "query_only(true)"},
		},
		{
			name: "writer 1 second busy timeout",
			p: database.SQLiteParams{
				Path:        "data/foo/app.db",
				BusyTimeout: 1 * time.Second,
				ReadOnly:    false,
				Connections: 1,
			},
			want: []string{"busy_timeout(1000)", "journal_mode(WAL)", "synchronous(NORMAL)"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dsn := tt.p.String()
			parsed, err := url.Parse(dsn)
			if err != nil {
				t.Fatalf("url.Parse() = %v", err)
			}

			testutil.AssertEqual(t, parsed.Scheme, "file")
			testutil.AssertEqual(t, parsed.Opaque, tt.p.Path)
			testutil.AssertSliceEqual(t, parsed.Query()["_pragma"], tt.want)

			if !tt.p.ReadOnly {
				testutil.AssertSliceEqual(t, parsed.Query()["_txlock"], []string{"immediate"})
			} else {
				testutil.AssertSliceEqual(t, parsed.Query()["_txlock"], []string{})
			}
		})
	}
}

// selectPragmasQuery queries SQLite pragma values.
const selectPragmasQuery string = `
	SELECT
	  (SELECT timeout FROM pragma_busy_timeout) AS busy_timeout,
	  (SELECT journal_mode FROM pragma_journal_mode) AS journal_mode,
	  (SELECT synchronous FROM pragma_synchronous) AS synchronous,
	  (SELECT query_only FROM pragma_query_only) AS query_only;
`

// TestNewSQLite tests SQLite pool creation and that pragmas were applied successfully.
func TestNewSQLite(t *testing.T) {
	tests := []struct {
		name            string
		p               database.SQLiteParams
		timeout         time.Duration
		wantConnections int
	}{
		{
			name: "reader pool 3 second busy timeout",
			p: database.SQLiteParams{
				Path:        databasetest.NewSQLiteFile(t),
				BusyTimeout: 3 * time.Second,
				ReadOnly:    true,
				Connections: 8,
			},
			wantConnections: 8,
		},
		{
			name: "writer 1 second busy timeout",
			p: database.SQLiteParams{
				Path:        databasetest.NewSQLiteFile(t),
				BusyTimeout: 1 * time.Second,
				ReadOnly:    false,
				Connections: 1,
			},
			wantConnections: 1,
		},
		{
			name: "writer 2 second busy timeout with many connections",
			p: database.SQLiteParams{
				Path:        databasetest.NewSQLiteFile(t),
				BusyTimeout: 2 * time.Second,
				ReadOnly:    false,
				Connections: 10, // connections are forced to 1
			},
			wantConnections: 1,
		},
	}

	type pragmas struct {
		timeout     int64
		journalMode string
		synchronous int
		queryOnly   int
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			db, err := database.NewSQLite(ctx, tt.p)
			if err != nil {
				t.Fatalf("NewSQLite() = %v", err)
			}
			t.Cleanup(func() {
				_ = db.Close()
			})

			stats := db.Stats()
			testutil.AssertEqual(t, stats.MaxOpenConnections, tt.wantConnections)

			// check if pragmas were applied correctly
			var prag pragmas

			row := db.QueryRowContext(ctx, selectPragmasQuery)
			if err := row.Scan(
				&prag.timeout,
				&prag.journalMode,
				&prag.synchronous,
				&prag.queryOnly,
			); err != nil {
				t.Fatalf("db.QueryRowContext() = %v", err)
			}

			testutil.AssertEqual(t, prag.timeout, tt.p.BusyTimeout.Milliseconds())
			testutil.AssertEqual(t, prag.journalMode, "wal")
			testutil.AssertEqual(t, prag.synchronous, 1)

			if tt.p.ReadOnly {
				testutil.AssertEqual(t, prag.queryOnly, 1)
			} else {
				testutil.AssertEqual(t, prag.queryOnly, 0)
			}
		})
	}

	t.Run("non-existed parent in db path", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		db, err := database.NewSQLite(ctx, database.SQLiteParams{
			Path:        filepath.Join(t.TempDir(), "something", "app.db"),
			BusyTimeout: 3 * time.Second,
			ReadOnly:    false,
			Connections: 10,
		})
		if err == nil {
			_ = db.Close()
			t.Fatalf("NewSQLite should have returned an error")
		}

		testutil.AssertSQLiteErrorCode(t, err, sqlite3.SQLITE_CANTOPEN)
	})

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		cancel() // force timeout

		db, err := database.NewSQLite(ctx, database.SQLiteParams{
			Path:        databasetest.NewSQLiteFile(t),
			BusyTimeout: 3 * time.Second,
			ReadOnly:    false,
			Connections: 0,
		})
		if err == nil {
			_ = db.Close()
			t.Fatalf("NewSQLite should have returned an error")
		}

		testutil.AssertError(t, err, context.Canceled)
	})
}

// TestIsErrCode tests correct SQLite code matching.
func TestIsErrCode(t *testing.T) {
	tests := []struct {
		name string
		err  error
		code int
		want bool
	}{
		{
			name: "no error",
			err:  nil,
			code: 0,
			want: false,
		},
		{
			name: "no SQLite error",
			err:  errors.New("some error"),
			code: 0,
			want: false,
		},
		{
			name: "generic SQLite error",
			err:  &sqlite.Error{},
			code: 0,
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutil.AssertEqual(t, database.IsErrCode(tt.err, tt.code), tt.want)
		})
	}

	t.Run("can't open error", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		db, err := database.NewSQLite(ctx, database.SQLiteParams{
			Path:        filepath.Join(t.TempDir(), "something", "app.db"),
			BusyTimeout: 3 * time.Second,
			ReadOnly:    false,
			Connections: 0,
		})
		if err == nil {
			_ = db.Close()
			t.Fatalf("NewSQLite should have returned an error")
		}

		testutil.AssertEqual(t, database.IsErrCode(err, sqlite3.SQLITE_CANTOPEN), true)
	})
}

// createTableQuery creates a test table.
const createTableQuery string = `
	CREATE TABLE test (
    	id INTEGER PRIMARY KEY,
    	label TEXT NOT NULL
    );
`

// insertRowQuery inserts a row into the test table.
const insertRowQuery string = `
	INSERT INTO test (id, label)
	VALUES (?, ?);
`

// selectRowQuery selects a single row from the test table.
const selectRowQuery string = `
	SELECT id, label FROM test LIMIT 1;
`

// TestSQLite tests SQLite reads and writes.
func TestSQLite(t *testing.T) {
	type result struct {
		id    int
		label string
	}

	t.Run("write then read", func(t *testing.T) {
		want := result{
			id:    1,
			label: "write then read",
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		readers, writer := databasetest.NewSQLite(t, ctx, 2)

		if _, err := writer.ExecContext(ctx, createTableQuery); err != nil {
			t.Fatalf("ExecContext(createTableQuery) = %v", err)
		}

		if _, err := writer.ExecContext(ctx, insertRowQuery, want.id, want.label); err != nil {
			t.Fatalf("ExecContext(insertTestQuery) = %v", err)
		}

		var got result
		row := readers.QueryRowContext(ctx, selectRowQuery)
		if err := row.Scan(&got.id, &got.label); err != nil {
			t.Fatalf("Scan() = %v", err)
		}

		testutil.AssertEqual(t, want, got)
	})

	t.Run("reader write fails", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		readers, _ := databasetest.NewSQLite(t, ctx, 2)

		_, err := readers.ExecContext(ctx, createTableQuery)
		testutil.AssertSQLiteErrorCode(t, err, sqlite3.SQLITE_READONLY)
	})
}
