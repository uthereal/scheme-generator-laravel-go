// Package adapter bridges *go.laravel.com/db.DB to scheme-runtime-psql-go's
// contract.DB so Scheme queries join active Laravel transactions, respect read
// replicas, and emit Laravel query logs and OpenTelemetry traces.
package adapter

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"go.laravel.com/db"
)

// adapterDB adapts a *db.DB connection or transaction to contract.DB.
type adapterDB struct {
	conn *db.DB
}

// From returns a contract.DB backed by ctx's active Laravel *db.DB.
func From(ctx context.Context) contract.DB {
	return Wrap(db.From(ctx))
}

// Wrap returns a contract.DB backed by conn.
func Wrap(conn *db.DB) contract.DB {
	return &adapterDB{conn: conn}
}

// Exec executes a SQL statement via Laravel's *db.DB and returns a command tag.
func (a *adapterDB) Exec(
	ctxExec context.Context, sql string, arguments ...any,
) (pgconn.CommandTag, error) {
	if a.conn == nil {
		return pgconn.CommandTag{}, ErrNilDB
	}

	res, err := a.conn.ExecContext(ctxExec, sql, arguments...)
	if err != nil {
		return pgconn.CommandTag{}, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		// Drivers or queries without RowsAffected support still succeeded, so
		// return an empty CommandTag rather than failing a valid statement.
		return pgconn.CommandTag{}, nil
	}

	return buildCommandTag(sql, rowsAffected), nil
}

// Query executes a SQL query via Laravel's *db.DB and returns pgx.Rows.
func (a *adapterDB) Query(
	ctxQuery context.Context, sql string, arguments ...any,
) (pgx.Rows, error) {
	if a.conn == nil {
		return nil, ErrNilDB
	}

	sqlRows, err := a.conn.QueryContext(ctxQuery, sql, arguments...)
	if err != nil {
		return nil, err
	}

	return newPGXRows(sqlRows), nil
}

// QueryRow executes a SQL query expected to return at most one row.
func (a *adapterDB) QueryRow(
	ctxQueryRow context.Context, sql string, arguments ...any,
) pgx.Row {
	if a.conn == nil {
		return &pgxRow{err: ErrNilDB}
	}

	sqlRows, err := a.conn.QueryContext(ctxQueryRow, sql, arguments...)
	if err != nil {
		return &pgxRow{err: err}
	}

	return &pgxRow{rows: newPGXRows(sqlRows)}
}

// Begin starts a transaction or savepoint on the underlying Laravel *db.DB.
func (a *adapterDB) Begin(ctxBegin context.Context) (pgx.Tx, error) {
	if a.conn == nil {
		return nil, ErrNilDB
	}

	txConn, err := a.conn.Begin(ctxBegin)
	if err != nil {
		return nil, err
	}

	return &pgxTx{conn: txConn}, nil
}

// buildCommandTag synthesizes a pgconn.CommandTag preserving verb and count.
func buildCommandTag(query string, rowsAffected int64) pgconn.CommandTag {
	fields := strings.Fields(strings.TrimSpace(query))
	if len(fields) == 0 {
		return pgconn.NewCommandTag(fmt.Sprintf("EXEC %d", rowsAffected))
	}

	verb := strings.ToUpper(fields[0])
	switch verb {
	case "INSERT":
		return pgconn.NewCommandTag(fmt.Sprintf("INSERT 0 %d", rowsAffected))
	case "UPDATE", "DELETE", "SELECT":
		return pgconn.NewCommandTag(fmt.Sprintf("%s %d", verb, rowsAffected))
	default:
		return pgconn.NewCommandTag(fmt.Sprintf("EXEC %d", rowsAffected))
	}
}
