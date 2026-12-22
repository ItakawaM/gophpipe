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
	return fmt.Sprintf("`%s`: %s", e.key, e.reason)
}
