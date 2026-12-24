package config

import (
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

// envString parses a string value from environment variables.
//
// It returns EnvParsingError if the variable is required, but missing.
func envString(key string, isRequired bool) (string, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if isRequired && value == "" {
		return "", &EnvParsingError{
			key:    key,
			reason: "must be set",
		}
	}

	return value, nil
}

// envInt parses an integer value from environment variables.
//
// It returns EnvParsingError if the variable is empty
// or is not a valid integer.
func envInt(key string) (int, error) {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return 0, &EnvParsingError{
			key:    key,
			reason: "must be set",
		}
	}

	i, err := strconv.Atoi(val)
	if err != nil {
		return 0, &EnvParsingError{
			key:    key,
			reason: "not a valid integer value: " + val,
		}
	}

	return i, nil
}

// envBool parses a boolean value from environment variables.
//
// It returns EnvParsingError if the variable is empty
// or is not a valid boolean.
func envBool(key string) (bool, error) {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return false, &EnvParsingError{
			key:    key,
			reason: "must be set",
		}
	}

	b, err := strconv.ParseBool(val)
	if err != nil {
		return false, &EnvParsingError{
			key:    key,
			reason: "not a valid boolean value: " + val,
		}
	}

	return b, nil
}

// envEnum parses a string enum value from environment variables.
//
// It returns EnvParsingError if the variable is empty or is not allowed.
func envEnum(key string, allowed ...string) (string, error) {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return "", &EnvParsingError{
			key:    key,
			reason: "must be set",
		}
	}

	if !slices.Contains(allowed, val) {
		return "", &EnvParsingError{
			key:    key,
			reason: "must be one of the following: " + strings.Join(allowed, ","),
		}
	}

	return val, nil
}

// envEnum parses a duration value from environment variables.
//
// It returns EnvParsingError if the variable is empty
// or is not a valid duration.
func envDuration(key string) (time.Duration, error) {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return 0, &EnvParsingError{
			key:    key,
			reason: "must be set",
		}
	}

	d, err := time.ParseDuration(val)
	if err != nil {
		return 0, &EnvParsingError{
			key:    key,
			reason: "not a valid duration value: " + val,
		}
	}

	return d, nil
}

// isValidIPv4 checks whether val is a valid ipv4 address.
func isValidIPv4(val string) bool {
	ip := net.ParseIP(val)
	return ip != nil && ip.To4() != nil
}

// isValidPort checks whether val is a valid port number.
func isValidPort(val int) bool {
	return val > 0 && val <= 65535
}
