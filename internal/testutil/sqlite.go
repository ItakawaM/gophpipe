package testutil

import (
	"errors"
	"testing"

	"modernc.org/sqlite"
)

// AssertSQLiteErrorCode checks the SQLite error code against want.
func AssertSQLiteErrorCode(t *testing.T, got error, want int) {
	t.Helper()

	if got == nil {
		t.Errorf("expected error, got none")
		return
	}

	if err, ok := errors.AsType[*sqlite.Error](got); ok {
		if code := err.Code(); code != want {
			t.Errorf("expected error code %d, got %d", want, code)
		}
	} else {
		t.Errorf("expected SQLite error, got: %v", got)
	}
}
