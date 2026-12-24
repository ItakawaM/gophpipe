// Package config implements config parsing utilities and structures.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"slices"
	"strconv"
	"time"

	"github.com/ItakawaM/gophpipe/internal/logging"
)

var (
	// allowedTransports represents all of the allowed mangos transport implementations.
	allowedTransports = []string{"tcp"}

	// allowedLoggingFormats represents all of the allowed
	// output formats of a logger.
	allowedLoggingFormats = map[string]logging.HandlerType{
		"json": logging.JSONHandler,
		"text": logging.TextHandler,
	}
)

// `env:""` tags are purely cosmetic and don't serve any sort of purpose
// aside from reminding me about the variables.

// Config contains parsed and validated environmental variables.
type Config struct {
	Global GlobalConfig
	Master MasterConfig
	Worker WorkerConfig
}

// formatInt returns a string representation of an integer.
// 0 is returned as an empty string.
func formatInt(n int) string {
	if n == 0 {
		return ""
	}

	return strconv.Itoa(n)
}

// OutAddr returns an address for the fan-out socket.
//
// It may return a malformed value if the Config is invalid.
func (c *Config) OutAddr() string {
	return fmt.Sprintf("%s://%s", c.Global.Transport, net.JoinHostPort(c.Master.Host, formatInt(c.Master.FanOutPort)))
}

// InAddr returns an address for the fan-in socket.
//
// It may return a malformed value if the Config is invalid.
func (c *Config) InAddr() string {
	return fmt.Sprintf("%s://%s", c.Global.Transport, net.JoinHostPort(c.Master.Host, formatInt(c.Master.FanInPort)))
}

// GlobalConfig contains variables shared between Master and Worker.
type GlobalConfig struct {
	Transport         string        `env:"TRANSPORT"`
	MaxAttempts       int           `env:"MAX_ATTEMPTS"`
	VisibilityTimeout time.Duration `env:"VISIBILITY_TIMEOUT"`
	Logger            LoggerConfig
}

// LoggerConfig contains variables scoped to logger configuration.
type LoggerConfig struct {
	Out   string              `env:"LOG_OUT"`
	Type  logging.HandlerType `env:"LOG_TYPE"`
	Level slog.Level          `env:"LOG_LEVEL"`
}

// MasterConfig contains variables scoped to the Master instance.
type MasterConfig struct {
	Name       string `env:"MASTER_NAME"`
	Host       string `env:"MASTER_HOST"`
	FanOutPort int    `env:"MASTER_FAN_OUT_PORT"`
	FanInPort  int    `env:"MASTER_FAN_IN_PORT"`
	SQLite     SQLiteConfig
	Sockets    SocketsConfig
}

// SQLiteConfig contains variables scoped to SQLite configuration.
type SQLiteConfig struct {
	Filepath    string        `env:"MASTER_SQLITE_FILE"`
	BusyTimeout time.Duration `env:"MASTER_SQLITE_BUSY_TIMEOUT"`
}

// SocketsConfig contains variables scoped to sockets configuration.
type SocketsConfig struct {
	SendQueueLength int           `env:"MASTER_SOCKETS_SEND_QUEUE_LEN"`
	SendDeadLine    time.Duration `env:"MASTER_SOCKETS_SEND_DEADLINE"`
}

// WorkerConfig contains variables scoped to the Worker instance.
type WorkerConfig struct {
	Name       string `env:"WORKER_NAME"`
	Goroutines int    `env:"WORKER_GOROUTINES"`
}

// Load parses and validates environmental variables.
// A malformed Config is returned on an error.
//
// It returns a joined error with all of the parsing and validation errors
// for each variable.
func (c *Config) Load() error {
	var errs []error

	errs = append(errs, c.Global.load())
	errs = append(errs, c.Master.load())
	errs = append(errs, c.Worker.load())

	return errors.Join(errs...)
}

func (c *GlobalConfig) load() error {
	var errs []error

	var err error
	c.Transport, err = envEnum("TRANSPORT", allowedTransports...)
	if err != nil {
		errs = append(errs, err)
	}

	c.MaxAttempts, err = envInt("MAX_ATTEMPTS")
	if err != nil {
		errs = append(errs, err)
	} else if c.MaxAttempts <= 0 {
		errs = append(errs, &EnvValidationError{
			key:    "MAX_ATTEMPTS",
			reason: "must be positive",
		})
	}

	c.VisibilityTimeout, err = envDuration("VISIBILITY_TIMEOUT")
	if err != nil {
		errs = append(errs, err)
	} else if c.VisibilityTimeout <= 0 {
		errs = append(errs, &EnvValidationError{
			key:    "VISIBILITY_TIMEOUT",
			reason: "must be positive",
		})
	}

	errs = append(errs, c.Logger.load())
	return errors.Join(errs...)
}

