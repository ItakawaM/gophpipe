// Package testutil provides testing utilities.
package testutil

import (
	"testing"
)

// AssertEqual checks got against want for equality.
func AssertEqual[T comparable](t *testing.T, got T, want T) {
	t.Helper()

	if got != want {
		t.Errorf("got: %v, want: %v", got, want)
	}
}

// AssertSliceEqual checks got against want for equality.
//
// Slices got and want are equal if they have the same length
// and the same elements in order.
func AssertSliceEqual[T comparable](t *testing.T, got []T, want []T) {
	t.Helper()

	if len(got) != len(want) {
		t.Errorf("got: %v, want: %v", got, want)
		return
	}

	for i := range got {
		if got[i] != want[i] {
			t.Errorf("got: %v, want: %v", got, want)
		}
	}
}
