package generate_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/console/cmd/generate"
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
			err:     generate.ErrEmptyOutputDir,
			wantMsg: "output directory cannot be empty",
		},
		{
			name: "ErrInvalidOutputDir",
			err:  generate.ErrInvalidOutputDir,
			wantMsg: "output directory must be a relative path " +
				"inside the project",
		},
		{
			name:    "ErrEmptyPackageName",
			err:     generate.ErrEmptyPackageName,
			wantMsg: "package name cannot be empty",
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
