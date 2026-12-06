package capture

import "errors"

// ErrUnsupportedDialect indicates that the requested db.Dialect is invalid.
var ErrUnsupportedDialect = errors.New("unsupported database dialect")
