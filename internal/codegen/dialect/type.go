package dialect

import (
	"io/fs"

	"go.laravel.com/db"
)

// Generator generates Scheme Go files for a single SQL dialect.
type Generator interface {
	// Dialect returns the SQL dialect handled by this generator.
	Dialect() (dialect db.Dialect)
	// Generate writes Scheme Go files for migrations into outputDir.
	Generate(
		migrations fs.FS, packageName string, outputDir string,
	) (err error)
}

// defaultPostgres implements Generator via scheme-generator-psql-go.
type defaultPostgres struct{}
