package generate

import "errors"

// ErrEmptyOutputDir indicates that the --out flag or OutputDir is empty.
var ErrEmptyOutputDir = errors.New("output directory cannot be empty")

// ErrInvalidOutputDir indicates that the output directory is not a local path.
var ErrInvalidOutputDir = errors.New(
	"output directory must be a relative path inside the project",
)

// ErrEmptyPackageName indicates that the --package flag or PackageName is
// empty.
var ErrEmptyPackageName = errors.New("package name cannot be empty")
