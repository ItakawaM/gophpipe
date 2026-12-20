package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"time"

	"modernc.org/sqlite"
)

// SQLiteParams is used to establish a SQLite connection pool.
//
// Connections is the max number of Open and Idle connections.
// Setting Connections to 0 will result in an unlimited connection pool.
//
// Setting ReadOnly as false forces Connections to 1
// because SQLite locks the entire DB file on writes.
//
// Those SQLite pragmas are applied automatically:
//   - _pragma=journal_mode(WAL)
//   - _pragma=synchronous(NORMAL)
//   - _pragma=query_only(true) (if ReadOnly)
//   - _txlock=immediate (if not ReadOnly)
type SQLiteParams struct {
	Path        string
	BusyTimeout time.Duration
	ReadOnly    bool
	Connections int
}

// String implements Stringer.
//
// It constructs a DSN for SQLite.
func (p *SQLiteParams) String() string {
	q := make(url.Values)
	q.Add("_pragma", fmt.Sprintf("busy_timeout(%d)", p.BusyTimeout.Milliseconds()))
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "synchronous(NORMAL)")

	if p.ReadOnly {
		q.Add("_pragma", "query_only(true)")
	} else {
		q.Add("_txlock", "immediate")
	}

	dsn := url.URL{
		Scheme:   "file",
		Opaque:   p.Path,
		RawQuery: q.Encode(),
	}

	return dsn.String()
}

// NewSQLite creates a SQLite connection pool with the provided params (See: SQLiteParams).
// It creates a DB file if it does not exist.
//
// It returns an error if the DB filepath is not accessible.
func NewSQLite(ctx context.Context, params SQLiteParams) (*sql.DB, error) {
	db, err := sql.Open("sqlite", params.String())
	if err != nil {
		return nil, fmt.Errorf("sql.Open: %w", err)
	}

	// just a single writer connection
	if !params.ReadOnly {
		params.Connections = 1
	}

	db.SetMaxOpenConns(params.Connections)
	db.SetMaxIdleConns(params.Connections)

	if err := db.PingContext(ctx); err != nil {
		// I am not even sure if this can happen
		_ = db.Close()
		return nil, fmt.Errorf("db.PingContext: %w", err)
	}

	return db, nil
}

// IsErrCode returns true when error's code matches the provided.
// Otherwise, it returns false.
func IsErrCode(err error, code int) bool {
	if sqliteErr, ok := errors.AsType[*sqlite.Error](err); ok {
		return sqliteErr.Code() == code
	}

	return false
}
