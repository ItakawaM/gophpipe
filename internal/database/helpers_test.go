package database

import "testing"

// newSQLiteFile returns a filepath for a temporary SQLite file.
func newSQLiteFile(t *testing.T) string {
	t.Helper()

	return t.TempDir() + "test.db"
}
