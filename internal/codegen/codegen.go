// Package codegen resolves the active SQL dialect from Laravel's
// [config.Database], replays [db.Migration] slices offline into SQL DDL, and
// dispatches Scheme Go model generation to the matching [dialect.Generator].
//
//	dialect, err := codegen.ResolveDialect(appCfg.Database)
//	if err != nil {
//		return err
//	}
//	err = codegen.Generate(ctx, codegen.Options{
//		Dialect:     *dialect,
//		Migrations:  migrations.All(),
//		PackageName: "models",
//		OutputDir:   "internal/models",
//	})
//
// PostgreSQL is built in via scheme-generator-psql-go. Unset or unsupported
// dialects fail fast with [ErrUnsupportedDialect].
//
// [config.Database]: https://pkg.go.dev/go.laravel.com/config#Database
// [db.Migration]: https://pkg.go.dev/go.laravel.com/db#Migration
package codegen

import (
	"context"
	"fmt"

	"github.com/uthereal/scheme-generator-laravel-go/internal/capture"
)

// Generate captures migrations offline for opts.Dialect and runs the matching
// dialect generator in process.
func Generate(ctx context.Context, opts Options) error {
	switch {
	case opts.OutputDir == "":
		return ErrEmptyOutputDir
	case opts.PackageName == "":
		return ErrEmptyPackageName
	}

	gen, ok := mapDialectToGenerator[opts.Dialect]
	if !ok {
		return fmt.Errorf(
			"dialect %s -> %w", opts.Dialect, ErrUnsupportedDialect,
		)
	}

	fsys, err := capture.Run(ctx, gen.Dialect(), opts.Migrations)
	if err != nil {
		return fmt.Errorf("failed to capture migrations -> %w", err)
	}

	err = gen.Generate(fsys, opts.PackageName, opts.OutputDir)
	if err != nil {
		return fmt.Errorf("failed to run scheme generator -> %w", err)
	}
	return nil
}
