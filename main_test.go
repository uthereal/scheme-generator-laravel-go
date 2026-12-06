package scheme_test

import "go.laravel.com/db"

// testAppKey is a 32-byte zeroed key used by test Laravel applications.
const testAppKey = "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="

// testMigrations returns a sample migration slice for root package tests.
func testMigrations() []db.Migration {
	return []db.Migration{
		{Name: "2026_11_10_120000_create_posts_table"},
	}
}
