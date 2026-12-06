// Package codegen orchestrates migration capture, in-process Go model
// generation via scheme-generator-psql-go, and Laravel query helper emission.
package codegen

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/uthereal/scheme-generator-psql-go/pkg/generator"
	"go.laravel.com/db"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/capture"
)

// Options configures migration DDL capture and Go model code generation.
type Options struct {
	// Migrations lists the application database migrations to replay.
	Migrations []db.Migration
	// PackageName is the Go package name declared in generated files.
	PackageName string
	// OutputDir is the destination directory where Go files are written.
	OutputDir string
	// SQLDir optionally writes captured SQL DDL files when non-empty.
	SQLDir string
}

// Result summarizes the artifacts produced by Generate.
type Result struct {
	// CapturedMigrations holds the captured SQL migrations in replay order.
	CapturedMigrations []capture.CapturedMigration
	// DiscoveredModels holds the query constructors found in query.go.
	DiscoveredModels []ModelQuery
	// WroteLaravelQuery reports whether laravel_query.go was written.
	WroteLaravelQuery bool
}

// generatedFilePerm is the file permission for generated Go sources.
const generatedFilePerm = 0o644

// laravelQueryFilename is the output filename for Laravel query helpers.
const laravelQueryFilename = "laravel_query.go"

// laravelQueryTemplateSource holds the embedded template for laravel_query.go.
//
//go:embed laravel_query.go.tmpl
var laravelQueryTemplateSource string

// laravelQueryTemplate is the parsed template for laravel_query.go.
var laravelQueryTemplate = template.Must(
	template.New("laravel_query").Parse(laravelQueryTemplateSource),
)

// Generate captures migrations, runs scheme-generator-psql-go in process, and
// writes laravel_query.go when one or more models exist.
func Generate(ctx context.Context, opts Options) (Result, error) {
	if strings.TrimSpace(opts.OutputDir) == "" {
		return Result{}, ErrEmptyOutputDir
	}
	if strings.TrimSpace(opts.PackageName) == "" {
		return Result{}, ErrEmptyPackageName
	}

	captured, err := capture.Capture(ctx, opts.Migrations)
	if err != nil {
		return Result{}, fmt.Errorf("failed to capture migrations -> %w", err)
	}

	if strings.TrimSpace(opts.SQLDir) != "" {
		_, err = capture.WriteSQLFiles(opts.SQLDir, captured)
		if err != nil {
			return Result{}, fmt.Errorf("failed to write sql files -> %w", err)
		}
	}

	fSys := capture.ToMapFS(captured)
	err = generator.Run(fSys, generator.Options{
		PackageName: opts.PackageName,
		OutputDir:   opts.OutputDir,
	})
	if err != nil {
		return Result{}, fmt.Errorf("failed to run scheme generator -> %w", err)
	}

	queryPath := filepath.Join(opts.OutputDir, "query.go")
	models, err := DiscoverQueries(queryPath)
	if err != nil {
		return Result{}, fmt.Errorf(
			"failed to discover generated queries -> %w", err,
		)
	}

	laravelPath := filepath.Join(opts.OutputDir, laravelQueryFilename)
	if len(models) == 0 {
		rmErr := os.Remove(laravelPath)
		if rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
			return Result{}, fmt.Errorf(
				"failed to remove stale %s -> %w", laravelPath, rmErr,
			)
		}
		return Result{
			CapturedMigrations: captured,
			DiscoveredModels:   models,
			WroteLaravelQuery:  false,
		}, nil
	}

	err = writeLaravelQueryFile(laravelPath, opts.PackageName, models)
	if err != nil {
		return Result{}, err
	}

	return Result{
		CapturedMigrations: captured,
		DiscoveredModels:   models,
		WroteLaravelQuery:  true,
	}, nil
}

// writeLaravelQueryFile renders, gofmts, and writes laravel_query.go.
func writeLaravelQueryFile(
	targetPath string, pkgName string, models []ModelQuery,
) error {
	data := struct {
		PackageName string
		Models      []ModelQuery
	}{
		PackageName: pkgName,
		Models:      models,
	}

	var buf bytes.Buffer
	err := laravelQueryTemplate.Execute(&buf, data)
	if err != nil {
		return fmt.Errorf("failed to render laravel_query template -> %w", err)
	}

	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		return fmt.Errorf("failed to format laravel_query.go -> %w", err)
	}

	err = os.WriteFile(targetPath, formatted, generatedFilePerm)
	if err != nil {
		return fmt.Errorf("failed to write %s -> %w", targetPath, err)
	}
	return nil
}
