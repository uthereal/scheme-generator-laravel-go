package codegen

import "errors"

// ErrEmptyOutputDir indicates an empty output directory option.
var ErrEmptyOutputDir = errors.New("output directory cannot be empty")

// ErrEmptyPackageName indicates an empty Go package name option.
var ErrEmptyPackageName = errors.New("package name cannot be empty")

// ErrMissingQueryFile indicates that generated query.go could not be found.
var ErrMissingQueryFile = errors.New("generated query.go file not found")
