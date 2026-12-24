package config

import (
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/ItakawaM/gophpipe/internal/logging"
	"github.com/ItakawaM/gophpipe/internal/testutil"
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
		tt.vars = append(tt.vars, validLoggerVars...)
		tt.want.Logger = validLoggerConf

		t.Run(tt.name, func(t *testing.T) {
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

// TestSocketsConfigLoad tests that the sockets variables are parsed
// and validated correctly.
func TestSocketsConfigLoad(t *testing.T) {
	tests := []struct {
		name    string
		vars    []envVar
		want    SocketsConfig
		wantErr bool
	}{
		{
			name: "valid variables",
			vars: []envVar{
				{
					name:  "MASTER_SOCKETS_SEND_QUEUE_LEN",
					value: "256",
				},
				{
					name:  "MASTER_SOCKETS_SEND_DEADLINE",
					value: "5s",
				},
			},
			want: SocketsConfig{
				SendQueueLength: 256,
				SendDeadLine:    5 * time.Second,
			},
		},
		{
			name: "invalid variables: negative queue length",
			vars: []envVar{
				{
					name:  "MASTER_SOCKETS_SEND_QUEUE_LEN",
					value: "-1",
				},
				{
					name:  "MASTER_SOCKETS_SEND_DEADLINE",
					value: "5s",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: negative deadline",
			vars: []envVar{
				{
					name:  "MASTER_SOCKETS_SEND_QUEUE_LEN",
					value: "256",
				},
				{
					name:  "MASTER_SOCKETS_SEND_DEADLINE",
					value: "-15s",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: empty queue length",
			vars: []envVar{
				{
					name:  "MASTER_SOCKETS_SEND_QUEUE_LEN",
					value: "",
				},
				{
					name:  "MASTER_SOCKETS_SEND_DEADLINE",
					value: "5s",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: empty deadline",
			vars: []envVar{
				{
					name:  "MASTER_SOCKETS_SEND_QUEUE_LEN",
					value: "256",
				},
				{
					name:  "MASTER_SOCKETS_SEND_DEADLINE",
					value: " ",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: invalid int",
			vars: []envVar{
				{
					name:  "MASTER_SOCKETS_SEND_QUEUE_LEN",
					value: "gf",
				},
				{
					name:  "MASTER_SOCKETS_SEND_DEADLINE",
					value: "5s",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: invalid duration",
			vars: []envVar{
				{
					name:  "MASTER_SOCKETS_SEND_QUEUE_LEN",
					value: "256",
				},
				{
					name:  "MASTER_SOCKETS_SEND_DEADLINE",
					value: "g5s",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: all empty",
			vars: []envVar{
				{
					name:  "MASTER_SOCKETS_SEND_QUEUE_LEN",
					value: " ",
				},
				{
					name:  "MASTER_SOCKETS_SEND_DEADLINE",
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

			conf := &SocketsConfig{}
			err := conf.load()
			testutil.AssertNilError(t, err, tt.wantErr)
			if tt.wantErr {
				return
			}

			testutil.AssertEqual(t, *conf, tt.want)
		})
	}
}

// TestSQLiteConfigLoad tests that the SQLite variables are parsed
// and validated correctly.
func TestSQLiteConfigLoad(t *testing.T) {
	tests := []struct {
		name    string
		vars    []envVar
		want    SQLiteConfig
		wantErr bool
	}{
		{
			name: "valid variables",
			vars: []envVar{
				{
					name:  "MASTER_SQLITE_FILE",
					value: "data/master.db",
				},
				{
					name:  "MASTER_SQLITE_BUSY_TIMEOUT",
					value: "30s",
				},
			},
			want: SQLiteConfig{
				Filepath:    "data/master.db",
				BusyTimeout: 30 * time.Second,
			},
		},
		{
			name: "invalid variables: invalid duration",
			vars: []envVar{
				{
					name:  "MASTER_SQLITE_FILE",
					value: "data/master.db",
				},
				{
					name:  "MASTER_SQLITE_BUSY_TIMEOUT",
					value: "g30s",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: negative duration",
			vars: []envVar{
				{
					name:  "MASTER_SQLITE_FILE",
					value: "data/master.db",
				},
				{
					name:  "MASTER_SQLITE_BUSY_TIMEOUT",
					value: "-130s",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: empty timeout",
			vars: []envVar{
				{
					name:  "MASTER_SQLITE_FILE",
					value: "data/master.db",
				},
				{
					name:  "MASTER_SQLITE_BUSY_TIMEOUT",
					value: " ",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: empty file",
			vars: []envVar{
				{
					name:  "MASTER_SQLITE_FILE",
					value: " ",
				},
				{
					name:  "MASTER_SQLITE_BUSY_TIMEOUT",
					value: "30s",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: all empty",
			vars: []envVar{
				{
					name:  "MASTER_SQLITE_FILE",
					value: " ",
				},
				{
					name:  "MASTER_SQLITE_BUSY_TIMEOUT",
					value: "  ",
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

			conf := &SQLiteConfig{}
			err := conf.load()
			testutil.AssertNilError(t, err, tt.wantErr)
			if tt.wantErr {
				return
			}

			testutil.AssertEqual(t, *conf, tt.want)
		})
	}
}

// TestMasterConfigLoad tests that the Master variables are parsed
// and validated correctly.
func TestMasterConfigLoad(t *testing.T) {
	tests := []struct {
		name    string
		vars    []envVar
		want    MasterConfig
		wantErr bool
	}{
		{
			name: "valid variables",
			vars: []envVar{
				{
					name:  "MASTER_NAME",
					value: "master",
				},
				{
					name:  "MASTER_HOST",
					value: "127.0.0.1",
				},
				{
					name:  "MASTER_FAN_OUT_PORT",
					value: "40899",
				},
				{
					name:  "MASTER_FAN_IN_PORT",
					value: "40900",
				},
			},
			want: MasterConfig{
				Name:       "master",
				Host:       "127.0.0.1",
				FanOutPort: 40899,
				FanInPort:  40900,
			},
		},
		{
			name: "valid variables: empty name",
			vars: []envVar{
				{
					name:  "MASTER_NAME",
					value: "",
				},
				{
					name:  "MASTER_HOST",
					value: "127.0.0.1",
				},
				{
					name:  "MASTER_FAN_OUT_PORT",
					value: "40899",
				},
				{
					name:  "MASTER_FAN_IN_PORT",
					value: "40900",
				},
			},
			want: MasterConfig{
				Name:       "",
				Host:       "127.0.0.1",
				FanOutPort: 40899,
				FanInPort:  40900,
			},
		},
		{
			name: "invalid variables: empty host",
			vars: []envVar{
				{
					name:  "MASTER_NAME",
					value: "master",
				},
				{
					name:  "MASTER_HOST",
					value: "",
				},
				{
					name:  "MASTER_FAN_OUT_PORT",
					value: "40899",
				},
				{
					name:  "MASTER_FAN_IN_PORT",
					value: "40900",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: empty fan out port",
			vars: []envVar{
				{
					name:  "MASTER_NAME",
					value: "master",
				},
				{
					name:  "MASTER_HOST",
					value: "127.0.0.1",
				},
				{
					name:  "MASTER_FAN_OUT_PORT",
					value: "",
				},
				{
					name:  "MASTER_FAN_IN_PORT",
					value: "40900",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: empty fan in port",
			vars: []envVar{
				{
					name:  "MASTER_NAME",
					value: "master",
				},
				{
					name:  "MASTER_HOST",
					value: "127.0.0.1",
				},
				{
					name:  "MASTER_FAN_OUT_PORT",
					value: "40899",
				},
				{
					name:  "MASTER_FAN_IN_PORT",
					value: " ",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: invalid fan out port",
			vars: []envVar{
				{
					name:  "MASTER_NAME",
					value: "master",
				},
				{
					name:  "MASTER_HOST",
					value: "127.0.0.1",
				},
				{
					name:  "MASTER_FAN_OUT_PORT",
					value: "-3",
				},
				{
					name:  "MASTER_FAN_IN_PORT",
					value: "40900",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: invalid fan in port",
			vars: []envVar{
				{
					name:  "MASTER_NAME",
					value: "master",
				},
				{
					name:  "MASTER_HOST",
					value: "127.0.0.1",
				},
				{
					name:  "MASTER_FAN_OUT_PORT",
					value: "40899",
				},
				{
					name:  "MASTER_FAN_IN_PORT",
					value: "-1",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: diplicate ports",
			vars: []envVar{
				{
					name:  "MASTER_NAME",
					value: "master",
				},
				{
					name:  "MASTER_HOST",
					value: "127.0.0.1",
				},
				{
					name:  "MASTER_FAN_OUT_PORT",
					value: "40899",
				},
				{
					name:  "MASTER_FAN_IN_PORT",
					value: "40899",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: invalid int",
			vars: []envVar{
				{
					name:  "MASTER_NAME",
					value: "master",
				},
				{
					name:  "MASTER_HOST",
					value: "127.0.0.1",
				},
				{
					name:  "MASTER_FAN_OUT_PORT",
					value: "a",
				},
				{
					name:  "MASTER_FAN_IN_PORT",
					value: "b",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid variables: all empty",
			vars: []envVar{
				{
					name:  "MASTER_NAME",
					value: " ",
				},
				{
					name:  "MASTER_HOST",
					value: " ",
				},
				{
					name:  "MASTER_FAN_OUT_PORT",
					value: " ",
				},
				{
					name:  "MASTER_FAN_IN_PORT",
					value: " ",
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		tt.vars = append(tt.vars, validSQLiteVars...)
		tt.vars = append(tt.vars, validSocketsVars...)

		tt.want.SQLite = validSQLiteConf
		tt.want.Sockets = validSocketsConf

		t.Run(tt.name, func(t *testing.T) {
			for _, env := range tt.vars {
				t.Setenv(env.name, env.value)
			}

			conf := &MasterConfig{}
			err := conf.load()
			testutil.AssertNilError(t, err, tt.wantErr)
			if tt.wantErr {
				return
			}

			testutil.AssertEqual(t, *conf, tt.want)
		})
	}
}

// TestConfigLoad tests that variables are parsed
// and validated correctly.
func TestConfigLoad(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		os.Clearenv()

		conf := &Config{}
		err := conf.Load()
		testutil.AssertNilError(t, err, true)
	})

	t.Run("valid", func(t *testing.T) {
		want := Config{}
		want.Master = validMasterConf
		want.Global = validGlobalConf
		want.Worker = validWorkerConf

		var vars []envVar
		vars = append(vars, validMasterVars...)
		vars = append(vars, validSQLiteVars...)
		vars = append(vars, validSocketsVars...)
		vars = append(vars, validGlobalVars...)
		vars = append(vars, validLoggerVars...)
		vars = append(vars, validWorkerVars...)

		for _, env := range vars {
			t.Setenv(env.name, env.value)
		}

		conf := &Config{}
		err := conf.Load()
		testutil.AssertNilError(t, err, false)
		testutil.AssertEqual(t, *conf, want)
	})
}

// TestOutAddr tests that the fan out address is constructed correctly.
func TestOutAddr(t *testing.T) {
	tests := []struct {
		name string
		conf Config
		want string
	}{
		{
			name: "empty",
			conf: Config{},
			want: "://:",
		},
		{
			name: "tcp 127.0.0.1 39999",
			conf: Config{
				Global: GlobalConfig{
					Transport: "tcp",
				},
				Master: MasterConfig{
					Host:       "127.0.0.1",
					FanOutPort: 39999,
				},
			},
			want: "tcp://127.0.0.1:39999",
		},
		{
			name: "tcp hostname 39999",
			conf: Config{
				Global: GlobalConfig{
					Transport: "tcp",
				},
				Master: MasterConfig{
					Host:       "master",
					FanOutPort: 39999,
				},
			},
			want: "tcp://master:39999",
		},
		{
			name: "tcp ipv6 localhost 39999",
			conf: Config{
				Global: GlobalConfig{
					Transport: "tcp",
				},
				Master: MasterConfig{
					Host:       "::1",
					FanOutPort: 39999,
				},
			},
			want: "tcp://[::1]:39999",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutil.AssertEqual(t, tt.conf.OutAddr(), tt.want)
		})
	}
}

// TestInAddr tests that the fan in address is constructed correctly.
func TestInAddr(t *testing.T) {
	tests := []struct {
		name string
		conf Config
		want string
	}{
		{
			name: "empty",
			conf: Config{},
			want: "://:",
		},
		{
			name: "tcp 127.0.0.1 40000",
			conf: Config{
				Global: GlobalConfig{
					Transport: "tcp",
				},
				Master: MasterConfig{
					Host:      "127.0.0.1",
					FanInPort: 40000,
				},
			},
			want: "tcp://127.0.0.1:40000",
		},
		{
			name: "tcp hostname 40000",
			conf: Config{
				Global: GlobalConfig{
					Transport: "tcp",
				},
				Master: MasterConfig{
					Host:      "master",
					FanInPort: 40000,
				},
			},
			want: "tcp://master:40000",
		},
		{
			name: "tcp ipv6 localhost 40000",
			conf: Config{
				Global: GlobalConfig{
					Transport: "tcp",
				},
				Master: MasterConfig{
					Host:      "::1",
					FanInPort: 40000,
				},
			},
			want: "tcp://[::1]:40000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutil.AssertEqual(t, tt.conf.InAddr(), tt.want)
		})
	}
}
