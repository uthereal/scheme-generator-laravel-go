package codegen

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"slices"
	"strings"
)

// ModelQuery describes a New<Model>Query constructor discovered in query.go.
type ModelQuery struct {
	// ModelName is the Go model name extracted from New<Model>Query.
	ModelName string
	// ModelType is the Go model type parameter on *orm.QueryBuilder.
	ModelType string
	// MutatorType is the Go mutator type parameter on *orm.QueryBuilder.
	MutatorType string
	// Constructor is the generated constructor name (New<Model>Query).
	Constructor string
}

// DiscoverQueries parses queryFilePath and extracts all New<Model>Query
// constructors sorted by ModelName.
func DiscoverQueries(queryFilePath string) ([]ModelQuery, error) {
	_, statErr := os.Stat(queryFilePath)
	if statErr != nil {
		if errors.Is(statErr, os.ErrNotExist) {
			return nil, fmt.Errorf(
				"%w -> %s", ErrMissingQueryFile, queryFilePath,
			)
		}
		return nil, fmt.Errorf(
			"failed to stat %s -> %w", queryFilePath, statErr,
		)
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, queryFilePath, nil, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to parse %s -> %w", queryFilePath, err)
	}

	var discovered []ModelQuery
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil {
			continue
		}

		mq, matched := extractModelQuery(fset, fn)
		if matched {
			discovered = append(discovered, mq)
		}
	}

	slices.SortFunc(discovered, func(a ModelQuery, b ModelQuery) int {
		return cmp.Compare(a.ModelName, b.ModelName)
	})
	return discovered, nil
}

// extractModelQuery inspects fn and extracts ModelQuery when fn matches
// func New<Model>Query(db contract.DB) *orm.QueryBuilder[Model, Mutator].
func extractModelQuery(
	fset *token.FileSet, fn *ast.FuncDecl,
) (ModelQuery, bool) {
	name := fn.Name.Name
	if !strings.HasPrefix(name, "New") || !strings.HasSuffix(name, "Query") {
		return ModelQuery{}, false
	}
	modelName := strings.TrimSuffix(strings.TrimPrefix(name, "New"), "Query")
	if modelName == "" {
		return ModelQuery{}, false
	}

	if fn.Type.Params == nil || len(fn.Type.Params.List) != 1 {
		return ModelQuery{}, false
	}
	if fn.Type.Results == nil || len(fn.Type.Results.List) != 1 {
		return ModelQuery{}, false
	}

	star, ok := fn.Type.Results.List[0].Type.(*ast.StarExpr)
	if !ok {
		return ModelQuery{}, false
	}
	idxList, ok := star.X.(*ast.IndexListExpr)
	if !ok || len(idxList.Indices) != 2 {
		return ModelQuery{}, false
	}

	modelType, err := formatASTExpr(fset, idxList.Indices[0])
	if err != nil {
		return ModelQuery{}, false
	}
	mutatorType, err := formatASTExpr(fset, idxList.Indices[1])
	if err != nil {
		return ModelQuery{}, false
	}

	return ModelQuery{
		ModelName:   modelName,
		ModelType:   modelType,
		MutatorType: mutatorType,
		Constructor: name,
	}, true
}

// formatASTExpr renders an AST type expression into its Go source form.
func formatASTExpr(fset *token.FileSet, expr ast.Expr) (string, error) {
	var buf bytes.Buffer
	err := printer.Fprint(&buf, fset, expr)
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}
