package sql_test

import (
	"context"
	"flag"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.laravel.com/console"
	"go.laravel.com/db"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/console/cmd/sql"
)

// testCtxTimeout bounds scheme:sql command tests.
const testCtxTimeout = 10 * time.Second

// runSQL parses args into a fresh scheme:sql command and executes it.
func runSQL(
	t *testing.T, ctx context.Context, basePath string, opts sql.Options,
	args ...string,
) error {
	t.Helper()

	cmd := sql.NewCommand(basePath, opts)
	fs := flag.NewFlagSet(cmd.Name(), flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	flagger, ok := cmd.(interface{ Flags(*flag.FlagSet) })
	require.True(t, ok)
	flagger.Flags(fs)

	err := fs.Parse(args)
	require.NoError(t, err)

	con := console.New(nil, io.Discard, io.Discard)
	return cmd.Run(ctx, con)
}

// sampleMigrations returns test migrations creating a users table.
func sampleMigrations(t *testing.T) []db.Migration {
	t.Helper()

	return []db.Migration{
		{
			Name: "2026_11_10_120000_create_users_table",
			Run: func(ctx context.Context) error {
				return db.From(ctx).Schema().Create(
					ctx, "users", func(table *db.Blueprint) {
						table.ID()
						table.String("email").Unique()
					},
				)
			},
		},
	}
}
