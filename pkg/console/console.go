// Package console returns the scheme:generate Laravel console command provided
// by scheme-generator-laravel-go.
//
// The command implementation lives under pkg/console/cmd/generate. Most
// applications register it via [scheme.New], or pass [Commands] directly to
// app.Commands:
//
//	app.Commands(console.Commands(
//		appCfg.App.BasePath, appCfg.Database, console.Config{
//			Migrations: migrations.All(),
//		},
//	)...)
//
// [scheme.New]: https://pkg.go.dev/github.com/uthereal/scheme-generator-laravel-go#New
//
// [laravel.Command]: https://pkg.go.dev/go.laravel.com#Command
package console

import (
	"go.laravel.com"
	"go.laravel.com/config"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/console/cmd/generate"
)

// Commands returns the scheme:generate [laravel.Command] configured with cfg
// and bound to basePath and dbCfg.
func Commands(
	basePath string, dbCfg config.Database, cfg Config,
) []laravel.Command {
	return []laravel.Command{
		generate.NewCommand(basePath, dbCfg, generate.Options{
			Migrations:  cfg.Migrations,
			OutputDir:   cfg.OutputDir,
			PackageName: cfg.PackageName,
		}),
	}
}
