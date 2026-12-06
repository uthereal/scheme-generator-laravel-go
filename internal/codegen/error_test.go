package codegen_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-generator-laravel-go/internal/codegen"
)

func TestErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		err     error
		wantMsg string
	}{
		{
			name:    "ErrEmptyOutputDir",
			err:     codegen.ErrEmptyOutputDir,
			wantMsg: "output directory cannot be empty",
		},
		{
			name:    "ErrEmptyPackageName",
			err:     codegen.ErrEmptyPackageName,
			wantMsg: "package name cannot be empty",
		},
		{
			name:    "ErrMissingDatabaseURL",
			err:     codegen.ErrMissingDatabaseURL,
			wantMsg: "database url is not configured",
		},
		{
			name:    "ErrUnknownConnection",
			err:     codegen.ErrUnknownConnection,
			wantMsg: "unknown database connection",
		},
		{
			name:    "ErrUnsupportedDialect",
			err:     codegen.ErrUnsupportedDialect,
			wantMsg: "unsupported database dialect",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.NotNil(t, tt.err)
			assert.EqualError(t, tt.err, tt.wantMsg)
			assert.ErrorIs(t, tt.err, tt.err)
		})
	}
}
