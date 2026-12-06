// Package scheme integrates Scheme SQL code generation and runtime queries
// with Laravel for Go applications.
package scheme

import (
	"errors"

	"go.laravel.com"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/console"
)

// Config configures Scheme code generation and console commands.
type Config = console.Config

// defaultPackage implements laravel.Package for Scheme tooling.
type defaultPackage struct {
	cfg Config
}

// ErrNilRegistrar indicates that a nil Laravel registrar was passed.
var ErrNilRegistrar = errors.New("laravel registrar cannot be nil")

// New returns a Laravel package registering scheme:generate and scheme:sql.
func New(cfg Config) laravel.Package {
	return &defaultPackage{cfg: cfg}
}

// Register registers the scheme:generate and scheme:sql console commands.
func (p *defaultPackage) Register(app *laravel.Registrar) error {
	if app == nil {
		return ErrNilRegistrar
	}

	basePath := ""
	if app.Config() != nil {
		basePath = app.Config().App.BasePath
	}

	app.Commands(console.Commands(basePath, p.cfg)...)
	return nil
}
