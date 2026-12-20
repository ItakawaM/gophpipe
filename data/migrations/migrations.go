package migrations

import "embed"

// FS contains all up and down migrations.
// It is used to run migrations in test files against a temporary database.
//
//go:embed *.sql
var FS embed.FS
