package generate_test

import (
	"bytes"
	"context"
	"flag"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"
)

// flagRegistrar is implemented by Laravel console commands that register flags.
type flagRegistrar interface {
	// Flags registers command-line flags onto flags.
	Flags(flags *flag.FlagSet)
}

// testCtxTimeout bounds scheme:generate command tests.
const testCtxTimeout = 30 * time.Second

// runGenerate parses args against cmd, runs it, and returns captured output.
func runGenerate(
	t *testing.T, ctx context.Context, cmd laravel.Command, args ...string,
) (string, error) {
	t.Helper()

	fs := flag.NewFlagSet(cmd.Name(), flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	flagged, ok := cmd.(flagRegistrar)
	require.True(t, ok)
	flagged.Flags(fs)

	err := fs.Parse(args)
	require.NoError(t, err)

	var out bytes.Buffer
	con := console.New(nil, &out, &out)
	err = cmd.Run(ctx, con)
	return out.String(), err
}

// postgresDBConfig returns a Laravel config.Database configured for Postgres.
func postgresDBConfig() config.Database {
	return config.Database{
		Connection: config.Connection{
			URL: "postgres://postgres@127.0.0.1/laravel",
		},
	}
}

// sampleMigrations returns a migration creating a single posts table.
func sampleMigrations(t *testing.T) []db.Migration {
	t.Helper()

	return []db.Migration{
		{
			Name: "2026_11_10_120000_create_posts_table",
			Run: func(ctx context.Context) error {
				return db.From(ctx).Schema().Create(
					ctx, "posts", func(table *db.Blueprint) {
						table.ID()
						table.String("title")
						table.Timestamps()
					},
				)
			},
		},
	}
}

// failingMigrations returns a migration whose Run function returns errRun.
func failingMigrations(t *testing.T, errRun error) []db.Migration {
	t.Helper()

	return []db.Migration{
		{
			Name: "2026_11_10_120000_fail",
			Run: func(_ context.Context) error {
				return errRun
			},
		},
	}
}
