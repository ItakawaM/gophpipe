package models

import "errors"

var (
	// ErrInvalidValue is returned on a failed column/table constraint check.
	ErrInvalidValue = errors.New("models: invalid value")

	// ErrAlreadyExists is returned when an entry with such primary key already exists.
	ErrAlreadyExists = errors.New("models: already exists")

	// ErrInternal is returned on an unexpected SQLite failure.
	ErrInternal = errors.New("models: internal error")

	// ErrNotFound is returned when no such row exists.
	ErrNotFound = errors.New("models: row not found")
)
