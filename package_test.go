package scheme_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	scheme "github.com/uthereal/scheme-generator-laravel-go"
	"github.com/uthereal/scheme-generator-laravel-go/pkg/console"
)

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		cfg  console.Config
	}{
		{
			name: "returns non-nil package for configured options",
			cfg: console.Config{
				Migrations:  testMigrations(),
				OutputDir:   "internal/models",
				PackageName: "models",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.NotNil(t, scheme.New(tt.cfg))
		})
	}
}

func TestPackage_Register(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		cfg          console.Config
		cmdLine      string
		wantSnippets []string
	}{
		{
			name: "registers scheme:generate with base path and defaults",
			cfg: console.Config{
				Migrations:  testMigrations(),
				OutputDir:   "internal/models",
				PackageName: "dbmodels",
			},
			cmdLine: "scheme:generate --help",
			wantSnippets: []string{
				"--out",
				"internal/models",
				"dbmodels",
			},
		},
	}

	errTests := []struct {
		name    string
		reg     *laravel.Registrar
		wantErr error
	}{
		{
			name:    "nil registrar returns ErrNilRegistrar",
			reg:     nil,
			wantErr: scheme.ErrNilRegistrar,
		},
		{
			name:    "nil config returns ErrNilConfig",
			reg:     &laravel.Registrar{},
			wantErr: scheme.ErrNilConfig,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			pkg := scheme.New(tt.cfg)
			base := t.TempDir()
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
			assert.Contains(t, res.Stdout, base)
			for _, snippet := range tt.wantSnippets {
				assert.Contains(t, res.Stdout, snippet)
			}
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := scheme.New(console.Config{}).Register(tt.reg)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
