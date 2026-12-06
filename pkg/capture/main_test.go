package capture_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/db"
)

// testCtxTimeout bounds capture package tests.
const testCtxTimeout = 10 * time.Second

// unorderedMigrations returns out-of-order migrations testing sorting, tx
// control filtering, HasTable count(*) checks, and NoTransaction execution.
func unorderedMigrations(t *testing.T) []db.Migration {
	t.Helper()

	return []db.Migration{
		{
			Name:          "2026_11_10_120100_create_posts_table",
			NoTransaction: true,
			Run: func(ctx context.Context) error {
				exists, err := db.From(ctx).Schema().HasTable(ctx, "posts")
				if err != nil {
					return err
				}
				if exists {
					return nil
				}
				return db.From(ctx).Schema().Create(
					ctx, "posts", func(table *db.Blueprint) {
						table.ID()
						table.ForeignID("user_id").Constrained()
						table.String("title")
					},
				)
			},
		},
		{
			Name: "2026_11_10_120000_create_users_table",
			Run: func(ctx context.Context) error {
				err := db.From(ctx).Schema().Create(
					ctx, "users", func(table *db.Blueprint) {
						table.ID()
						table.String("email").Unique()
					},
				)
				if err != nil {
					return err
				}
				_, err = db.Exec(ctx, "SAVEPOINT inner_sp")
				if err != nil {
					return err
				}
				_, err = db.Exec(ctx, "RELEASE SAVEPOINT inner_sp")
				return err
			},
		},
	}
}
