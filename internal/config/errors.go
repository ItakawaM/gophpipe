package config

import "fmt"

// EnvParsingError implements error.
//
// It is returned on a parsing failure: missing or empty required variable,
// type mismatch or invalid enum value.
type EnvParsingError struct {
	key    string
	reason string
}

// Error implements error.
func (e *EnvParsingError) Error() string {
	return fmt.Sprintf("error parsing %s: %s", e.key, e.reason)
}

// EnvValidationError implements error.
//
// It is returned on a validation failure: negative integer where a positive one is required,
// invalid port or ipv4 address, etc.
type EnvValidationError struct {
	key    string
	reason string
}

// Error implements error.
func (e *EnvValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.key, e.reason)
}
