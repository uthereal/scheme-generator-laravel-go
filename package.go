// Package scheme integrates Scheme Go ORM code generation with Laravel for Go.
//
// Pass [New] to [laravel.Options] in bootstrap/app.go to register the
// scheme:generate console command on your application:
//
//	func Options() laravel.Options {
//		return laravel.Options{
//			Routes: laravel.Routes{Web: routes.Web, Bare: routes.API},
//			Packages: []laravel.Package{
//				scheme.New(console.Config{
//					Migrations: migrations.All(),
//				}),
//			},
//		}
//	}
//
// During registration, [defaultPackage.Register] reads the application's base
// path and database configuration (DATABASE_URL / DB_CONNECTION) from
// app.Config() and binds them to scheme:generate. Passing a nil registrar
// fails fast with [ErrNilRegistrar], and a nil application config fails fast
// with [ErrNilConfig].
//
// Supporting packages live under pkg/: register the console command directly
// with pkg/console or pkg/console/cmd/generate.
//
// [laravel.Options]: https://pkg.go.dev/go.laravel.com#Options
//
// [console.Config]: https://pkg.go.dev/github.com/uthereal/scheme-generator-laravel-go/pkg/console#Config
package scheme

import (
	"errors"
	"slices"

	"go.laravel.com"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/console"
)

// defaultPackage implements laravel.Package for Scheme code generation.
type defaultPackage struct {
	cfg console.Config
}

// ErrNilRegistrar indicates that a nil Laravel registrar was passed.
var ErrNilRegistrar = errors.New("laravel registrar cannot be nil")

// ErrNilConfig indicates that app.Config() returned nil during registration.
var ErrNilConfig = errors.New("laravel config cannot be nil")

// New returns a Laravel package configured with cfg that registers the
// scheme:generate console command.
func New(cfg console.Config) laravel.Package {
	cfg.Migrations = slices.Clone(cfg.Migrations)
	return &defaultPackage{cfg: cfg}
}

// Register registers scheme:generate using app.Config() for the application
// base path and database settings. It returns [ErrNilRegistrar] when app is
// nil and [ErrNilConfig] when app.Config() is nil.
func (p *defaultPackage) Register(app *laravel.Registrar) error {
	switch {
	case app == nil:
		return ErrNilRegistrar
	case app.Config() == nil:
		return ErrNilConfig
	}

	appCfg := app.Config()
	app.Commands(
		console.Commands(appCfg.App.BasePath, appCfg.Database, p.cfg)...,
	)
	return nil
}
