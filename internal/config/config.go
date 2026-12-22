// Package config implements config parsing utilities and structures.
package config

import (
	"errors"
	"log/slog"
	"maps"
	"slices"
	"time"

	"github.com/ItakawaM/gophpipe/internal/logging"
)

// TODO: ADD TESTS
// TODO: ADD DOCUMENTATION
// TODO: REFACTOR STRUCTS AND GLOBAL VARIABLES

type Config struct {
	Global GlobalConfig
	Master MasterConfig
	Worker WorkerConfig
}

type GlobalConfig struct {
	Transport         string
	MaxAttempts       int
	VisibilityTimeout time.Duration
	Logger            LoggerConfig
}

var allowedTransports = []string{"tcp"}

type LoggerConfig struct {
	Out   string
	Type  logging.HandlerType
	Level slog.Level
}

var handlerTypes = map[string]logging.HandlerType{
	"json": logging.JSONHandler,
	"text": logging.TextHandler,
}

type MasterConfig struct {
	// TODO: ADD METHODS FOR PUSH/PULL ADDR CREATION

	Name       string
	Host       string
	FanOutPort int
	FanInPort  int
	SQLite     SQLiteConfig
	Sockets    SocketsConfig
}

type SQLiteConfig struct {
	Filepath    string
	BusyTimeout time.Duration
}

type SocketsConfig struct {
	SendQueueLength int
	SendDeadLine    time.Duration
}

type WorkerConfig struct {
	Name       string
	Goroutines int
}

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

	t, err := envEnum("LOG_TYPE", slices.Collect(maps.Keys(handlerTypes))...)
	if err != nil {
		errs = append(errs, err)
	}
	c.Type = handlerTypes[t]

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
			reason: "must be a valid port (0-65535)",
		})
	}

	c.FanInPort, err = envInt("MASTER_FAN_IN_PORT")
	if err != nil {
		errs = append(errs, err)
	} else if !isValidPort(c.FanInPort) {
		errs = append(errs, &EnvValidationError{
			key:    "MASTER_FAN_IN_PORT",
			reason: "must be a valid port (0-65535)",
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