func (c *LoggerConfig) load() error {
	var errs []error

	var err error
	c.Out, err = envString("LOG_OUT", true)
	if err != nil {
		errs = append(errs, err)
	}

	t, err := envEnum("LOG_TYPE", slices.Collect(maps.Keys(allowedLoggingFormats))...)
	if err != nil {
		errs = append(errs, err)
	}
	c.Type = allowedLoggingFormats[t]

	l, err := envString("LOG_LEVEL", true)
	if err != nil {
		errs = append(errs, err)
	} else if err := c.Level.UnmarshalText([]byte(l)); err != nil {
		errs = append(errs, &EnvValidationError{
			key:    "LOG_LEVEL",
			reason: "invalid log level: " + l,
		})
	}

	return errors.Join(errs...)
}

func (c *MasterConfig) load() error {
	var errs []error

	var err error
	c.Name, err = envString("MASTER_NAME", false)
	if err != nil {
		errs = append(errs, err)
	}

	c.Host, err = envString("MASTER_HOST", true)
	if err != nil {
		errs = append(errs, err)
	}

	c.FanOutPort, err = envInt("MASTER_FAN_OUT_PORT")
	if err != nil {
		errs = append(errs, err)
	} else if !isValidPort(c.FanOutPort) {
		errs = append(errs, &EnvValidationError{
			key:    "MASTER_FAN_OUT_PORT",
			reason: "must be a valid port (1-65535)",
		})
	}

	c.FanInPort, err = envInt("MASTER_FAN_IN_PORT")
	if err != nil {
		errs = append(errs, err)
	} else if !isValidPort(c.FanInPort) {
		errs = append(errs, &EnvValidationError{
			key:    "MASTER_FAN_IN_PORT",
			reason: "must be a valid port (1-65535)",
		})
	}

	if isValidPort(c.FanInPort) && isValidPort(c.FanOutPort) && c.FanInPort == c.FanOutPort {
		errs = append(errs, &EnvValidationError{
			key:    "MASTER_FAN_IN_PORT",
			reason: "must differ from MASTER_FAN_OUT_PORT",
		})
	}

	errs = append(errs, c.SQLite.load())
	errs = append(errs, c.Sockets.load())

	return errors.Join(errs...)
}

func (c *SQLiteConfig) load() error {
	var errs []error

	var err error
	c.Filepath, err = envString("MASTER_SQLITE_FILE", true)
	if err != nil {
		errs = append(errs, err)
	}

	c.BusyTimeout, err = envDuration("MASTER_SQLITE_BUSY_TIMEOUT")
	if err != nil {
		errs = append(errs, err)
	} else if c.BusyTimeout <= 0 {
		errs = append(errs, &EnvValidationError{
			key:    "MASTER_SQLITE_BUSY_TIMEOUT",
			reason: "must be positive",
		})
	}

	return errors.Join(errs...)
}

func (c *SocketsConfig) load() error {
	var errs []error

	var err error
	c.SendQueueLength, err = envInt("MASTER_SOCKETS_SEND_QUEUE_LEN")
	if err != nil {
		errs = append(errs, err)
	} else if c.SendQueueLength <= 0 {
		errs = append(errs, &EnvValidationError{
			key:    "MASTER_SOCKETS_SEND_QUEUE_LEN",
			reason: "must be positive",
		})
	}

	c.SendDeadLine, err = envDuration("MASTER_SOCKETS_SEND_DEADLINE")
	if err != nil {
		errs = append(errs, err)
	} else if c.SendDeadLine <= 0 {
		errs = append(errs, &EnvValidationError{
			key:    "MASTER_SOCKETS_SEND_DEADLINE",
			reason: "must be positive",
		})
	}

	return errors.Join(errs...)
}

func (c *WorkerConfig) load() error {
	var errs []error

	var err error
	c.Name, err = envString("WORKER_NAME", false)
	if err != nil {
		errs = append(errs, err)
	}

	c.Goroutines, err = envInt("WORKER_GOROUTINES")
	if err != nil {
		errs = append(errs, err)
	} else if c.Goroutines <= 0 {
		errs = append(errs, &EnvValidationError{
			key:    "WORKER_GOROUTINES",
			reason: "must be positive",
		})
	}

	return errors.Join(errs...)
}
