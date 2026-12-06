package generate

import "go.laravel.com/db"

// Options configures the scheme:generate console command.
type Options struct {
	// BasePath is the application root used to resolve relative paths.
	BasePath string
	// Migrations lists the application database migrations to replay.
	Migrations []db.Migration
	// OutputDir sets the destination directory for generated Go files.
	OutputDir string
	// PackageName sets the Go package name declared in generated files.
	PackageName string
	// SQLDir optionally writes captured SQL DDL files when non-empty.
	SQLDir string
}

// defaultCommand implements laravel.Command for scheme:generate.
type defaultCommand struct {
	basePath   string
	migrations []db.Migration
	outDir     string
	pkgName    string
	sqlDir     string
}
