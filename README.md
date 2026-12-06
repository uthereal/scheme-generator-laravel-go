<p align="center">
  <img src=".github/gopher.png" alt="Turbo Gopher" width="480" />
</p>

# scheme-generator-laravel-go

## Introduction

`scheme-generator-laravel-go` connects [Laravel for Go](https://laravel.com/go/) (`go.laravel.com`) migrations to [Scheme](https://github.com/uthereal/scheme-generator-psql-go). It resolves your application's SQL dialect from Laravel's `config.Database` (`DATABASE_URL` / `DB_CONNECTION`), replays your `db.Migration` slice offline to capture the raw SQL DDL, and passes it directly into the matching Scheme code generator.

- Root (`package scheme`): Laravel `Package` entrypoint (`scheme.New`) registering `scheme:generate`.
- `pkg/console`: Laravel console command wiring (`scheme:generate`) under `pkg/console/cmd/generate`.

## Installation

Add the package to your Laravel for Go application (requires Go 1.27 or later):

```bash
go get github.com/uthereal/scheme-generator-laravel-go
```

Configure `DATABASE_URL` (or `DB_CONNECTION` with `cfg.Database.Connections`), for example in `.env`:

```dotenv
DATABASE_URL=postgres://postgres@127.0.0.1/laravel
```

Register `scheme.New(console.Config{...})` in `bootstrap/app.go`:

```go
package bootstrap

import (
	"go.laravel.com"

	scheme "github.com/uthereal/scheme-generator-laravel-go"
	"github.com/uthereal/scheme-generator-laravel-go/pkg/console"

	"myapp/database/migrations"
	"myapp/resources"
	"myapp/routes"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Views:      resources.Views,
		Migrations: migrations.All(),
		Packages: []laravel.Package{
			scheme.New(console.Config{
				Migrations: migrations.All(),
			}),
		},
	}
}
```

## Generating models

Run `scheme:generate` to capture your migrations offline and generate Scheme Go models:

```bash
go run . scheme:generate
```

| Flag | Default | Description |
| --- | --- | --- |
| `--base-path` | `APP_BASE_PATH` | Application base directory |
| `--out` | `models` | Output directory relative to base path for generated Go files |
| `--package` | `models` | Go package name declared in generated files |

## Supported dialects

`scheme:generate` resolves the active SQL dialect from the URL scheme of the active connection in `app.Config().Database` (`DATABASE_URL` or `Connections[DB_CONNECTION].URL`):

| URL Scheme | Laravel Dialect | Code Generator |
| --- | --- | --- |
| `postgres://`, `postgresql://` | `db.Postgres` | `scheme-generator-psql-go` (built-in) |
| Any other scheme | — | Unsupported (`ErrUnsupportedDialect`) |

## Testing

```bash
gofmt -l .
go vet ./...
go test -count=1 -race ./...
```

## Security

If you discover a security vulnerability, report it privately through [GitHub's private vulnerability reporting](https://github.com/uthereal/scheme-generator-laravel-go/security/advisories/new).

## License

`scheme-generator-laravel-go` is open-sourced software licensed under the [MIT license](LICENSE).
