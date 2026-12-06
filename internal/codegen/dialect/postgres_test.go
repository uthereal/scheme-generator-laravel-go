package dialect_test

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/db"

	"github.com/uthereal/scheme-generator-laravel-go/internal/codegen/dialect"
)

func TestNewPostgres(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		sql       string
		wantModel string
	}{
		{
			name: "generates postgres Scheme model from SQL fs",
			sql: "CREATE TABLE users (" +
				"id bigserial PRIMARY KEY, email text NOT NULL);\n",
			wantModel: "PublicUser",
		},
	}

	errTests := []struct {
		name        string
		packageName string
	}{
		{
			name:        "empty package name returns generator error",
			packageName: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gen := dialect.NewPostgres()
			assert.Equal(t, db.Postgres, gen.Dialect())

			fsys := fstest.MapFS{
				"0001_schema.sql": &fstest.MapFile{Data: []byte(tt.sql)},
			}
			outDir := filepath.Join(t.TempDir(), "models")
			err := gen.Generate(fsys, "models", outDir)
			require.NoError(t, err)

			raw, err := os.ReadFile(filepath.Join(outDir, "models.go"))
			require.NoError(t, err)
			assert.Contains(t, string(raw), tt.wantModel)
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gen := dialect.NewPostgres()
			fsys := fstest.MapFS{}
			err := gen.Generate(fsys, tt.packageName, t.TempDir())
			require.Error(t, err)
		})
	}
}
