// Package console registers the scheme:generate and scheme:sql Laravel
// console commands.
package console

import (
	"go.laravel.com"
	"go.laravel.com/db"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/console/cmd/generate"
	"github.com/uthereal/scheme-generator-laravel-go/pkg/console/cmd/sql"
)

// Config configures Scheme console commands registered on a Laravel app.
type Config struct {
	// Migrations lists the application database migrations to replay.
	Migrations []db.Migration
	// OutputDir sets the target directory for generated Go model files.
	OutputDir string
	// PackageName sets the Go package name declared in generated Go files.
	PackageName string
	// SQLDir sets the target directory for captured SQL DDL files.
	SQLDir string
}

// Commands returns all Scheme Laravel console commands bound to basePath.
func Commands(basePath string, cfg Config) []laravel.Command {
	return []laravel.Command{
		generate.NewCommand(basePath, generate.Options{
			BasePath:    basePath,
			Migrations:  cfg.Migrations,
			OutputDir:   cfg.OutputDir,
			PackageName: cfg.PackageName,
			SQLDir:      cfg.SQLDir,
		}),
		sql.NewCommand(basePath, sql.Options{
			BasePath:   basePath,
			Migrations: cfg.Migrations,
			SQLDir:     cfg.SQLDir,
		}),
	}
}
