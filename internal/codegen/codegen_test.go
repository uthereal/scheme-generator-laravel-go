package codegen_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/db"

	"github.com/uthereal/scheme-generator-laravel-go/internal/codegen"
)

func TestGenerate(t *testing.T) {
	t.Parallel()

	errRun := errors.New("migration run boom")

	tests := []struct {
		name           string
		dialect        db.Dialect
		withMigrations bool
		wantModels     []string
	}{
		{
			name:           "postgres generates Scheme models from migrations",
			dialect:        db.Postgres,
			withMigrations: true,
			wantModels:     []string{"PublicPost", "PublicUser"},
		},
		{
			name:           "postgres succeeds with zero migrations",
			dialect:        db.Postgres,
			withMigrations: false,
		},
	}

	errTests := []struct {
		name            string
		setup           func(t *testing.T) codegen.Options
		wantErr         error
		wantErrContains string
	}{
		{
			name: "empty output dir returns ErrEmptyOutputDir",
			setup: func(_ *testing.T) codegen.Options {
				return codegen.Options{
					Dialect:     db.Postgres,
					PackageName: "models",
				}
			},
			wantErr: codegen.ErrEmptyOutputDir,
		},
		{
			name: "empty package name returns ErrEmptyPackageName",
			setup: func(t *testing.T) codegen.Options {
				t.Helper()
				return codegen.Options{
					Dialect:   db.Postgres,
					OutputDir: t.TempDir(),
				}
			},
			wantErr: codegen.ErrEmptyPackageName,
		},
		{
			name: "zero dialect returns ErrUnsupportedDialect",
			setup: func(t *testing.T) codegen.Options {
				t.Helper()
				return codegen.Options{
					OutputDir:   t.TempDir(),
					PackageName: "models",
				}
			},
			wantErr: codegen.ErrUnsupportedDialect,
		},
		{
			name: "unregistered mysql dialect returns ErrUnsupportedDialect",
			setup: func(t *testing.T) codegen.Options {
				t.Helper()
				return codegen.Options{
					Dialect:     db.MySQL,
					OutputDir:   t.TempDir(),
					PackageName: "models",
				}
			},
			wantErr: codegen.ErrUnsupportedDialect,
		},
		{
			name: "failing migration propagates capture error",
			setup: func(t *testing.T) codegen.Options {
				t.Helper()
				return codegen.Options{
					Dialect:     db.Postgres,
					Migrations:  failingMigrations(t, errRun),
					OutputDir:   t.TempDir(),
					PackageName: "models",
				}
			},
			wantErr: errRun,
		},
		{
			name: "output dir blocked by regular file fails scheme generator",
			setup: func(t *testing.T) codegen.Options {
				t.Helper()
				blocker := filepath.Join(t.TempDir(), "blocker")
				err := os.WriteFile(blocker, []byte("x"), 0o644)
				require.NoError(t, err)
				return codegen.Options{
					Dialect:     db.Postgres,
					Migrations:  sampleMigrations(t),
					OutputDir:   filepath.Join(blocker, "models"),
					PackageName: "models",
				}
			},
			wantErrContains: "failed to run scheme generator",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctxTimeout, cancelTimeout := context.WithTimeout(
				context.Background(), testCtxTimeout,
			)
			defer cancelTimeout()

			var migrations []db.Migration
			if tt.withMigrations {
				migrations = sampleMigrations(t)
			}

			outDir := filepath.Join(t.TempDir(), "models")
			err := codegen.Generate(ctxTimeout, codegen.Options{
				Dialect:     tt.dialect,
				Migrations:  migrations,
				PackageName: "models",
				OutputDir:   outDir,
			})
			require.NoError(t, err)

			if len(tt.wantModels) == 0 {
				return
			}
			modelsRaw, err := os.ReadFile(filepath.Join(outDir, "models.go"))
			require.NoError(t, err)
			for _, model := range tt.wantModels {
				assert.Contains(t, string(modelsRaw), model)
			}
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctxTimeout, cancelTimeout := context.WithTimeout(
				context.Background(), testCtxTimeout,
			)
			defer cancelTimeout()

			err := codegen.Generate(ctxTimeout, tt.setup(t))
			require.Error(t, err)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			}
			if tt.wantErrContains != "" {
				assert.ErrorContains(t, err, tt.wantErrContains)
			}
		})
	}
}
