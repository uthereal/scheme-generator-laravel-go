package sql

import "errors"

// ErrEmptyOutputDir indicates that the --out flag or SQLDir was empty.
var ErrEmptyOutputDir = errors.New("sql output directory cannot be empty")
