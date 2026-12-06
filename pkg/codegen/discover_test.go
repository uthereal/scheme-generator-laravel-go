package codegen_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/codegen"
)

func TestDiscoverQueries(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		source    string
		wantCount int
		wantFirst codegen.ModelQuery
	}{
		{
			name: "discovers sorted constructors",
			source: `package models

import (
	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm"
)

func helper() {}

func NewUserQuery(db contract.DB) *orm.QueryBuilder[User, UserMutator] {
	return nil
}

func NewPostQuery(db contract.DB) *orm.QueryBuilder[Post, PostMutator] {
	return nil
}
`,
			wantCount: 2,
			wantFirst: codegen.ModelQuery{
				ModelName:   "Post",
				ModelType:   "Post",
				MutatorType: "PostMutator",
				Constructor: "NewPostQuery",
			},
		},
		{
			name:      "empty query file yields zero models",
			source:    "package models\n",
			wantCount: 0,
		},
	}

	errTests := []struct {
		name    string
		path    string
		wantErr error
	}{
		{
			name:    "missing query.go",
			path:    filepath.Join(t.TempDir(), "query.go"),
			wantErr: codegen.ErrMissingQueryFile,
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

			path := writeSampleQueryFile(t, tt.source)
			got, err := codegen.DiscoverQueries(path)
			require.NoError(t, err)
			require.Len(t, got, tt.wantCount)
			if tt.wantCount > 0 {
				assert.Equal(t, tt.wantFirst, got[0])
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
			require.NoError(t, ctxTimeout.Err())

			_, err := codegen.DiscoverQueries(tt.path)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
