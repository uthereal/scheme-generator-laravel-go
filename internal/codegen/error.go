package codegen

import "errors"

// ErrEmptyOutputDir indicates that Options.OutputDir is empty.
var ErrEmptyOutputDir = errors.New("output directory cannot be empty")

// ErrEmptyPackageName indicates that Options.PackageName is empty.
var ErrEmptyPackageName = errors.New("package name cannot be empty")

// ErrMissingDatabaseURL indicates that no database URL is configured.
var ErrMissingDatabaseURL = errors.New("database url is not configured")

// ErrUnknownConnection indicates that DB_CONNECTION is not in Connections.
var ErrUnknownConnection = errors.New("unknown database connection")

// ErrUnsupportedDialect indicates that the SQL dialect has no code generator.
var ErrUnsupportedDialect = errors.New("unsupported database dialect")
