package capture

import "errors"

// ErrEmptyMigrationName indicates a migration with an empty Name field.
var ErrEmptyMigrationName = errors.New("migration name cannot be empty")

// ErrDuplicateMigration indicates two migrations share the same Name.
var ErrDuplicateMigration = errors.New("duplicate migration name")

// ErrNilMigrationRun indicates a migration with a nil Run callback.
var ErrNilMigrationRun = errors.New("migration run function cannot be nil")

// ErrEmptyOutputDir indicates an empty SQL output directory path.
var ErrEmptyOutputDir = errors.New("sql output directory cannot be empty")

// ErrUnsupportedOperation indicates an unsupported driver operation.
var ErrUnsupportedOperation = errors.New(
	"capture driver does not support prepared statements",
)
