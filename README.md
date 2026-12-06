## Introduction

`scheme-generator-laravel-go` connects [Scheme](https://github.com/uthereal/scheme-runtime-psql-go) with [Laravel for Go](https://laravel.com/go/) (`go.laravel.com`). It replays `db.Migration` blueprints in memory, generates pure Go persistence models and type-safe query builders via `scheme-generator-psql-go`, and bridges `*db.DB` at runtime so Scheme queries join active `db.Transaction` scopes, respect read replicas, and emit Laravel query logs and OpenTelemetry spans.

## Installation

```bash
go get github.com/uthereal/scheme-generator-laravel-go
```

Register `scheme.New(...)` in `bootstrap/app.go`:

```go
package bootstrap

import (
	"go.laravel.com"

	"github.com/uthereal/scheme-generator-laravel-go"

	"myapp/database/migrations"
)

func Options() laravel.Options {
	return laravel.Options{
		Migrations: migrations.All,
		Packages: []laravel.Package{
			scheme.New(scheme.Config{
				Migrations:  migrations.All,
				OutputDir:   "models",
				PackageName: "models",
			}),
		},
	}
}
```

## Console Commands

Generate Go models and `laravel_query.go` helpers:

```bash
go run . scheme:generate
```

Export captured PostgreSQL DDL files:

```bash
go run . scheme:sql --out=database/sql
```

## Runtime Querying

Use the generated `<Model>Query(ctx)` or `<Model>QueryOn(conn)` helpers:

```go
users, err := models.PublicUserQuery(ctx).
	Where(models.Schema.Public.User.Email.Eq(email)).
	Get(ctx)
```

Or adapt any context/connection directly with `pkg/adapter`:

```go
qb := models.NewPublicUserQuery(adapter.From(ctx))
```

## Testing

```bash
gofmt -l .
go vet ./...
go test -race ./...
```

## License

`scheme-generator-laravel-go` is open-sourced software licensed under the [MIT license](LICENSE).
