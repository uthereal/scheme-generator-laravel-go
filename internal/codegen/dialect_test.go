package codegen_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/config"
	"go.laravel.com/db"

	"github.com/uthereal/scheme-generator-laravel-go/internal/codegen"
)

func TestResolveDialect(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		cfg  config.Database
		want db.Dialect
	}{
		{
			name: "postgres url scheme",
			cfg: config.Database{
				Connection: config.Connection{
					URL: "postgres://postgres@127.0.0.1/laravel",
				},
			},
			want: db.Postgres,
		},
		{
			name: "postgresql uppercase url scheme",
			cfg: config.Database{
				Connection: config.Connection{
					URL: "POSTGRESQL://postgres@127.0.0.1/laravel",
				},
			},
			want: db.Postgres,
		},
		{
			name: "named default connection from Connections map",
			cfg: config.Database{
				Default: "primary",
				Connections: map[string]config.Connection{
					"primary": {URL: "postgres://app@127.0.0.1/app"},
				},
			},
			want: db.Postgres,
		},
	}

	errTests := []struct {
		name    string
		cfg     config.Database
		wantErr error
	}{
		{
			name:    "empty database url returns ErrMissingDatabaseURL",
			cfg:     config.Database{},
			wantErr: codegen.ErrMissingDatabaseURL,
		},
		{
			name: "empty named connection url returns ErrMissingDatabaseURL",
			cfg: config.Database{
				Default: "primary",
				Connections: map[string]config.Connection{
					"primary": {URL: ""},
				},
			},
			wantErr: codegen.ErrMissingDatabaseURL,
		},
		{
			name: "unknown default connection returns ErrUnknownConnection",
			cfg: config.Database{
				Default: "missing",
				Connections: map[string]config.Connection{
					"primary": {URL: "postgres://app@127.0.0.1/app"},
				},
			},
			wantErr: codegen.ErrUnknownConnection,
		},
		{
			name: "malformed database url returns ErrUnsupportedDialect",
			cfg: config.Database{
				Connection: config.Connection{URL: "://bad-url"},
			},
			wantErr: codegen.ErrUnsupportedDialect,
		},
		{
			name: "mysql url scheme returns ErrUnsupportedDialect",
			cfg: config.Database{
				Connection: config.Connection{
					URL: "mysql://root@127.0.0.1/app",
				},
			},
			wantErr: codegen.ErrUnsupportedDialect,
		},
		{
			name: "sqlite url scheme returns ErrUnsupportedDialect",
			cfg: config.Database{
				Connection: config.Connection{
					URL: "sqlite:storage/database.sqlite",
				},
			},
			wantErr: codegen.ErrUnsupportedDialect,
		},
		{
			name: "unknown url scheme returns ErrUnsupportedDialect",
			cfg: config.Database{
				Connection: config.Connection{URL: "mssql://sa@127.0.0.1/app"},
			},
			wantErr: codegen.ErrUnsupportedDialect,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := codegen.ResolveDialect(tt.cfg)
			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tt.want, *got)
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := codegen.ResolveDialect(tt.cfg)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Nil(t, got)
		})
	}
}
