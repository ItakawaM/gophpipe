package config

import (
	"testing"
	"time"

	"github.com/ItakawaM/gophpipe/internal/testutil"
)

// TestEnvString tests string parsing.
func TestEnvString(t *testing.T) {
	tests := []struct {
		name       string
		key        string
		isRequired bool
		want       string
		wantErr    bool
	}{
		{
			name:       "not empty required",
			key:        "user",
			isRequired: true,
			want:       "anton",
		},
		{
			name:       "not empty not required",
			key:        "user",
			isRequired: false,
			want:       "anton",
		},
		{
			name:       "empty not required",
			key:        "user",
			isRequired: false,
			want:       "",
		},
		{
			name:       "empty required 1",
			key:        "user",
			isRequired: true,
			wantErr:    true,
		},
		{
			name:       "empty required 2",
			key:        "user",
			isRequired: true,
			want:       " ",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(tt.key, tt.want)

			value, err := envString(tt.key, tt.isRequired)
			testutil.AssertNilError(t, err, tt.wantErr)
			if tt.wantErr {
				return
			}

			testutil.AssertEqual(t, value, tt.want)
		})
	}
}

// TestEnvInt tests integer parsing.
func TestEnvInt(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		value   string
		want    int
		wantErr bool
	}{
		{
			name:  "not empty integer",
			key:   "age",
			value: "17",
			want:  17,
		},
		{
			name:  "not empty positive integer",
			key:   "age",
			value: "+17",
			want:  17,
		},
		{
			name:  "not empty negative integer",
			key:   "age",
			value: "-17",
			want:  -17,
		},
		{
			name:    "not empty float",
			key:     "age",
			value:   "17.1",
			wantErr: true,
		},
		{
			name:    "not empty not integer",
			key:     "age",
			value:   "anton",
			wantErr: true,
		},
		{
			name:    "empty 1",
			key:     "age",
			value:   "",
			wantErr: true,
		},
		{
			name:    "empty 2",
			key:     "age",
			value:   " ",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(tt.key, tt.value)

			value, err := envInt(tt.key)
			testutil.AssertNilError(t, err, tt.wantErr)
			if tt.wantErr {
				return
			}

			testutil.AssertEqual(t, value, tt.want)
		})
	}
}

// TestEnvInt tests boolean parsing.
func TestEnvBool(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		value   string
		want    bool
		wantErr bool
	}{
		{
			name:  "not empty boolean: 1",
			key:   "is_valid",
			value: "1",
			want:  true,
		},
		{
			name:  "not empty boolean: t",
			key:   "is_valid",
			value: "t",
			want:  true,
		},
		{
			name:  "not empty boolean: T",
			key:   "is_valid",
			value: "T",
			want:  true,
		},
		{
			name:  "not empty boolean: TRUE",
			key:   "is_valid",
			value: "TRUE",
			want:  true,
		},
		{
			name:  "not empty boolean: true",
			key:   "is_valid",
			value: "true",
			want:  true,
		},
		{
			name:  "not empty boolean: True",
			key:   "is_valid",
			value: "True",
			want:  true,
		},
		{
			name:  "not empty boolean: 0",
			key:   "is_valid",
			value: "0",
			want:  false,
		},
		{
			name:  "not empty boolean: f",
			key:   "is_valid",
			value: "f",
			want:  false,
		},
		{
			name:  "not empty boolean: F",
			key:   "is_valid",
			value: "F",
			want:  false,
		},
		{
			name:  "not empty boolean: FALSE",
			key:   "is_valid",
			value: "FALSE",
			want:  false,
		},
		{
			name:  "not empty boolean: false",
			key:   "is_valid",
			value: "false",
			want:  false,
		},
		{
			name:  "not empty boolean: False",
			key:   "is_valid",
			value: "False",
			want:  false,
		},
		{
			name:    "not empty not boolean",
			key:     "is_valid",
			value:   "anton",
			wantErr: true,
		},
		{
			name:    "empty 1",
			key:     "is_valid",
			value:   "",
			wantErr: true,
		},
		{
			name:    "empty 2",
			key:     "is_valid",
			value:   " ",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(tt.key, tt.value)

			value, err := envBool(tt.key)
			testutil.AssertNilError(t, err, tt.wantErr)
			if tt.wantErr {
				return
			}

			testutil.AssertEqual(t, value, tt.want)
		})
	}
}

