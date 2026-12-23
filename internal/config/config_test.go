package config

import (
	"log/slog"
	"testing"
	"time"

	"github.com/ItakawaM/gophpipe/internal/logging"
	"github.com/ItakawaM/gophpipe/internal/testutil"
)

type envVar struct {
	name  string
	value string
}

var (
	// valid logger variables, so we test only the global ones
	validLoggerVars = []envVar{
		{
			name:  "LOG_OUT",
			value: "/dev/stdout",
		},
		{
			name:  "LOG_TYPE",
			value: "json",
		},
		{
			name:  "LOG_LEVEL",
			value: "info",
		},
	}

	validLoggerConf = LoggerConfig{
		Out:   "/dev/stdout",
		Type:  logging.JSONHandler,
		Level: slog.LevelInfo,
	}
)

// TestLoggerConfigLoad tests that the logger variables are parsed
// and validated correctly.
func TestLoggerConfigLoad(t *testing.T) {
	tests := []struct {
		name    string
		vars    []envVar
		want    LoggerConfig
		wantErr bool
	}{
		{
			name: "valid variables: json info",
			vars: []envVar{
				{
					name:  "LOG_OUT",
					value: "/dev/stdout",
				},
				{
					name:  "LOG_TYPE",
					value: "json",
				},
				{
					name:  "LOG_LEVEL",
					value: "info",
				},
			},
			want: LoggerConfig{
				Out:   "/dev/stdout",
				Type:  logging.JSONHandler,
				Level: slog.LevelInfo,
			},
		},
		{
			name: "valid variables: text warn",
			vars: []envVar{
				{
					name:  "LOG_OUT",
					value: "/dev/stdout",
				},
				{
					name:  "LOG_TYPE",
					value: "text",
				},
				{
					name:  "LOG_LEVEL",
					value: "warn",
				},
			},
			want: LoggerConfig{
				Out:   "/dev/stdout",
				Type:  logging.TextHandler,
				Level: slog.LevelWarn,
			},
		},
		{
			name: "invalid variables: empty out",
			vars: []envVar{
				{
					name:  "LOG_OUT",
					value: " ",
				},
				{
					name:  "LOG_TYPE",
					value: "text",
				},
				{
					name:  "LOG_LEVEL",
					value: "warn",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: unknown type",
			vars: []envVar{
				{
					name:  "LOG_OUT",
					value: "file.xml",
				},
				{
					name:  "LOG_TYPE",
					value: "xml",
				},
				{
					name:  "LOG_LEVEL",
					value: "warn",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: unknown level",
			vars: []envVar{
				{
					name:  "LOG_OUT",
					value: "file.json",
				},
				{
					name:  "LOG_TYPE",
					value: "json",
				},
				{
					name:  "LOG_LEVEL",
					value: "emergency",
				},
			},
			wantErr: true,
		},
		// custom levels can't be parsed this way
		{
			name: "invalid variables: fatal level",
			vars: []envVar{
				{
					name:  "LOG_OUT",
					value: "file.json",
				},
				{
					name:  "LOG_TYPE",
					value: "json",
				},
				{
					name:  "LOG_LEVEL",
					value: "fatal",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: all empty",
			vars: []envVar{
				{
					name:  "LOG_OUT",
					value: " ",
				},
				{
					name:  "LOG_TYPE",
					value: "",
				},
				{
					name:  "LOG_LEVEL",
					value: "",
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, env := range tt.vars {
				t.Setenv(env.name, env.value)
			}

			conf := &LoggerConfig{}
			err := conf.load()
			testutil.AssertNilError(t, err, tt.wantErr)
			if tt.wantErr {
				return
			}

			testutil.AssertEqual(t, *conf, tt.want)
		})
	}
}

// TestGlobalConfigLoad tests that the global variables are parsed
// and validated correctly.
func TestGlobalConfigLoad(t *testing.T) {
	tests := []struct {
		name    string
		vars    []envVar
		want    GlobalConfig
		wantErr bool
	}{
		{
			name: "valid variables",
			vars: []envVar{
				{
					name:  "TRANSPORT",
					value: "tcp",
				},
				{
					name:  "MAX_ATTEMPTS",
					value: "3",
				},
				{
					name:  "VISIBILITY_TIMEOUT",
					value: "30s",
				},
			},
			want: GlobalConfig{
				Transport:         "tcp",
				MaxAttempts:       3,
				VisibilityTimeout: 30 * time.Second,
			},
		},
		{
			name: "invalid variables: unknown transport",
			vars: []envVar{
				{
					name:  "TRANSPORT",
					value: "udp",
				},
				{
					name:  "MAX_ATTEMPTS",
					value: "3",
				},
				{
					name:  "VISIBILITY_TIMEOUT",
					value: "30s",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: negative max attempts",
			vars: []envVar{
				{
					name:  "TRANSPORT",
					value: "tcp",
				},
				{
					name:  "MAX_ATTEMPTS",
					value: "-3",
				},
				{
					name:  "VISIBILITY_TIMEOUT",
					value: "30s",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: negative visibility timeout",
			vars: []envVar{
				{
					name:  "TRANSPORT",
					value: "tcp",
				},
				{
					name:  "MAX_ATTEMPTS",
					value: "3",
				},
				{
					name:  "VISIBILITY_TIMEOUT",
					value: "-50s",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: invalid duration",
			vars: []envVar{
				{
					name:  "TRANSPORT",
					value: "tcp",
				},
				{
					name:  "MAX_ATTEMPTS",
					value: "3",
				},
				{
					name:  "VISIBILITY_TIMEOUT",
					value: "15g",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: all missing",
			vars: []envVar{
				{
					name:  "TRANSPORT",
					value: "",
				},
				{
					name:  "MAX_ATTEMPTS",
					value: " ",
				},
				{
					name:  "VISIBILITY_TIMEOUT",
					value: "   ",
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.vars = append(tt.vars, validLoggerVars...)
			tt.want.Logger = validLoggerConf

			for _, env := range tt.vars {
				t.Setenv(env.name, env.value)
			}

			conf := &GlobalConfig{}
			err := conf.load()
			testutil.AssertNilError(t, err, tt.wantErr)
			if tt.wantErr {
				return
			}

			testutil.AssertEqual(t, *conf, tt.want)
		})
	}
}

// TestWorkerConfigLoad tests that the worker variables are parsed
// and validated correctly.
func TestWorkerConfigLoad(t *testing.T) {
	tests := []struct {
		name    string
		vars    []envVar
		want    WorkerConfig
		wantErr bool
	}{
		{
			name: "valid variables",
			vars: []envVar{
				{
					name:  "WORKER_NAME",
					value: "worker",
				},
				{
					name:  "WORKER_GOROUTINES",
					value: "6",
				},
			},
			want: WorkerConfig{
				Name:       "worker",
				Goroutines: 6,
			},
		},
		{
			name: "valid variables: empty name",
			vars: []envVar{
				{
					name:  "WORKER_NAME",
					value: "",
				},
				{
					name:  "WORKER_GOROUTINES",
					value: "6",
				},
			},
			want: WorkerConfig{
				Name:       "",
				Goroutines: 6,
			},
		},
		{
			name: "invalid variables: invalid int",
			vars: []envVar{
				{
					name:  "WORKER_NAME",
					value: "worker",
				},
				{
					name:  "WORKER_GOROUTINES",
					value: "a",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: non-positive goroutines",
			vars: []envVar{
				{
					name:  "WORKER_NAME",
					value: "worker",
				},
				{
					name:  "WORKER_GOROUTINES",
					value: "0",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: all empty",
			vars: []envVar{
				{
					name:  "WORKER_NAME",
					value: " ",
				},
				{
					name:  "WORKER_GOROUTINES",
					value: "",
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, env := range tt.vars {
				t.Setenv(env.name, env.value)
			}

			conf := &WorkerConfig{}
			err := conf.load()
			testutil.AssertNilError(t, err, tt.wantErr)
			if tt.wantErr {
				return
			}

			testutil.AssertEqual(t, *conf, tt.want)
		})
	}
}
