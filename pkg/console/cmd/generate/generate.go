// Package generate implements the scheme:generate Laravel console command for
// generating Scheme Go models from Laravel migrations.
//
// Most applications register the command automatically via [scheme.New] in
// bootstrap/app.go or [console.Commands]. Call [NewCommand] directly when
// registering it manually:
//
//	app.Commands(generate.NewCommand(basePath, appCfg.Database, opts))
//
// [NewCommand] resolves the active SQL dialect from [config.Database]
// (DATABASE_URL / DB_CONNECTION) at execution time, replays migrations offline
// to capture SQL DDL, and dispatches model generation to the dialect's Scheme
// generator. The --out directory (default "models") must be a local relative
// path resolved under --base-path.
//
// [scheme.New]: https://pkg.go.dev/github.com/uthereal/scheme-generator-laravel-go#New
// [console.Commands]: https://pkg.go.dev/github.com/uthereal/scheme-generator-laravel-go/pkg/console#Commands
// [config.Database]: https://pkg.go.dev/go.laravel.com/config#Database
package generate

import (
	"cmp"
	"context"
	"flag"
	"path/filepath"
	"slices"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"

	"github.com/uthereal/scheme-generator-laravel-go/internal/codegen"
)

// commandName is the Laravel console command name for Scheme code generation.
const commandName = "scheme:generate"

// commandDescription is the one-line summary shown in CLI help output.
const commandDescription = "Generate Scheme Go models from Laravel migrations"

// defaultOutputDir is the default generated code directory under base path.
const defaultOutputDir = "models"

// defaultPackageName is the default Go package name for generated models.
const defaultPackageName = "models"

// NewCommand constructs the scheme:generate Laravel console command bound to
// basePath and dbCfg.
func NewCommand(
	basePath string, dbCfg config.Database, opts Options,
) laravel.Command {
	return &defaultCommand{
		basePath:   basePath,
		dbCfg:      dbCfg,
		outDir:     cmp.Or(opts.OutputDir, defaultOutputDir),
		pkgName:    cmp.Or(opts.PackageName, defaultPackageName),
		migrations: slices.Clone(opts.Migrations),
	}
}

// Name returns the console command name.
func (c *defaultCommand) Name() string {
	return commandName
}

// Description returns the one-line summary shown in CLI help output.
func (c *defaultCommand) Description() string {
	return commandDescription
}

// Flags registers command-line flags onto flags.
func (c *defaultCommand) Flags(flags *flag.FlagSet) {
	flags.StringVar(
		&c.basePath, "base-path", c.basePath,
		"Application base directory",
	)
	flags.StringVar(
		&c.outDir, "out", c.outDir,
		"Output directory relative to base path for generated Go files",
	)
	flags.StringVar(
		&c.pkgName, "package", c.pkgName,
		"Go package name for generated files",
	)
}

// Run resolves the configured SQL dialect, captures migration DDL offline, and
// runs the dialect Scheme generator.
func (c *defaultCommand) Run(
	ctx context.Context, con *console.Console,
) error {
	switch {
	case c.outDir == "":
		return ErrEmptyOutputDir
	case !filepath.IsLocal(c.outDir):
		return ErrInvalidOutputDir
	case c.pkgName == "":
		return ErrEmptyPackageName
	}

	dialect, err := codegen.ResolveDialect(c.dbCfg)
	if err != nil {
		return err
	}

	targetDir := filepath.Join(c.basePath, c.outDir)
	con.Stepf("Generating %s Scheme models into %s...", *dialect, targetDir)

	err = codegen.Generate(ctx, codegen.Options{
		Dialect:     *dialect,
		Migrations:  c.migrations,
		PackageName: c.pkgName,
		OutputDir:   targetDir,
	})
	if err != nil {
		return err
	}

	con.Successf("Generated Scheme models in %s.", targetDir)
	return nil
}
