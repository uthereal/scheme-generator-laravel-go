package console

import "go.laravel.com/db"

// Config configures the scheme:generate console command returned by [Commands].
type Config struct {
	// Migrations lists the Laravel schema migrations to replay offline.
	Migrations []db.Migration
	// OutputDir sets the default relative directory under basePath for
	// generated Scheme Go files. When empty, scheme:generate defaults to
	// "models".
	OutputDir string
	// PackageName sets the default Go package name for generated files. When
	// empty, scheme:generate defaults to "models".
	PackageName string
}
