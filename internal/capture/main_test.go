package capture_test

import (
	"context"
	"time"

	"go.laravel.com/db"
)

// testCtxTimeout bounds all context-accepting tests in package capture_test.
const testCtxTimeout = 10 * time.Second

// usersMigration creates a users table with a unique email column.
func usersMigration() db.Migration {
	return db.Migration{
		Name: "2026_11_10_120000_create_users_table",
		Run: func(ctx context.Context) error {
			return db.From(ctx).Schema().Create(
				ctx, "users", func(t *db.Blueprint) {
					t.ID()
					t.String("email").Unique()
				},
			)
		},
	}
}

// postsMigration creates a posts table.
func postsMigration() db.Migration {
	return db.Migration{
		Name: "2026_11_10_120100_create_posts_table",
		Run: func(ctx context.Context) error {
			return db.From(ctx).Schema().Create(
				ctx, "posts", func(t *db.Blueprint) {
					t.ID()
					t.String("title")
				},
			)
		},
	}
}
