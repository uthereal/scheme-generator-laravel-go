package codegen

import "go.laravel.com/db"

// Options configures offline migration capture and Scheme code generation.
type Options struct {
	// Dialect selects the target SQL dialect for capture and code generation.
	Dialect db.Dialect
	// Migrations lists the application database migrations to replay.
	Migrations []db.Migration
	// PackageName is the Go package name declared in generated files.
	PackageName string
	// OutputDir is the destination directory where Go files are written.
	OutputDir string
}
