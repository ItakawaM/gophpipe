package database

import (
	"context"
	"database/sql"
	"testing"
)

// TODO: MOVE THOSE OUT TO database/databasetest WHEN NEEDED

// newSQLiteFile returns a filepath for a temporary SQLite file.
func newSQLiteFile(t *testing.T) string {
	t.Helper()

	return t.TempDir() + "test.db"
}

// newSQLite creates a SQLite DB with a readers pool and a single writer.
//
// It closes all connections in a Cleanup.
func newSQLite(t *testing.T, ctx context.Context, connections int) (readers, writer *sql.DB) {
	t.Helper()

	f := newSQLiteFile(t)

	writer, err := NewSQLite(ctx, SQLiteParams{
		Path:        f,
		BusyTimeout: 3000,
		ReadOnly:    false,
		Connections: 1,
	})
	if err != nil {
		t.Fatalf("NewSQLite(writer) = %v", err)
	}
	t.Cleanup(func() {
		_ = writer.Close()
	})

	readers, err = NewSQLite(ctx, SQLiteParams{
		Path:        f,
		BusyTimeout: 3000,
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
