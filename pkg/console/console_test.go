package console_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/config"
	"go.laravel.com/db"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/console"
)

func TestCommands(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		basePath        string
		cfg             console.Config
		wantGenDefaults map[string]string
	}{
		{
			name:     "zero config uses default flags",
			basePath: "/app",
			cfg:      console.Config{},
			wantGenDefaults: map[string]string{
				"base-path": "/app",
				"out":       "models",
				"package":   "models",
			},
		},
		{
			name:     "forwards configured defaults and basePath",
			basePath: "/srv/laravel",
			cfg: console.Config{
				Migrations:  []db.Migration{{Name: "001_init"}},
				OutputDir:   "internal/models",
				PackageName: "dbmodels",
			},
			wantGenDefaults: map[string]string{
				"base-path": "/srv/laravel",
				"out":       "internal/models",
				"package":   "dbmodels",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dbCfg := config.Database{
				Connection: config.Connection{
					URL: "postgres://postgres@127.0.0.1/laravel",
				},
			}
			cmds := console.Commands(tt.basePath, dbCfg, tt.cfg)
			require.Len(t, cmds, 1)
			require.NotNil(t, cmds[0])
			assert.Equal(t, "scheme:generate", cmds[0].Name())
			assert.NotEmpty(t, cmds[0].Description())
			assert.Equal(t, tt.wantGenDefaults, flagDefaults(t, cmds[0]))
		})
	}
}
