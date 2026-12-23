package config

import (
	"testing"

	"github.com/ItakawaM/gophpipe/internal/testutil"
)

func TestErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "parsing: empty",
			err:  &EnvParsingError{},
			want: "error parsing : ",
		},
		{
			name: "parsing: some variable",
			err: &EnvParsingError{
				key:    "VAR",
				reason: "bad input",
			},
			want: "error parsing VAR: bad input",
		},
		{
			name: "validation: empty",
			err:  &EnvValidationError{},
			want: "invalid : ",
		},
		{
			name: "invalid: some variable",
			err: &EnvValidationError{
				key:    "VAR",
				reason: "bad value",
			},
			want: "invalid VAR: bad value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutil.AssertEqual(t, tt.err.Error(), tt.want)
		})
	}
}
