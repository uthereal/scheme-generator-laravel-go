package sql_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/console/cmd/sql"
)

func TestSQLCommand_Run(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		opts      sql.Options
		args      []string
		wantRel   string
		wantCount int
	}{
		{
			name:      "writes sql files to default directory",
			opts:      sql.Options{Migrations: sampleMigrations(t)},
			wantRel:   filepath.Join("database", "sql"),
			wantCount: 1,
		},
		{
			name:      "respects --out override",
			opts:      sql.Options{Migrations: sampleMigrations(t)},
			args:      []string{"--out=schema/ddl"},
			wantRel:   filepath.Join("schema", "ddl"),
			wantCount: 1,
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
			wantErr: sql.ErrEmptyOutputDir,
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
			cmd := sql.NewCommand(baseDir, tt.opts)
			assert.Equal(t, "scheme:sql", cmd.Name())
			assert.NotEmpty(t, cmd.Description())

			err := runSQL(t, ctxTimeout, baseDir, tt.opts, tt.args...)
			require.NoError(t, err)

			targetDir := filepath.Join(baseDir, tt.wantRel)
			entries, err := os.ReadDir(targetDir)
			require.NoError(t, err)
			require.Len(t, entries, tt.wantCount)

			raw, err := os.ReadFile(filepath.Join(targetDir, entries[0].Name()))
			require.NoError(t, err)
			assert.Contains(t, string(raw), "create table")
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), testCtxTimeout,
			)
			defer cancel()

			err := runSQL(t, ctxTimeout, t.TempDir(), sql.Options{}, tt.args...)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
