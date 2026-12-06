package codegen_test

import (
	"context"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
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

// parsedImports parses goFilePath and returns its unquoted import paths.
func parsedImports(t *testing.T, goFilePath string) []string {
	t.Helper()

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, goFilePath, nil, parser.ImportsOnly)
	require.NoError(t, err)

	imports := make([]string, 0, len(file.Imports))
	for _, imp := range file.Imports {
		unquoted, unqErr := strconv.Unquote(imp.Path.Value)
		require.NoError(t, unqErr)
		imports = append(imports, unquoted)
	}
	return imports
}

// writeSampleQueryFile writes a minimal query.go for DiscoverQueries tests.
func writeSampleQueryFile(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "query.go")
	err := os.WriteFile(path, []byte(content), 0o644)
	require.NoError(t, err)
	return path
}
