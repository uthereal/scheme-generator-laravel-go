// Package capture replays go.laravel.com/db migrations against an in-memory
// recording PostgreSQL driver to extract deterministic SQL DDL statements.
package capture

import (
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"io"
	"slices"
	"strings"
	"sync"

	"go.laravel.com/db"
)

// CaptureDriver records DDL statements executed through go.laravel.com/db.
type CaptureDriver interface {
	db.Driver
	// Statements returns a snapshot of the normalized DDL statements captured.
	Statements() []string
	// Reset clears all previously captured SQL statements.
	Reset()
}

// defaultDriver implements CaptureDriver.
type defaultDriver struct {
	mu         sync.Mutex
	statements []string
}

// captureConnector implements sql/driver.Connector and sql/driver.Driver.
type captureConnector struct {
	drv *defaultDriver
}

// captureConn implements database/sql/driver connection interfaces.
type captureConn struct {
	drv *defaultDriver
}

// captureTx implements database/sql/driver.Tx as a no-op transaction.
type captureTx struct{}

// captureRows implements database/sql/driver.Rows for introspection queries.
type captureRows struct {
	columns []string
	rows    [][]sqldriver.Value
	idx     int
}

// NewDriver constructs an in-memory recording PostgreSQL CaptureDriver.
func NewDriver() CaptureDriver {
	return &defaultDriver{}
}

// Schemes returns the URL schemes handled by the capture driver.
func (d *defaultDriver) Schemes() []string {
	return []string{"scheme-capture"}
}

// Open configures an in-memory *sql.DB speaking the PostgreSQL dialect.
func (d *defaultDriver) Open(cfg db.Config) (*sql.DB, db.Dialect, error) {
	pool := sql.OpenDB(cfg.WrapConnector(&captureConnector{drv: d}))
	cfg.Apply(pool)
	return pool, db.Postgres, nil
}

// Failure classifies capture driver errors as OtherFailure.
func (d *defaultDriver) Failure(_ error) db.Failure {
	return db.OtherFailure
}

// Code returns an empty error code for capture driver errors.
func (d *defaultDriver) Code(_ error) string {
	return ""
}

// Statements returns a copy of the captured DDL statements.
func (d *defaultDriver) Statements() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.statements)
}

// Reset clears any previously captured DDL statements.
func (d *defaultDriver) Reset() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.statements = nil
}

// Connect implements database/sql/driver.Connector.
func (c *captureConnector) Connect(_ context.Context) (sqldriver.Conn, error) {
	return &captureConn{drv: c.drv}, nil
}

// Driver implements database/sql/driver.Connector.
func (c *captureConnector) Driver() sqldriver.Driver {
	return c
}

// Open implements database/sql/driver.Driver.
func (c *captureConnector) Open(_ string) (sqldriver.Conn, error) {
	return &captureConn{drv: c.drv}, nil
}

// record normalizes and appends a DDL statement when non-transactional.
func (d *defaultDriver) record(query string) {
	stmt := normalizeStatement(query)
	if stmt == "" {
		return
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	d.statements = append(d.statements, stmt)
}

// Prepare returns ErrUnsupportedOperation because DDL runs unprepared.
func (c *captureConn) Prepare(_ string) (sqldriver.Stmt, error) {
	return nil, ErrUnsupportedOperation
}

// Close closes the in-memory capture connection.
func (c *captureConn) Close() error {
	return nil
}

// Begin starts a no-op capture transaction.
func (c *captureConn) Begin() (sqldriver.Tx, error) {
	return captureTx{}, nil
}

// BeginTx starts a no-op capture transaction with options.
func (c *captureConn) BeginTx(
	_ context.Context, _ sqldriver.TxOptions,
) (sqldriver.Tx, error) {
	return captureTx{}, nil
}

// Ping reports that the in-memory capture connection is healthy.
func (c *captureConn) Ping(_ context.Context) error {
	return nil
}

// ResetSession keeps the in-memory connection reusable across queries.
func (c *captureConn) ResetSession(_ context.Context) error {
	return nil
}

// CheckNamedValue accepts any parameter type passed by go.laravel.com/db.
func (c *captureConn) CheckNamedValue(_ *sqldriver.NamedValue) error {
	return nil
}

// ExecContext records non-transaction-control SQL statements.
func (c *captureConn) ExecContext(
	ctx context.Context, query string, _ []sqldriver.NamedValue,
) (sqldriver.Result, error) {
	err := ctx.Err()
	if err != nil {
		return nil, err
	}
	c.drv.record(query)
	return sqldriver.RowsAffected(0), nil
}

// QueryContext satisfies schema introspection queries during replay.
func (c *captureConn) QueryContext(
	ctx context.Context, query string, _ []sqldriver.NamedValue,
) (sqldriver.Rows, error) {
	err := ctx.Err()
	if err != nil {
		return nil, err
	}
	if isCountQuery(query) {
		return &captureRows{
			columns: []string{"count"},
			rows:    [][]sqldriver.Value{{int64(0)}},
		}, nil
	}
	return &captureRows{columns: []string{}}, nil
}

// Commit finishes a no-op capture transaction.
func (t captureTx) Commit() error {
	return nil
}

// Rollback aborts a no-op capture transaction.
func (t captureTx) Rollback() error {
	return nil
}

// Columns returns the result column names.
func (r *captureRows) Columns() []string {
	return r.columns
}

// Close closes the capture rows iterator.
func (r *captureRows) Close() error {
	return nil
}

// Next yields the next synthetic row or io.EOF when exhausted.
func (r *captureRows) Next(dest []sqldriver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

// normalizeStatement trims query, skips transaction control SQL, and appends
// a trailing semicolon when missing.
func normalizeStatement(query string) string {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return ""
	}
	if isTxControlSQL(trimmed) {
		return ""
	}
	if !strings.HasSuffix(trimmed, ";") {
		return trimmed + ";"
	}
	return trimmed
}

// isTxControlSQL reports whether query is a transaction/savepoint command.
func isTxControlSQL(query string) bool {
	collapsed := strings.Join(strings.Fields(strings.ToLower(query)), " ")
	collapsed = strings.TrimSuffix(collapsed, ";")
	collapsed = strings.TrimSpace(collapsed)

	switch {
	case collapsed == "begin",
		collapsed == "begin transaction",
		collapsed == "commit",
		collapsed == "commit transaction",
		collapsed == "rollback",
		collapsed == "rollback transaction",
		strings.HasPrefix(collapsed, "savepoint "),
		strings.HasPrefix(collapsed, "release savepoint "),
		strings.HasPrefix(collapsed, "release "),
		strings.HasPrefix(collapsed, "rollback to savepoint "),
		strings.HasPrefix(collapsed, "rollback to "):
		return true
	default:
		return false
	}
}

// isCountQuery reports whether query is a SELECT COUNT(*) introspection query.
func isCountQuery(query string) bool {
	collapsed := strings.Join(strings.Fields(strings.ToLower(query)), " ")
	return strings.HasPrefix(collapsed, "select count(")
}
