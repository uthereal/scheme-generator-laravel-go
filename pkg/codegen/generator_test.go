package codegen_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/db"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/codegen"
)

func TestGenerate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		migrations       []db.Migration
		withSQLDir       bool
		preseedStaleFile bool
		wantWroteLaravel bool
		wantModelType    string
	}{
		{
			name:             "generates models and laravel_query.go",
			migrations:       sampleMigrations(t),
			withSQLDir:       true,
			wantWroteLaravel: true,
			wantModelType:    "type PublicPost struct",
		},
		{
			name:             "omits laravel_query.go when zero models exist",
			migrations:       nil,
			preseedStaleFile: true,
			wantWroteLaravel: false,
		},
	}

	errTests := []struct {
		name    string
		opts    codegen.Options
		wantErr error
	}{
		{
			name:    "empty output dir",
			opts:    codegen.Options{PackageName: "models"},
			wantErr: codegen.ErrEmptyOutputDir,
		},
		{
			name:    "empty package name",
			opts:    codegen.Options{OutputDir: t.TempDir()},
			wantErr: codegen.ErrEmptyPackageName,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), testCtxTimeout,
			)
			defer cancel()

			baseDir := t.TempDir()
			outDir := filepath.Join(baseDir, "models")
			if tt.preseedStaleFile {
				require.NoError(t, os.MkdirAll(outDir, 0o755))
				stalePath := filepath.Join(outDir, "laravel_query.go")
				writeErr := os.WriteFile(
					stalePath, []byte("package models\n"), 0o644,
				)
				require.NoError(t, writeErr)
			}

			sqlDir := ""
			if tt.withSQLDir {
				sqlDir = filepath.Join(baseDir, "sql")
			}

			res, err := codegen.Generate(ctxTimeout, codegen.Options{
				Migrations:  tt.migrations,
				PackageName: "models",
				OutputDir:   outDir,
				SQLDir:      sqlDir,
			})
			require.NoError(t, err)
			assert.Equal(t, tt.wantWroteLaravel, res.WroteLaravelQuery)

			laravelPath := filepath.Join(outDir, "laravel_query.go")
			if !tt.wantWroteLaravel {
				_, statErr := os.Stat(laravelPath)
				assert.ErrorIs(t, statErr, os.ErrNotExist)
				return
			}

			assert.FileExists(t, laravelPath)
			imports := parsedImports(t, laravelPath)
			assert.ElementsMatch(t, []string{
				"context",
				"go.laravel.com/db",
				"github.com/uthereal/scheme-generator-laravel-go/pkg/adapter",
				"github.com/uthereal/scheme-runtime-psql-go/pkg/orm",
			}, imports)

			modelsRaw, err := os.ReadFile(filepath.Join(outDir, "models.go"))
			require.NoError(t, err)
			modelsText := string(modelsRaw)
			assert.Contains(t, modelsText, tt.wantModelType)
			assert.NotContains(t, modelsText, "`json:")
			assert.NotContains(t, modelsText, "`db:")
			assert.NotContains(t, modelsText, "`model:")

			if tt.withSQLDir {
				entries, readErr := os.ReadDir(sqlDir)
				require.NoError(t, readErr)
				assert.Len(t, entries, len(tt.migrations))
			}
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), testCtxTimeout,
			)
			defer cancel()

			_, err := codegen.Generate(ctxTimeout, tt.opts)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
