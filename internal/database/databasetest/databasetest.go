package databasetest

import (
	"context"
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"
	"time"

	"github.com/ItakawaM/gophpipe/data/migrations"
	"github.com/ItakawaM/gophpipe/internal/database"
)

// NewSQLiteFile returns a filepath for a temporary SQLite file.
func NewSQLiteFile(t *testing.T) string {
	t.Helper()

	return filepath.Join(t.TempDir(), "test.db")
}

// NewSQLite creates a SQLite DB with a readers pool and a single writer.
//
// It closes all connections in a Cleanup.
func NewSQLite(t *testing.T, ctx context.Context, connections int) (readers, writer *sql.DB) {
	t.Helper()

	f := NewSQLiteFile(t)

	writer, err := database.NewSQLite(ctx, database.SQLiteParams{
		Path:        f,
		BusyTimeout: 3 * time.Second,
		ReadOnly:    false,
		Connections: 1,
	})
	if err != nil {
		t.Fatalf("NewSQLite(writer) = %v", err)
	}
	t.Cleanup(func() {
		_ = writer.Close()
	})

	readers, err = database.NewSQLite(ctx, database.SQLiteParams{
		Path:        f,
		BusyTimeout: 3 * time.Second,
		ReadOnly:    true,
		Connections: connections,
	})
	if err != nil {
		t.Fatalf("NewSQLite(readers) = %v", err)
	}
	t.Cleanup(func() {
		_ = readers.Close()
	})

	return readers, writer
}

// NewMigratedSQLite creates a SQLite DB with a readers pool and a single writer.
// It runs all of the migrations from data/migrations.
//
// It closes all connections in a Cleanup.
func NewMigratedSQLite(t *testing.T, ctx context.Context, connections int) (readers, writer *sql.DB) {
	t.Helper()

	readers, writer = NewSQLite(t, ctx, connections)

	files, err := fs.Glob(migrations.FS, "*.up.sql")
	if err != nil {
		t.Fatalf("fs.Glob(%v) = %v", migrations.FS, err)
	}
	if len(files) == 0 {
		t.Fatal("no up migrations found")
	}

	for _, file := range files {
		query, err := migrations.FS.ReadFile(file)
		if err != nil {
			t.Fatalf("fs.ReadFile(%v) = %v", file, err)
		}

		if _, err := writer.ExecContext(ctx, string(query)); err != nil {
			t.Fatalf("writer.ExecContext(%v) = %v", string(query), err)
		}
	}

	return readers, writer
}
