package capture

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"

	"go.laravel.com/db"
)

// Schemes returns the URL schemes handled by the offline capture driver.
func (d *noopDriver) Schemes() []string {
	return []string{"scheme-capture"}
}

// Open returns an in-memory sql.DB configured with the driver's SQL dialect.
func (d *noopDriver) Open(
	_ db.Config,
) (pool *sql.DB, dialect db.Dialect, err error) {
	if !isValidDialect(d.dialect) {
		return nil, 0, ErrUnsupportedDialect
	}
	return sql.OpenDB(noopConn{}), d.dialect, nil
}

// Failure classifies driver errors as OtherFailure.
func (d *noopDriver) Failure(_ error) db.Failure {
	return db.OtherFailure
}

// Code returns an empty database error code.
func (d *noopDriver) Code(_ error) string {
	return ""
}

// Connect returns a stateless offline no-op connection.
func (c noopConn) Connect(_ context.Context) (driver.Conn, error) {
	return c, nil
}

// Driver returns nil because sql.OpenDB uses Connect directly.
func (c noopConn) Driver() driver.Driver {
	return nil
}

// Prepare reports that prepared statements are unsupported during capture.
func (c noopConn) Prepare(_ string) (driver.Stmt, error) {
	return nil, errors.ErrUnsupported
}

// Close closes the offline connection or row set without side effects.
func (c noopConn) Close() error {
	return nil
}

// Begin starts a no-op database transaction.
func (c noopConn) Begin() (driver.Tx, error) {
	return c, nil
}

// BeginTx starts a no-op database transaction with options.
func (c noopConn) BeginTx(
	_ context.Context, _ driver.TxOptions,
) (driver.Tx, error) {
	return c, nil
}

// ExecContext succeeds without executing against a live database.
func (c noopConn) ExecContext(
	_ context.Context, _ string, _ []driver.NamedValue,
) (driver.Result, error) {
	return driver.RowsAffected(0), nil
}

// QueryContext returns an empty no-op row set.
func (c noopConn) QueryContext(
	_ context.Context, _ string, _ []driver.NamedValue,
) (driver.Rows, error) {
	return c, nil
}

// CheckNamedValue accepts every parameter value type during schema capture.
func (c noopConn) CheckNamedValue(_ *driver.NamedValue) error {
	return nil
}

// Commit commits the no-op transaction.
func (c noopConn) Commit() error {
	return nil
}

// Rollback rolls back the no-op transaction.
func (c noopConn) Rollback() error {
	return nil
}

// Columns returns nil for the empty no-op row set.
func (c noopConn) Columns() []string {
	return nil
}

// Next immediately returns io.EOF for the empty no-op row set.
func (c noopConn) Next(_ []driver.Value) error {
	return io.EOF
}

// isValidDialect reports whether dialect is one of Laravel's SQL dialects.
func isValidDialect(dialect db.Dialect) bool {
	switch dialect {
	case db.Postgres, db.MySQL, db.MariaDB, db.SQLite:
		return true
	default:
		return false
	}
}
