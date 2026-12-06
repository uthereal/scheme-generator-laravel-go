package capture_test

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/db"

	"github.com/uthereal/scheme-generator-laravel-go/internal/capture"
)

func TestRun(t *testing.T) {
	t.Parallel()

	errBoom := errors.New("migration exploded")

	tests := []struct {
		name         string
		dialect      db.Dialect
		migrations   []db.Migration
		wantEmpty    bool
		wantSnippets []string
		wantOrder    [2]string
	}{
		{
			name:    "postgres sorts migrations and captures sql",
			dialect: db.Postgres,
			migrations: []db.Migration{
				postsMigration(),
				usersMigration(),
			},
			wantSnippets: []string{
				`create table "users"`,
				`alter table "users" add constraint "users_email_unique"`,
				`create table "posts"`,
			},
			wantOrder: [2]string{
				`create table "users"`,
				`create table "posts"`,
			},
		},
		{
			name:       "mysql compiles mysql ddl",
			dialect:    db.MySQL,
			migrations: []db.Migration{usersMigration()},
			wantSnippets: []string{
				"create table `users`",
				"alter table `users` add unique `users_email_unique`",
			},
		},
		{
			name:       "empty migrations returns empty fs",
			dialect:    db.Postgres,
			migrations: nil,
			wantEmpty:  true,
		},
	}

	errTests := []struct {
		name       string
		dialect    db.Dialect
		migrations []db.Migration
		cancelCtx  bool
		wantErr    error
	}{
		{
			name:    "zero dialect returns ErrUnsupportedDialect",
			dialect: 0,
			wantErr: capture.ErrUnsupportedDialect,
		},
		{
			name:    "migration run failure propagates error",
			dialect: db.Postgres,
			migrations: []db.Migration{
				{
					Name: "001_fail",
					Run:  func(_ context.Context) error { return errBoom },
				},
			},
			wantErr: errBoom,
		},
		{
			name:       "canceled context fails migration",
			dialect:    db.Postgres,
			migrations: []db.Migration{usersMigration()},
			cancelCtx:  true,
			wantErr:    context.Canceled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctxTimeout, cancelTimeout := context.WithTimeout(
				context.Background(), testCtxTimeout,
			)
			defer cancelTimeout()

			originalFirst := ""
			if len(tt.migrations) > 0 {
				originalFirst = tt.migrations[0].Name
			}

			fsys, err := capture.Run(ctxTimeout, tt.dialect, tt.migrations)
			require.NoError(t, err)
			require.NotNil(t, fsys)

			if len(tt.migrations) > 0 {
				assert.Equal(t, originalFirst, tt.migrations[0].Name)
			}

			entries, err := fs.ReadDir(fsys, ".")
			require.NoError(t, err)
			if tt.wantEmpty {
				assert.Empty(t, entries)
				return
			}

			require.Len(t, entries, 1)
			raw, err := fs.ReadFile(fsys, entries[0].Name())
			require.NoError(t, err)
			sqlText := string(raw)

			for _, snippet := range tt.wantSnippets {
				assert.Contains(t, sqlText, snippet)
			}
			if tt.wantOrder[0] != "" {
				firstIdx := strings.Index(sqlText, tt.wantOrder[0])
				secondIdx := strings.Index(sqlText, tt.wantOrder[1])
				assert.Greater(t, secondIdx, firstIdx)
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

			if tt.cancelCtx {
				cancelTimeout()
			}

			fsys, err := capture.Run(ctxTimeout, tt.dialect, tt.migrations)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Nil(t, fsys)
		})
	}
}
