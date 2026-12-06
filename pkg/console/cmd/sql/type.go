package sql

import "go.laravel.com/db"

// Options configures the scheme:sql console command.
type Options struct {
	// BasePath is the application root used to resolve relative paths.
	BasePath string
	// Migrations lists the application database migrations to replay.
	Migrations []db.Migration
	// SQLDir sets the destination directory for captured SQL DDL files.
	SQLDir string
}

// defaultCommand implements laravel.Command for scheme:sql.
type defaultCommand struct {
	basePath   string
	migrations []db.Migration
	outDir     string
}
