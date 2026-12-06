// Package capture replays [db.Migration] slices offline against Laravel's
// schema builder and returns the emitted SQL DDL as an in-memory [fs.FS].
//
// Pass a target [db.Dialect] and migration list to [Run] to collect dialect
// SQL in deterministic name order without a live database server:
//
//	fsys, err := capture.Run(ctx, db.Postgres, migrations)
//	if err != nil {
//		return err
//	}
//
// Migrations are cloned and sorted by [db.Migration.Name] without mutating the
// caller's slice.
//
// [db.Migration]: https://pkg.go.dev/go.laravel.com/db#Migration
// [db.Dialect]: https://pkg.go.dev/go.laravel.com/db#Dialect
// [fs.FS]: https://pkg.go.dev/io/fs#FS
package capture

import (
	"cmp"
	"context"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing/fstest"

	"go.laravel.com/db"
)

// captureMaxConns bounds the offline in-memory connection pool to one slot.
const captureMaxConns = 1

// captureURL selects the offline in-memory capture driver.
const captureURL = "scheme-capture://memory"

// schemaFilename is the virtual SQL filename returned inside the captured FS.
const schemaFilename = "0001_schema.sql"

// schemaFileMode is the permission mode set on the virtual SQL file.
const schemaFileMode = fs.FileMode(0o644)

// Run replays migrations offline for dialect and returns their captured SQL
// DDL as an in-memory fs.FS.
func Run(
	ctx context.Context, dialect db.Dialect, migrations []db.Migration,
) (fs.FS, error) {
	sorted := slices.Clone(migrations)
	slices.SortFunc(sorted, func(a db.Migration, b db.Migration) int {
		return cmp.Compare(a.Name, b.Name)
	})

	var sqlBuf strings.Builder
	cfg := db.Config{
		URL:            captureURL,
		MaxConnections: captureMaxConns,
		Listener: func(_ context.Context, q db.ExecutedQuery) {
			sqlBuf.WriteString(q.SQL)
			sqlBuf.WriteString(";\n")
		},
	}

	conn, err := db.Open(cfg, &noopDriver{dialect: dialect})
	if err != nil {
		return nil, fmt.Errorf("failed to open capture db -> %w", err)
	}
	defer func() { _ = conn.Close() }()

	ctxConn := conn.Context(ctx)
	for i := range sorted {
		err = sorted[i].Run(ctxConn)
		if err != nil {
			return nil, fmt.Errorf(
				"failed to run migration %s -> %w", sorted[i].Name, err,
			)
		}
	}

	mapPathToFile := make(fstest.MapFS, 1)
	if sqlBuf.Len() > 0 {
		mapPathToFile[schemaFilename] = &fstest.MapFile{
			Data: []byte(sqlBuf.String()),
			Mode: schemaFileMode,
		}
	}
	return mapPathToFile, nil
}
