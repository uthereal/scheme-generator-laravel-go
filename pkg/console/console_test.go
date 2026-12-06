package console_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/console"
)

func TestCommands(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		wantNames []string
	}{
		{
			name:      "returns scheme:generate and scheme:sql",
			wantNames: []string{"scheme:generate", "scheme:sql"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()
			require.NoError(t, ctxTimeout.Err())

			cmds := console.Commands(t.TempDir(), console.Config{})
			require.Len(t, cmds, len(tt.wantNames))
			for i, want := range tt.wantNames {
				assert.Equal(t, want, cmds[i].Name())
			}
		})
	}
}
