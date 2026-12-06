package generate

import (
	"go.laravel.com/config"
	"go.laravel.com/db"
)

// Options configures the scheme:generate console command.
type Options struct {
	// Migrations lists the Laravel schema migrations to replay.
	Migrations []db.Migration
	// OutputDir sets the default directory for generated Go files.
	OutputDir string
	// PackageName sets the default Go package name for generated files.
	PackageName string
}

// defaultCommand implements laravel.Command for scheme:generate.
type defaultCommand struct {
	basePath   string
	dbCfg      config.Database
	outDir     string
	pkgName    string
	migrations []db.Migration
}
