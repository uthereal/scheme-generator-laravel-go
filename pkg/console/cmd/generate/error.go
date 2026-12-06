package generate

import "errors"

// ErrEmptyOutputDir indicates that the --out flag or OutputDir was empty.
var ErrEmptyOutputDir = errors.New("output directory cannot be empty")

// ErrEmptyPackageName indicates that --package or PackageName was empty.
var ErrEmptyPackageName = errors.New("package name cannot be empty")
