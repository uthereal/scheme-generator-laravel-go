package scheme_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	"github.com/uthereal/scheme-generator-laravel-go"
)

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		cfg  scheme.Config
	}{
		{
			name: "zero config",
			cfg:  scheme.Config{},
		},
		{
			name: "configured migrations",
			cfg: scheme.Config{
				Migrations:  testMigrations(t),
				OutputDir:   "models",
				PackageName: "models",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), testCtxTimeout,
			)
			defer cancel()

			assert.NoError(t, ctxTimeout.Err())
			assert.NotNil(t, scheme.New(tt.cfg))
		})
	}
}

func TestPackage_Register(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		cmdLine string
		wantOut string
	}{
		{
			name:    "exposes scheme:generate command",
			cmdLine: "scheme:generate --help",
			wantOut: "--sql-dir",
		},
		{
			name:    "exposes scheme:sql command",
			cmdLine: "scheme:sql --help",
			wantOut: "--out",
		},
	}

	errTests := []struct {
		name    string
		wantErr error
	}{
		{
			name:    "nil registrar returns error",
			wantErr: scheme.ErrNilRegistrar,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), testCtxTimeout,
			)
			defer cancel()
			require.NoError(t, ctxTimeout.Err())

			base := t.TempDir()
			pkg := scheme.New(scheme.Config{
				Migrations: testMigrations(t),
			})

			reg := &laravel.Registrar{}
			require.NoError(t, pkg.Register(reg))
			require.NoError(t, pkg.Register(reg))

			client := laraveltest.New(t, laravel.Options{
				Env: config.NewEnv(map[string]string{
					"APP_ENV":        "testing",
					"APP_KEY":        testAppKey,
					"APP_BASE_PATH":  base,
					"SESSION_DRIVER": "memory",
				}),
				Packages: []laravel.Package{pkg},
			})
			res := client.Command(tt.cmdLine).AssertSuccessful()
			assert.Contains(t, res.Stdout, tt.wantOut)
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), testCtxTimeout,
			)
			defer cancel()
			require.NoError(t, ctxTimeout.Err())

			err := scheme.New(scheme.Config{}).Register(nil)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
