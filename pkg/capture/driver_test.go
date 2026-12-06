package capture_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/db"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/capture"
)

func TestNewDriver(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		statements []string
		want       []string
	}{
		{
			name: "appends semicolons and drops tx control sql",
			statements: []string{
				"BEGIN",
				"CREATE TABLE users (id bigserial primary key)",
				"SAVEPOINT sp_1",
				"CREATE INDEX users_idx ON users (id);",
				"RELEASE SAVEPOINT sp_1;",
				"ROLLBACK TO SAVEPOINT sp_1",
				"COMMIT",
			},
			want: []string{
				"CREATE TABLE users (id bigserial primary key);",
				"CREATE INDEX users_idx ON users (id);",
			},
		},
	}

	errTests := []struct {
		name string
		run  func(ctx context.Context, conn *db.DB) error
	}{
		{
			name: "PrepareContext returns unsupported error",
			run: func(ctx context.Context, conn *db.DB) error {
				_, err := conn.PrepareContext(ctx, "SELECT 1")
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), testCtxTimeout,
			)
			defer cancel()

			drv := capture.NewDriver()
			assert.Equal(t, []string{"scheme-capture"}, drv.Schemes())

			conn, err := db.Open(db.Config{URL: "scheme-capture://memory"}, drv)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			for _, stmt := range tt.statements {
				_, execErr := conn.ExecContext(ctxTimeout, stmt)
				require.NoError(t, execErr)
			}
			assert.Equal(t, tt.want, drv.Statements())

			count, err := conn.SelectOne[int64](
				ctxTimeout, "select count(*) from information_schema.tables",
			)
			require.NoError(t, err)
			assert.Equal(t, int64(0), count)

			rows, err := conn.Select[string](
				ctxTimeout, "select tablename from pg_catalog.pg_tables",
			)
			require.NoError(t, err)
			assert.Empty(t, rows)

			drv.Reset()
			assert.Empty(t, drv.Statements())
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), testCtxTimeout,
			)
			defer cancel()

			drv := capture.NewDriver()
			conn, err := db.Open(db.Config{URL: "scheme-capture://memory"}, drv)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			err = tt.run(ctxTimeout, conn)
			require.Error(t, err)
			assert.ErrorIs(t, err, capture.ErrUnsupportedOperation)
		})
	}
}
