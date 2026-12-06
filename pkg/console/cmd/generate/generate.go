// Package generate implements the scheme:generate Laravel console command for
// generating Go models and Laravel query helpers from database migrations.
package generate

import (
	"cmp"
	"context"
	"flag"
	"path/filepath"
	"slices"
	"strings"

	"go.laravel.com"
	"go.laravel.com/console"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/codegen"
)

// commandName is the Laravel console command name for code generation.
const commandName = "scheme:generate"

// commandDescription is the one-line summary shown in CLI help output.
const commandDescription = "Generate Scheme Go models and Laravel query helpers from migrations"

// defaultOutputDir is the default generated models directory.
const defaultOutputDir = "models"

// defaultPackageName is the default Go package name for generated models.
const defaultPackageName = "models"

// NewCommand constructs the scheme:generate Laravel console command.
func NewCommand(basePath string, opts Options) laravel.Command {
	resolvedBase := cmp.Or(basePath, opts.BasePath)
	outDir := cmp.Or(opts.OutputDir, defaultOutputDir)
	pkgName := cmp.Or(opts.PackageName, defaultPackageName)

	return &defaultCommand{
		basePath:   resolvedBase,
		migrations: slices.Clone(opts.Migrations),
		outDir:     outDir,
		pkgName:    pkgName,
		sqlDir:     opts.SQLDir,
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

// Flags registers CLI flags onto flags.
func (c *defaultCommand) Flags(flags *flag.FlagSet) {
	flags.StringVar(
		&c.basePath, "base-path", c.basePath, "Application base directory",
	)
	flags.StringVar(
		&c.outDir, "out", c.outDir,
		"Output directory relative to base path for generated Go models",
	)
	flags.StringVar(
		&c.pkgName, "package", c.pkgName,
		"Go package name declared in generated model files",
	)
	flags.StringVar(
		&c.sqlDir, "sql-dir", c.sqlDir,
		"Optional directory to also write captured SQL DDL files",
	)
}

// Run captures migrations and generates Go model and query helper files.
func (c *defaultCommand) Run(ctx context.Context, con *console.Console) error {
	if strings.TrimSpace(c.outDir) == "" {
		return ErrEmptyOutputDir
	}
	if strings.TrimSpace(c.pkgName) == "" {
		return ErrEmptyPackageName
	}

	targetDir := resolvePath(c.basePath, c.outDir)
	sqlDir := ""
	if strings.TrimSpace(c.sqlDir) != "" {
		sqlDir = resolvePath(c.basePath, c.sqlDir)
	}

	con.Step("Capturing migrations and generating Scheme models...")
	res, err := codegen.Generate(ctx, codegen.Options{
		Migrations:  c.migrations,
		PackageName: c.pkgName,
		OutputDir:   targetDir,
		SQLDir:      sqlDir,
	})
	if err != nil {
		return err
	}

	if res.WroteLaravelQuery {
		con.Successf(
			"Generated %d Scheme model(s) in %s.",
			len(res.DiscoveredModels), targetDir,
		)
		return nil
	}
	con.Successf(
		"No tables found; generated base schema files in %s.", targetDir,
	)
	return nil
}

// resolvePath resolves target relative to basePath when target is relative.
func resolvePath(basePath string, target string) string {
	if basePath == "" || filepath.IsAbs(target) {
		return target
	}
	return filepath.Join(basePath, target)
}
