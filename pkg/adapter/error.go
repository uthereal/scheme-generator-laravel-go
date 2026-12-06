package adapter

import "errors"

// ErrNilDB indicates that a nil *db.DB connection was wrapped.
var ErrNilDB = errors.New("laravel db connection cannot be nil")

// ErrUnsupportedTxMethod indicates a pgx.Tx method unavailable on *db.DB.
var ErrUnsupportedTxMethod = errors.New(
	"operation is not supported on laravel transaction adapter",
)
