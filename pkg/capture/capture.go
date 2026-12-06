package capture

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing/fstest"

	"go.laravel.com/db"
)

// CapturedMigration holds normalized DDL statements captured from a migration.
type CapturedMigration struct {
	// Name uniquely identifies the migration.
	Name string
	// Statements holds normalized SQL statements ending with semicolons.
	Statements []string
}

// defaultDirPerm is the directory permission used when writing SQL files.
const defaultDirPerm = 0o755

// defaultFilePerm is the file permission used when writing SQL files.
const defaultFilePerm = 0o644

// SQL returns all captured statements concatenated with newlines.
func (m CapturedMigration) SQL() string {
	if len(m.Statements) == 0 {
		return ""
	}
	return strings.Join(m.Statements, "\n") + "\n"
}

// Capture validates, sorts, and replays migrations in memory via CaptureDriver.
func Capture(
	ctx context.Context, migrations []db.Migration,
) ([]CapturedMigration, error) {
	err := validateMigrations(migrations)
	if err != nil {
		return nil, err
	}

	sorted := slices.Clone(migrations)
	slices.SortFunc(sorted, func(a db.Migration, b db.Migration) int {
		return strings.Compare(a.Name, b.Name)
	})

	drv := NewDriver()
	conn, err := db.Open(
		db.Config{URL: "scheme-capture://memory", MaxConnections: 2}, drv,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to open capture db -> %w", err)
	}
	defer func() { _ = conn.Close() }()

	captured := make([]CapturedMigration, 0, len(sorted))
	for _, mig := range sorted {
		ctxErr := ctx.Err()
		if ctxErr != nil {
			return nil, ctxErr
		}

		drv.Reset()
		runErr := runMigration(ctx, conn, mig)
		if runErr != nil {
			return nil, fmt.Errorf(
				"failed to capture migration %q -> %w", mig.Name, runErr,
			)
		}

		captured = append(captured, CapturedMigration{
			Name:       mig.Name,
			Statements: drv.Statements(),
		})
	}
	return captured, nil
}

// ToMapFS converts captured migrations into an ordered in-memory fstest.MapFS.
func ToMapFS(captured []CapturedMigration) fstest.MapFS {
	fSys := make(fstest.MapFS, len(captured))
	for i, mig := range captured {
		name := sqlFilename(i, mig.Name)
		fSys[name] = &fstest.MapFile{
			Data: []byte(mig.SQL()),
			Mode: defaultFilePerm,
		}
	}
	return fSys
}

// WriteSQLFiles writes captured migrations to numbered .sql files inside dir.
func WriteSQLFiles(dir string, captured []CapturedMigration) ([]string, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, ErrEmptyOutputDir
	}

	err := os.MkdirAll(dir, defaultDirPerm)
	if err != nil {
		return nil, fmt.Errorf("failed to create sql directory -> %w", err)
	}

	paths := make([]string, 0, len(captured))
	for i, mig := range captured {
		target := filepath.Join(dir, sqlFilename(i, mig.Name))
		writeErr := os.WriteFile(target, []byte(mig.SQL()), defaultFilePerm)
		if writeErr != nil {
			return nil, fmt.Errorf(
				"failed to write sql file %s -> %w", target, writeErr,
			)
		}
		paths = append(paths, target)
	}
	return paths, nil
}

// validateMigrations ensures names are non-empty, unique, and have Run funcs.
func validateMigrations(migrations []db.Migration) error {
	mapNameToSeen := make(map[string]struct{}, len(migrations))
	for _, mig := range migrations {
		if strings.TrimSpace(mig.Name) == "" {
			return ErrEmptyMigrationName
		}
		if mig.Run == nil {
			return fmt.Errorf("%w -> %s", ErrNilMigrationRun, mig.Name)
		}
		_, seen := mapNameToSeen[mig.Name]
		if seen {
			return fmt.Errorf("%w -> %s", ErrDuplicateMigration, mig.Name)
		}
		mapNameToSeen[mig.Name] = struct{}{}
	}
	return nil
}

// runMigration executes mig inside db.Transaction unless NoTransaction is set.
func runMigration(ctx context.Context, conn *db.DB, mig db.Migration) error {
	baseCtx := conn.Context(ctx)
	if mig.NoTransaction {
		return mig.Run(baseCtx)
	}
	return db.Transaction(baseCtx, func(txCtx context.Context) error {
		return mig.Run(txCtx)
	})
}

// sqlFilename formats a zero-padded ordered SQL filename for a migration.
func sqlFilename(index int, migrationName string) string {
	safe := strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', ' ', '\t':
			return '_'
		default:
			return r
		}
	}, strings.TrimSpace(migrationName))
	safe = strings.Trim(safe, "._")
	if safe == "" {
		safe = "migration"
	}
	return fmt.Sprintf("%04d_%s.sql", index+1, safe)
}
