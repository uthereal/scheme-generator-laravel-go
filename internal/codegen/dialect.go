package codegen

import (
	"fmt"
	"net/url"

	"go.laravel.com/config"
	"go.laravel.com/db"

	"github.com/uthereal/scheme-generator-laravel-go/internal/codegen/dialect"
)

// mapDialectToGenerator maps each supported SQL dialect to its generator.
var mapDialectToGenerator = map[db.Dialect]dialect.Generator{
	db.Postgres: dialect.NewPostgres(),
}

// mapSchemeToDialect maps supported lowercase database URL schemes to Laravel
// dialects.
var mapSchemeToDialect = map[string]db.Dialect{
	"postgres":   db.Postgres,
	"postgresql": db.Postgres,
}

// ResolveDialect extracts the active [db.Dialect] from Laravel's database
// configuration by parsing the active connection URL scheme. When
// [config.Database.Default] is set, ResolveDialect reads the matching entry in
// [config.Database.Connections]; otherwise it reads [config.Database.URL].
func ResolveDialect(cfg config.Database) (*db.Dialect, error) {
	rawURL := cfg.URL
	if cfg.Default != "" {
		conn, ok := cfg.Connections[cfg.Default]
		if !ok {
			return nil, fmt.Errorf(
				"connection %q -> %w", cfg.Default, ErrUnknownConnection,
			)
		}
		rawURL = conn.URL
	}
	if rawURL == "" {
		return nil, ErrMissingDatabaseURL
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to parse database url -> %w", ErrUnsupportedDialect,
		)
	}

	resolved, ok := mapSchemeToDialect[parsed.Scheme]
	if !ok {
		return nil, fmt.Errorf(
			"database scheme %q -> %w", parsed.Scheme, ErrUnsupportedDialect,
		)
	}
	return &resolved, nil
}
