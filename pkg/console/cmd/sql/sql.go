// Package sql implements the scheme:sql Laravel console command for exporting
// PostgreSQL DDL captured from database migrations.
package sql

import (
	"cmp"
	"context"
	"flag"
	"path/filepath"
	"slices"
	"strings"

	"go.laravel.com"
	"go.laravel.com/console"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/capture"
)

// commandName is the Laravel console command name for exporting SQL DDL.
const commandName = "scheme:sql"

// commandDescription is the one-line summary shown in CLI help output.
const commandDescription = "Export PostgreSQL DDL files captured from migrations"

// defaultSQLDir is the default directory for exported SQL DDL files.
const defaultSQLDir = "database/sql"

// NewCommand constructs the scheme:sql Laravel console command.
func NewCommand(basePath string, opts Options) laravel.Command {
	resolvedBase := cmp.Or(basePath, opts.BasePath)
	outDir := cmp.Or(opts.SQLDir, defaultSQLDir)

	return &defaultCommand{
		basePath:   resolvedBase,
		migrations: slices.Clone(opts.Migrations),
		outDir:     outDir,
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
		"Output directory relative to base path for exported SQL files",
	)
}

// Run captures migrations in memory and writes numbered .sql files to disk.
func (c *defaultCommand) Run(ctx context.Context, con *console.Console) error {
	if strings.TrimSpace(c.outDir) == "" {
		return ErrEmptyOutputDir
	}

	targetDir := resolvePath(c.basePath, c.outDir)
	con.Step("Capturing PostgreSQL DDL from migrations...")

	captured, err := capture.Capture(ctx, c.migrations)
	if err != nil {
		return err
	}

	paths, err := capture.WriteSQLFiles(targetDir, captured)
	if err != nil {
		return err
	}

	con.Successf("Exported %d SQL file(s) to %s.", len(paths), targetDir)
	return nil
}

// resolvePath resolves target relative to basePath when target is relative.
func resolvePath(basePath string, target string) string {
	if basePath == "" || filepath.IsAbs(target) {
		return target
	}
	return filepath.Join(basePath, target)
}
