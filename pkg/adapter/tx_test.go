package adapter_test

import (
	"context"
	sqldriver "database/sql/driver"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/db"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/adapter"
)

func TestPGXTx_Begin(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
	}{
		{name: "starts nested savepoint transaction"},
	}

	errTests := []struct {
		name string
	}{
		{name: "canceled context returns error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{columns: []string{"id"}},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			tx, err := adapter.Wrap(conn).Begin(ctxTimeout)
			require.NoError(t, err)
			defer func() { _ = tx.Rollback(ctxTimeout) }()

			child, err := tx.Begin(ctxTimeout)
			require.NoError(t, err)
			assert.NoError(t, child.Commit(ctxTimeout))
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{columns: []string{"id"}},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			tx, err := adapter.Wrap(conn).Begin(ctxTimeout)
			require.NoError(t, err)
			defer func() { _ = tx.Rollback(ctxTimeout) }()

			ctxCanceled, cancelNow := context.WithCancel(ctxTimeout)
			cancelNow()
			_, err = tx.Begin(ctxCanceled)
			require.Error(t, err)
		})
	}
}

func TestPGXTx_Commit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
	}{
		{name: "commits active transaction"},
	}

	errTests := []struct {
		name string
	}{
		{name: "second commit returns error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{columns: []string{"id"}},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			tx, err := adapter.Wrap(conn).Begin(ctxTimeout)
			require.NoError(t, err)
			assert.NoError(t, tx.Commit(ctxTimeout))
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{columns: []string{"id"}},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			tx, err := adapter.Wrap(conn).Begin(ctxTimeout)
			require.NoError(t, err)
			require.NoError(t, tx.Commit(ctxTimeout))
			require.Error(t, tx.Commit(ctxTimeout))
		})
	}
}

func TestPGXTx_Rollback(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		commitFirst bool
	}{
		{name: "rolls back active transaction"},
		{name: "rollback after commit is idempotent", commitFirst: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{columns: []string{"id"}},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			tx, err := adapter.Wrap(conn).Begin(ctxTimeout)
			require.NoError(t, err)
			if tt.commitFirst {
				require.NoError(t, tx.Commit(ctxTimeout))
			}
			assert.NoError(t, tx.Rollback(ctxTimeout))
		})
	}
}

func TestPGXTx_Exec(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		sql     string
		wantTag string
	}{
		{
			name:    "executes statement inside tx",
			sql:     "UPDATE users SET name = $1",
			wantTag: "UPDATE 1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{columns: []string{"id"}},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			tx, err := adapter.Wrap(conn).Begin(ctxTimeout)
			require.NoError(t, err)
			defer func() { _ = tx.Rollback(ctxTimeout) }()

			tag, err := tx.Exec(ctxTimeout, tt.sql, "alice")
			require.NoError(t, err)
			assert.Equal(t, tt.wantTag, tag.String())
		})
	}
}

func TestPGXTx_Query(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		want string
	}{
		{name: "queries rows inside tx", want: "ok"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{
					columns: []string{"val"},
					rows:    [][]sqldriver.Value{{tt.want}},
				},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			tx, err := adapter.Wrap(conn).Begin(ctxTimeout)
			require.NoError(t, err)
			defer func() { _ = tx.Rollback(ctxTimeout) }()

			rows, err := tx.Query(ctxTimeout, "SELECT 1")
			require.NoError(t, err)
			defer rows.Close()

			require.True(t, rows.Next())
			var got string
			require.NoError(t, rows.Scan(&got))
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPGXTx_QueryRow(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		want string
	}{
		{name: "queries single row inside tx", want: "beta"},
	}

	errTests := []struct {
		name    string
		wantErr error
	}{
		{name: "empty rows returns pgx.ErrNoRows", wantErr: pgx.ErrNoRows},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{
					columns: []string{"val"},
					rows:    [][]sqldriver.Value{{tt.want}},
				},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			tx, err := adapter.Wrap(conn).Begin(ctxTimeout)
			require.NoError(t, err)
			defer func() { _ = tx.Rollback(ctxTimeout) }()

			var got string
			require.NoError(t, tx.QueryRow(ctxTimeout, "SELECT 1").Scan(&got))
			assert.Equal(t, tt.want, got)
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{columns: []string{"val"}},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			tx, err := adapter.Wrap(conn).Begin(ctxTimeout)
			require.NoError(t, err)
			defer func() { _ = tx.Rollback(ctxTimeout) }()

			var got string
			err = tx.QueryRow(ctxTimeout, "SELECT 1").Scan(&got)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestPGXTx_CopyFrom(t *testing.T) {
	t.Parallel()

	errTests := []struct {
		name    string
		wantErr error
	}{
		{
			name:    "returns ErrUnsupportedTxMethod",
			wantErr: adapter.ErrUnsupportedTxMethod,
		},
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{columns: []string{"id"}},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			tx, err := adapter.Wrap(conn).Begin(ctxTimeout)
			require.NoError(t, err)
			defer func() { _ = tx.Rollback(ctxTimeout) }()

			_, err = tx.CopyFrom(
				ctxTimeout, pgx.Identifier{"users"}, []string{"id"}, nil,
			)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestPGXTx_SendBatch(t *testing.T) {
	t.Parallel()

	errTests := []struct {
		name    string
		exec    bool
		wantErr error
	}{
		{
			name:    "batch Close returns ErrUnsupportedTxMethod",
			exec:    false,
			wantErr: adapter.ErrUnsupportedTxMethod,
		},
		{
			name:    "batch Exec returns ErrUnsupportedTxMethod",
			exec:    true,
			wantErr: adapter.ErrUnsupportedTxMethod,
		},
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{columns: []string{"id"}},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			tx, err := adapter.Wrap(conn).Begin(ctxTimeout)
			require.NoError(t, err)
			defer func() { _ = tx.Rollback(ctxTimeout) }()

			b := &pgx.Batch{}
			b.Queue("SELECT 1")
			br := tx.SendBatch(ctxTimeout, b)
			if tt.exec {
				_, err = br.Exec()
			} else {
				err = br.Close()
			}
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestPGXTx_LargeObjects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
	}{
		{name: "returns zero LargeObjects handle"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{columns: []string{"id"}},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			tx, err := adapter.Wrap(conn).Begin(ctxTimeout)
			require.NoError(t, err)
			defer func() { _ = tx.Rollback(ctxTimeout) }()

			assert.Equal(t, pgx.LargeObjects{}, tx.LargeObjects())
		})
	}
}

func TestPGXTx_Prepare(t *testing.T) {
	t.Parallel()

	errTests := []struct {
		name    string
		wantErr error
	}{
		{
			name:    "returns ErrUnsupportedTxMethod",
			wantErr: adapter.ErrUnsupportedTxMethod,
		},
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{columns: []string{"id"}},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			tx, err := adapter.Wrap(conn).Begin(ctxTimeout)
			require.NoError(t, err)
			defer func() { _ = tx.Rollback(ctxTimeout) }()

			_, err = tx.Prepare(ctxTimeout, "stmt", "SELECT 1")
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestPGXTx_Conn(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
	}{
		{name: "returns nil pgx.Conn"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{columns: []string{"id"}},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			tx, err := adapter.Wrap(conn).Begin(ctxTimeout)
			require.NoError(t, err)
			defer func() { _ = tx.Rollback(ctxTimeout) }()

			assert.Nil(t, tx.Conn())
		})
	}
}
