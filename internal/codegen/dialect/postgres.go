// Package dialect provides per-SQL-dialect Scheme code generators.
package dialect

import (
	"io/fs"

	"github.com/uthereal/scheme-generator-psql-go/pkg/generator"
	"go.laravel.com/db"
)

// NewPostgres returns a Generator backed by scheme-generator-psql-go.
func NewPostgres() Generator {
	return defaultPostgres{}
}

// Dialect returns db.Postgres.
func (defaultPostgres) Dialect() db.Dialect {
	return db.Postgres
}

// Generate runs scheme-generator-psql-go in process against migrations.
func (defaultPostgres) Generate(
	migrations fs.FS, packageName string, outputDir string,
) error {
	return generator.Run(migrations, generator.Options{
		PackageName: packageName,
		OutputDir:   outputDir,
	})
}
