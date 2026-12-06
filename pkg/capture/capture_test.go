package capture_test

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/db"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/capture"
)

func TestCapture(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		migrations []db.Migration
		wantNames  []string
	}{
		{
			name:       "empty migrations",
			migrations: nil,
			wantNames:  []string{},
		},
		{
			name:       "sorts migrations and captures DDL",
			migrations: unorderedMigrations(t),
			wantNames: []string{
				"2026_11_10_120000_create_users_table",
				"2026_11_10_120100_create_posts_table",
			},
		},
	}

	noop := func(context.Context) error { return nil }
	errTests := []struct {
		name       string
		migrations []db.Migration
		wantErr    error
	}{
		{
			name:       "empty migration name",
			migrations: []db.Migration{{Name: "", Run: noop}},
			wantErr:    capture.ErrEmptyMigrationName,
		},
		{
			name:       "nil migration run",
			migrations: []db.Migration{{Name: "001_bad", Run: nil}},
			wantErr:    capture.ErrNilMigrationRun,
		},
		{
			name: "duplicate migration name",
			migrations: []db.Migration{
				{Name: "001_dup", Run: noop},
				{Name: "001_dup", Run: noop},
			},
			wantErr: capture.ErrDuplicateMigration,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), testCtxTimeout,
			)
			defer cancel()

			captured, err := capture.Capture(ctxTimeout, tt.migrations)
			require.NoError(t, err)
			require.Len(t, captured, len(tt.wantNames))
			for i, want := range tt.wantNames {
				assert.Equal(t, want, captured[i].Name)
				assert.NotEmpty(t, captured[i].Statements)
				for _, stmt := range captured[i].Statements {
					assert.True(t, len(stmt) > 0 && stmt[len(stmt)-1] == ';')
				}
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

			_, err := capture.Capture(ctxTimeout, tt.migrations)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestToMapFS(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
	}{
		{name: "builds numbered sql mapfs"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), testCtxTimeout,
			)
			defer cancel()

			captured, err := capture.Capture(ctxTimeout, unorderedMigrations(t))
			require.NoError(t, err)

			fSys := capture.ToMapFS(captured)
			entries, err := fs.ReadDir(fSys, ".")
			require.NoError(t, err)
			require.Len(t, entries, 2)
			assert.Equal(
				t, "0001_2026_11_10_120000_create_users_table.sql",
				entries[0].Name(),
			)
			assert.Equal(
				t, "0002_2026_11_10_120100_create_posts_table.sql",
				entries[1].Name(),
			)
		})
	}
}

func TestWriteSQLFiles(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
	}{
		{name: "writes numbered sql files to disk"},
	}

	errTests := []struct {
		name    string
		dir     string
		wantErr error
	}{
		{
			name:    "empty output directory",
			dir:     "",
			wantErr: capture.ErrEmptyOutputDir,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), testCtxTimeout,
			)
			defer cancel()

			captured, err := capture.Capture(ctxTimeout, unorderedMigrations(t))
			require.NoError(t, err)

			outDir := filepath.Join(t.TempDir(), "sql")
			paths, err := capture.WriteSQLFiles(outDir, captured)
			require.NoError(t, err)
			require.Len(t, paths, 2)

			raw, err := os.ReadFile(paths[0])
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
			require.NoError(t, ctxTimeout.Err())

			_, err := capture.WriteSQLFiles(tt.dir, nil)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
