package capture

import (
	"context"
	"database/sql/driver"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/db"
)

func TestNoopDriver_Open(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		dialect db.Dialect
	}{
		{name: "postgres", dialect: db.Postgres},
		{name: "mysql", dialect: db.MySQL},
		{name: "mariadb", dialect: db.MariaDB},
		{name: "sqlite", dialect: db.SQLite},
	}

	errTests := []struct {
		name    string
		dialect db.Dialect
		wantErr error
	}{
		{
			name:    "zero dialect",
			dialect: 0,
			wantErr: ErrUnsupportedDialect,
		},
		{
			name:    "unknown dialect",
			dialect: db.Dialect(99),
			wantErr: ErrUnsupportedDialect,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			drv := &noopDriver{dialect: tt.dialect}
			assert.Equal(t, []string{"scheme-capture"}, drv.Schemes())
			assert.Equal(t, db.OtherFailure, drv.Failure(errors.New("boom")))
			assert.Empty(t, drv.Code(errors.New("boom")))

			pool, gotDialect, err := drv.Open(db.Config{})
			require.NoError(t, err)
			require.NotNil(t, pool)
			defer func() { _ = pool.Close() }()

			assert.Equal(t, tt.dialect, gotDialect)
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			drv := &noopDriver{dialect: tt.dialect}
			pool, gotDialect, err := drv.Open(db.Config{})
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Nil(t, pool)
			assert.Zero(t, gotDialect)
		})
	}
}

func TestNoopConn(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
	}{
		{name: "exec query and tx methods act as no-ops"},
	}

	errTests := []struct {
		name    string
		wantErr error
	}{
		{
			name:    "prepare returns unsupported",
			wantErr: errors.ErrUnsupported,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctxTimeout, cancelTimeout := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancelTimeout()

			nc := noopConn{}
			assert.Nil(t, nc.Driver())

			conn, err := nc.Connect(ctxTimeout)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			tx, err := nc.Begin()
			require.NoError(t, err)
			assert.NoError(t, tx.Commit())

			tx2, err := nc.BeginTx(ctxTimeout, driver.TxOptions{})
			require.NoError(t, err)
			assert.NoError(t, tx2.Rollback())

			assert.NoError(t, nc.CheckNamedValue(&driver.NamedValue{}))

			res, err := nc.ExecContext(
				ctxTimeout, "CREATE TABLE t (id int)", nil,
			)
			require.NoError(t, err)
			affected, err := res.RowsAffected()
			require.NoError(t, err)
			assert.Zero(t, affected)

			rows, err := nc.QueryContext(ctxTimeout, "SELECT 1", nil)
			require.NoError(t, err)
			defer func() { _ = rows.Close() }()

			assert.Nil(t, rows.Columns())
			assert.ErrorIs(t, rows.Next(nil), io.EOF)
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			stmt, err := (noopConn{}).Prepare("SELECT 1")
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Nil(t, stmt)
		})
	}
}
