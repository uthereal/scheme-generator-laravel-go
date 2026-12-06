package capture

import "go.laravel.com/db"

// noopDriver implements db.Driver for offline in-memory schema capture.
type noopDriver struct {
	dialect db.Dialect
}

// noopConn implements database/sql/driver.Connector, Conn, ConnBeginTx,
// ExecerContext, QueryerContext, NamedValueChecker, Tx, and Rows as stateless
// no-ops for offline schema capture.
type noopConn struct{}
