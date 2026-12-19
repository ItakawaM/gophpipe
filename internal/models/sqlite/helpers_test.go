package sqlite

import (
	"context"
	"database/sql"
	_ "embed"
	"testing"
)

//go:embed testdata/seed.sql
var seed string

// seedDB inserts a fresh copy of seed data into a test database.
func seedDB(t *testing.T, writer *sql.DB) {
	t.Helper()

	if len(seed) == 0 {
		t.Fatal("seedDB: no seed")
	}

	if _, err := writer.ExecContext(context.Background(), seed); err != nil {
		t.Fatalf("writer.ExecContext(%v) = %v", seed, err)
	}
}
