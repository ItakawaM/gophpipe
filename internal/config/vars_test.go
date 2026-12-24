package config

import (
	"log/slog"
	"time"

	"github.com/ItakawaM/gophpipe/internal/logging"
)

// envVar is an environment variable.
type envVar struct {
	name  string
	value string
}

var (
	// validLoggerVars is a valid set of LoggerConfig variables.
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

	// validLoggerConf is a valid LoggerConfig.
	validLoggerConf = LoggerConfig{
		Out:   "/dev/stdout",
		Type:  logging.JSONHandler,
		Level: slog.LevelInfo,
	}
)

var (
	// validGlobalVars is a valid set of validGlobalConf variables.
	validGlobalVars = []envVar{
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
	}

	// validGlobalConf is a valid GlobalConfig.
	validGlobalConf = GlobalConfig{
		Transport:         "tcp",
		MaxAttempts:       3,
		VisibilityTimeout: 30 * time.Second,
		Logger:            validLoggerConf,
	}
)

var (
	// validSocketsVars is a valid set of SocketsConfig variables.
	validSocketsVars = []envVar{
		{
			name:  "MASTER_SOCKETS_SEND_QUEUE_LEN",
			value: "256",
		},
		{
			name:  "MASTER_SOCKETS_SEND_DEADLINE",
			value: "5s",
		},
	}

	// validSocketsConf is a valid SocketsConfig.
	validSocketsConf = SocketsConfig{
		SendQueueLength: 256,
		SendDeadLine:    5 * time.Second,
	}
)

var (
	// validSQLiteVars is a valid set of SQLiteConfig variables.
	validSQLiteVars = []envVar{
		{
			name:  "MASTER_SQLITE_FILE",
			value: "data/master.db",
		},
		{
			name:  "MASTER_SQLITE_BUSY_TIMEOUT",
			value: "30s",
		},
	}

	// validSQLiteConf is a valid SQLiteConfig.
	validSQLiteConf = SQLiteConfig{
		Filepath:    "data/master.db",
		BusyTimeout: 30 * time.Second,
	}
)

var (
	// validWorkerVars is a valid set of WorkerConfig variables.
	validWorkerVars = []envVar{
		{
			name:  "WORKER_NAME",
			value: "worker",
		},
		{
			name:  "WORKER_GOROUTINES",
			value: "6",
		},
	}

	// validWorkerConf is a valid WorkerConfig.
	validWorkerConf = WorkerConfig{
		Name:       "worker",
		Goroutines: 6,
	}
)

var (
	// validMasterVars is a valid set of MasterConfig variables.
	validMasterVars = []envVar{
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
	}

	// validMasterConf is a valid MasterConfig.
	validMasterConf = MasterConfig{
		Name:       "master",
		Host:       "127.0.0.1",
		FanOutPort: 40899,
		FanInPort:  40900,
		SQLite:     validSQLiteConf,
		Sockets:    validSocketsConf,
	}
)