// TestEnvInt tests string enum parsing.
func TestEnvEnum(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		allowed []string
		want    string
		wantErr bool
	}{
		{
			name:    "not empty allowed",
			key:     "type",
			allowed: []string{"string", "int", "bool"},
			want:    "string",
		},
		{
			name:    "not empty not allowed",
			key:     "type",
			allowed: []string{"string", "int", "bool"},
			want:    "time.Duration",
			wantErr: true,
		},
		{
			name:    "empty allowed",
			key:     "type",
			allowed: []string{},
			want:    "string",
			wantErr: true,
		},
		{
			name:    "nil allowed",
			key:     "type",
			allowed: nil,
			want:    "string",
			wantErr: true,
		},
		{
			name:    "empty 1",
			key:     "type",
			wantErr: true,
		},
		{
			name:    "empty",
			key:     "type",
			want:    " ",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(tt.key, tt.want)

			value, err := envEnum(tt.key, tt.allowed...)
			testutil.AssertNilError(t, err, tt.wantErr)
			if tt.wantErr {
				return
			}

			testutil.AssertEqual(t, value, tt.want)
		})
	}
}

// TestEnvInt tests duration parsing.
func TestEnvDuration(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		value   string
		want    time.Duration
		wantErr bool
	}{
		{
			name:  "valid duration: seconds",
			key:   "dur",
			value: "10s",
			want:  10 * time.Second,
		},
		{
			name:  "valid duration: minutes",
			key:   "dur",
			value: "5m",
			want:  5 * time.Minute,
		},
		{
			name:  "valid duration: hours",
			key:   "dur",
			value: "24h",
			want:  24 * time.Hour,
		},
		{
			name:  "valid duration: mixed",
			key:   "dur",
			value: "12h25m30s",
			want:  12*time.Hour + 25*time.Minute + 30*time.Second,
		},
		{
			name:  "valid duration: negative",
			key:   "dur",
			value: "-1h",
			want:  -1 * time.Hour,
		},
		{
			name:    "not empty not duration",
			key:     "dur",
			value:   "anton",
			wantErr: true,
		},
		{
			name:    "empty 1",
			key:     "dur",
			wantErr: true,
		},
		{
			name:    "empty 2",
			key:     "dur",
			value:   " ",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(tt.key, tt.value)

			value, err := envDuration(tt.key)
			testutil.AssertNilError(t, err, tt.wantErr)
			if tt.wantErr {
				return
			}

			testutil.AssertEqual(t, value, tt.want)
		})
	}
}

// TestIsValidIPv4 tests ipv4 address validation.
func TestIsValidIPv4(t *testing.T) {
	tests := []struct {
		name string
		val  string
		want bool
	}{
		{
			name: "ipv4",
			val:  "192.168.0.1",
			want: true,
		},
		{
			name: "ipv4 localhost",
			val:  "127.0.0.1",
			want: true,
		},
		{
			name: "ipv6",
			val:  "2001:db8:82ba:ebd1:f896:4032:1c37:1dfd",
			want: false,
		},
		{
			name: "ipv6 localhost",
			val:  "::1",
			want: false,
		},
		{
			name: "invalid ipv4",
			val:  "1.1.",
			want: false,
		},
		{
			name: "empty 1",
			val:  "",
			want: false,
		},
		{
			name: "empty 2",
			val:  " ",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutil.AssertEqual(t, isValidIPv4(tt.val), tt.want)
		})
	}
}

// TestIsValidIPv4 tests port number validation.
func TestIsValidPort(t *testing.T) {
	tests := []struct {
		name string
		val  int
		want bool
	}{
		{
			name: "valid port: 1",
			val:  1,
			want: true,
		},
		{
			name: "valid port: 22",
			val:  22,
			want: true,
		},
		{
			name: "valid port: 65535",
			val:  65535,
			want: true,
		},
		{
			name: "invalid port: 0",
			val:  0,
			want: false,
		},
		{
			name: "invalid port: 65536",
			val:  65536,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutil.AssertEqual(t, isValidPort(tt.val), tt.want)
		})
	}
}
