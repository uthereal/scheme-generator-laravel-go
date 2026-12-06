package generate_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/config"

	"github.com/uthereal/scheme-generator-laravel-go/internal/codegen"
	"github.com/uthereal/scheme-generator-laravel-go/pkg/console/cmd/generate"
)

func TestNewCommand(t *testing.T) {
	t.Parallel()

	errRun := errors.New("migration boom")

	tests := []struct {
		name             string
		opts             generate.Options
		args             []string
		overrideBaseFlag bool
		wantOutRel       string
		wantPackage      string
		wantModel        string
	}{
		{
			name:        "generates models into default directory",
			opts:        generate.Options{Migrations: sampleMigrations(t)},
			wantOutRel:  "models",
			wantPackage: "models",
			wantModel:   "PublicPost",
		},
		{
			name: "respects custom --out and --package flags",
			opts: generate.Options{Migrations: sampleMigrations(t)},
			args: []string{
				"--out=internal/dbmodels",
				"--package=dbmodels",
			},
			wantOutRel:  "internal/dbmodels",
			wantPackage: "dbmodels",
			wantModel:   "PublicPost",
		},
		{
			name: "respects Options defaults and --base-path override",
			opts: generate.Options{
				Migrations:  sampleMigrations(t),
				OutputDir:   "app/models",
				PackageName: "appmodels",
			},
			overrideBaseFlag: true,
			wantOutRel:       "app/models",
			wantPackage:      "appmodels",
			wantModel:        "PublicPost",
		},
		{
			name:        "succeeds with zero migrations",
			opts:        generate.Options{},
			wantOutRel:  "models",
			wantPackage: "models",
		},
	}

	errTests := []struct {
		name    string
		dbCfg   config.Database
		opts    generate.Options
		args    []string
		wantErr error
	}{
		{
			name:    "empty --out returns ErrEmptyOutputDir",
			dbCfg:   postgresDBConfig(),
			args:    []string{"--out="},
			wantErr: generate.ErrEmptyOutputDir,
		},
		{
			name:    "parent traversal --out returns ErrInvalidOutputDir",
			dbCfg:   postgresDBConfig(),
			args:    []string{"--out=../escape"},
			wantErr: generate.ErrInvalidOutputDir,
		},
		{
			name:    "absolute --out returns ErrInvalidOutputDir",
			dbCfg:   postgresDBConfig(),
			args:    []string{"--out=/tmp/models"},
			wantErr: generate.ErrInvalidOutputDir,
		},
		{
			name:    "empty --package returns ErrEmptyPackageName",
			dbCfg:   postgresDBConfig(),
			args:    []string{"--package="},
			wantErr: generate.ErrEmptyPackageName,
		},
		{
			name:    "missing DATABASE_URL returns ErrMissingDatabaseURL",
			dbCfg:   config.Database{},
			wantErr: codegen.ErrMissingDatabaseURL,
		},
		{
			name: "mysql DATABASE_URL returns ErrUnsupportedDialect",
			dbCfg: config.Database{
				Connection: config.Connection{
					URL: "mysql://root@127.0.0.1/laravel",
				},
			},
			wantErr: codegen.ErrUnsupportedDialect,
		},
		{
			name:    "codegen error propagates failing migration",
			dbCfg:   postgresDBConfig(),
			opts:    generate.Options{Migrations: failingMigrations(t, errRun)},
			wantErr: errRun,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctxTimeout, cancelTimeout := context.WithTimeout(
				context.Background(), testCtxTimeout,
			)
			defer cancelTimeout()

			baseDir := t.TempDir()
			targetBase := baseDir
			args := slices.Clone(tt.args)
			if tt.overrideBaseFlag {
				targetBase = t.TempDir()
				args = append(args, "--base-path="+targetBase)
			}

			cmd := generate.NewCommand(baseDir, postgresDBConfig(), tt.opts)
			assert.Equal(t, "scheme:generate", cmd.Name())
			assert.Equal(
				t, "Generate Scheme Go models from Laravel migrations",
				cmd.Description(),
			)

			stdout, err := runGenerate(t, ctxTimeout, cmd, args...)
			require.NoError(t, err)
			assert.Contains(t, stdout, "Generated Scheme models in")

			if tt.wantModel == "" {
				return
			}
			outDir := filepath.Join(targetBase, tt.wantOutRel)
			modelsRaw, err := os.ReadFile(filepath.Join(outDir, "models.go"))
			require.NoError(t, err)
			assert.Contains(t, string(modelsRaw), "package "+tt.wantPackage)
			assert.Contains(t, string(modelsRaw), tt.wantModel)
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctxTimeout, cancelTimeout := context.WithTimeout(
				context.Background(), testCtxTimeout,
			)
			defer cancelTimeout()

			cmd := generate.NewCommand(t.TempDir(), tt.dbCfg, tt.opts)
			_, err := runGenerate(t, ctxTimeout, cmd, tt.args...)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
