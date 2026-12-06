package scheme_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/db"
)

// testAppKey is a 32-byte zeroed key used by test Laravel applications.
const testAppKey = "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="

// testCtxTimeout bounds root package unit tests.
const testCtxTimeout = 10 * time.Second

// testMigrations returns a deterministic migration slice for package tests.
func testMigrations(t *testing.T) []db.Migration {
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
