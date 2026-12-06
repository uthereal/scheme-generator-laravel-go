package generate_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/console/cmd/generate"
)

func TestGenerateCommand_Run(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		opts             generate.Options
		args             []string
		wantLaravelQuery bool
		wantModelText    string
	}{
		{
			name: "generates models and laravel_query.go with defaults",
			opts: generate.Options{
				Migrations: sampleMigrations(t),
			},
			wantLaravelQuery: true,
			wantModelText:    "type PublicPost struct",
		},
		{
			name: "respects custom --out --package and --sql-dir",
			opts: generate.Options{
				Migrations: sampleMigrations(t),
			},
			args: []string{
				"--out=internal/dbmodels",
				"--package=dbmodels",
				"--sql-dir=database/sql",
			},
			wantLaravelQuery: true,
			wantModelText:    "type PublicPost struct",
		},
		{
			name:             "omits laravel_query.go when zero migrations",
			opts:             generate.Options{},
			wantLaravelQuery: false,
		},
	}

	errTests := []struct {
		name    string
		args    []string
		wantErr error
	}{
		{
			name:    "empty --out flag",
			args:    []string{"--out="},
			wantErr: generate.ErrEmptyOutputDir,
		},
		{
			name:    "empty --package flag",
			args:    []string{"--package="},
			wantErr: generate.ErrEmptyPackageName,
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
			cmd := generate.NewCommand(baseDir, tt.opts)
			assert.Equal(t, "scheme:generate", cmd.Name())
			assert.NotEmpty(t, cmd.Description())

			err := runGenerate(t, ctxTimeout, baseDir, tt.opts, tt.args...)
			require.NoError(t, err)

			outDir := filepath.Join(baseDir, "models")
			if len(tt.args) > 0 {
				outDir = filepath.Join(baseDir, "internal", "dbmodels")
				sqlDir := filepath.Join(baseDir, "database", "sql")
				entries, readErr := os.ReadDir(sqlDir)
				require.NoError(t, readErr)
				assert.Len(t, entries, 1)
			}

			laravelPath := filepath.Join(outDir, "laravel_query.go")
			if !tt.wantLaravelQuery {
				_, statErr := os.Stat(laravelPath)
				assert.ErrorIs(t, statErr, os.ErrNotExist)
				return
			}

			assert.FileExists(t, laravelPath)
			modelsRaw, readErr := os.ReadFile(
				filepath.Join(outDir, "models.go"),
			)
			require.NoError(t, readErr)
			assert.Contains(t, string(modelsRaw), tt.wantModelText)
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), testCtxTimeout,
			)
			defer cancel()

			err := runGenerate(
				t, ctxTimeout, t.TempDir(), generate.Options{}, tt.args...,
			)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
