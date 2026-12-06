package codegen_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/db"
)

// testCtxTimeout bounds codegen unit tests.
const testCtxTimeout = 30 * time.Second

// sampleMigrations returns Laravel migrations creating users and posts tables.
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
						table.Timestamps()
					},
				)
			},
		},
		{
			Name: "2026_11_10_120100_create_posts_table",
			Run: func(ctx context.Context) error {
				return db.From(ctx).Schema().Create(
					ctx, "posts", func(table *db.Blueprint) {
						table.ID()
						table.ForeignID("user_id").Constrained()
						table.String("title")
						table.Timestamps()
					},
				)
			},
		},
	}
}

// failingMigrations returns a migration slice whose Run function returns
// errRun.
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
