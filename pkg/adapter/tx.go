package adapter

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.laravel.com/db"
)

// pgxTx adapts a transactional *db.DB (or savepoint) to pgx.Tx.
type pgxTx struct {
	conn *db.DB
}

// Begin starts a nested savepoint on the active Laravel transaction.
func (t *pgxTx) Begin(ctx context.Context) (pgx.Tx, error) {
	if t.conn == nil {
		return nil, ErrNilDB
	}

	child, err := t.conn.Begin(ctx)
	if err != nil {
		return nil, err
	}

	return &pgxTx{conn: child}, nil
}

// Commit commits the transaction or releases the savepoint.
func (t *pgxTx) Commit(ctx context.Context) error {
	if t.conn == nil {
		return ErrNilDB
	}

	return t.conn.Commit(ctx)
}

// Rollback rolls back the transaction or rolls back to the savepoint.
func (t *pgxTx) Rollback(ctx context.Context) error {
	if t.conn == nil {
		return ErrNilDB
	}

	return t.conn.Rollback(ctx)
}

// CopyFrom is unsupported because *db.DB wraps database/sql connections.
func (t *pgxTx) CopyFrom(
	_ context.Context, _ pgx.Identifier, _ []string, _ pgx.CopyFromSource,
) (int64, error) {
	return 0, ErrUnsupportedTxMethod
}

// SendBatch returns failed batch results because *db.DB has no batch protocol.
func (t *pgxTx) SendBatch(_ context.Context, b *pgx.Batch) pgx.BatchResults {
	if b == nil {
		b = &pgx.Batch{}
	}
	return pgx.FailedBatchResults(b, ErrUnsupportedTxMethod)
}

// LargeObjects returns an empty LargeObjects handle.
func (t *pgxTx) LargeObjects() pgx.LargeObjects {
	return pgx.LargeObjects{}
}

// Prepare is unsupported on the *db.DB pgx.Tx adapter.
func (t *pgxTx) Prepare(
	_ context.Context, _ string, _ string,
) (*pgconn.StatementDescription, error) {
	return nil, ErrUnsupportedTxMethod
}

// Exec executes a statement inside the active Laravel transaction.
func (t *pgxTx) Exec(
	ctx context.Context, sql string, arguments ...any,
) (pgconn.CommandTag, error) {
	return (&adapterDB{conn: t.conn}).Exec(ctx, sql, arguments...)
}

// Query executes a query inside the active Laravel transaction.
func (t *pgxTx) Query(
	ctx context.Context, sql string, args ...any,
) (pgx.Rows, error) {
	return (&adapterDB{conn: t.conn}).Query(ctx, sql, args...)
}

// QueryRow executes a single-row query inside the active Laravel transaction.
func (t *pgxTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return (&adapterDB{conn: t.conn}).QueryRow(ctx, sql, args...)
}

// Conn returns nil because *db.DB does not expose a raw *pgx.Conn.
func (t *pgxTx) Conn() *pgx.Conn {
	return nil
}
