package adapter_test

import (
	"context"
	"crypto/md5"
	"database/sql"
	sqldriver "database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/grammar"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/column"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/relation"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
)

// testStatus is a custom string-kinded enum for adapter scan tests.
type testStatus string

// testUser models a row in public.users for adapter E2E tests.
type testUser struct {
	ID    uuid.UUID
	Email string
	Name  string
	Posts []*testPost
}

// testUserMutator holds mutation fields for testUser.
type testUserMutator struct {
	ID    contract.Set[uuid.UUID]
	Email contract.Set[string]
	Name  contract.Set[string]
}

// testPost models a row in public.posts covering rich PostgreSQL column types.
type testPost struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Title     string
	Status    testStatus
	Subtitle  *string
	Labels    []string
	Codes     []string
	Meta      []byte
	Price     pgtype.Numeric
	Bonus     *pgtype.Numeric
	Duration  pgtype.Interval
	ClientIP  netip.Addr
	MAC       net.HardwareAddr
	CreatedAt time.Time
	Author    *testUser
	Tags      []*testTag
}

// testPostMutator holds mutation fields for testPost.
type testPostMutator struct {
	ID        contract.Set[uuid.UUID]
	UserID    contract.Set[uuid.UUID]
	Title     contract.Set[string]
	Status    contract.Set[testStatus]
	Subtitle  contract.Set[*string]
	Labels    contract.Set[[]string]
	Codes     contract.Set[[]string]
	Meta      contract.Set[json.RawMessage]
	Price     contract.Set[pgtype.Numeric]
	Bonus     contract.Set[*pgtype.Numeric]
	Duration  contract.Set[pgtype.Interval]
	ClientIP  contract.Set[netip.Addr]
	MAC       contract.Set[net.HardwareAddr]
	CreatedAt contract.Set[time.Time]
}

// testTag models a row in public.tags for BelongsToMany E2E tests.
type testTag struct {
	ID   uuid.UUID
	Name string
}

// testTagMutator holds mutation fields for testTag.
type testTagMutator struct {
	ID   contract.Set[uuid.UUID]
	Name contract.Set[string]
}

// testRowScanner implements pgx.RowScanner to test single-dest ScanRow.
type testRowScanner struct {
	First string
}

// stubDriver implements db.Driver for deterministic unit tests.
type stubDriver struct {
	columns  []string
	colTypes []string
	rows     [][]sqldriver.Value
}

// stubConnector implements database/sql/driver.Connector and driver.Driver.
type stubConnector struct {
	columns  []string
	colTypes []string
	rows     [][]sqldriver.Value
}

// stubConn implements driver.Conn, QueryerContext, ExecerContext, and
// ConnBeginTx.
type stubConn struct {
	columns  []string
	colTypes []string
	rows     [][]sqldriver.Value
}

// stubTx implements driver.Tx for testing replayRows inside db.Transaction.
type stubTx struct{}

// stubRows implements driver.Rows without DatabaseTypeName by default to
// simulate replayRows, or returns configured colTypes when provided.
type stubRows struct {
	columns  []string
	colTypes []string
	rows     [][]sqldriver.Value
	idx      int
}

// testStatusActive is the active status enum constant.
const testStatusActive testStatus = "active"

// testStatusDraft is the draft status enum constant.
const testStatusDraft testStatus = "draft"

// testTemplateDBName is the PostgreSQL template database name.
const testTemplateDBName = "scheme_adapter_template"

// testPGImage is the PostgreSQL image used by testcontainers-go.
const testPGImage = "postgres:18-alpine"

// testPGContainer holds the shared PostgreSQL container for adapter E2E tests.
var testPGContainer *tcpostgres.PostgresContainer

// testSchemaDDL defines the PostgreSQL schema used by adapter E2E tests.
var testSchemaDDL = `
CREATE TYPE post_status AS ENUM ('draft', 'active');
CREATE CAST (text AS post_status) WITH INOUT AS IMPLICIT;

CREATE TABLE users (
	id uuid PRIMARY KEY,
	email text NOT NULL UNIQUE,
	name text NOT NULL
);

CREATE TABLE posts (
	id uuid PRIMARY KEY,
	user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	title text NOT NULL,
	status post_status NOT NULL DEFAULT 'draft',
	subtitle text,
	labels text[] NOT NULL DEFAULT '{}',
	codes text[] NOT NULL DEFAULT '{}',
	meta jsonb NOT NULL DEFAULT '{}'::jsonb,
	price numeric(10, 2) NOT NULL,
	bonus numeric(10, 2),
	duration interval NOT NULL,
	client_ip inet NOT NULL,
	mac macaddr NOT NULL,
	created_at timestamptz NOT NULL
);

CREATE TABLE tags (
	id uuid PRIMARY KEY,
	name text NOT NULL UNIQUE
);

CREATE TABLE post_tags (
	post_id uuid NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
	tag_id uuid NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
	PRIMARY KEY (post_id, tag_id)
);
`

// testUserCols defines typed columns for testUser queries.
var testUserCols = struct {
	ID    column.UUIDColumn[testUser]
	Email column.StringColumn[testUser, string]
	Name  column.StringColumn[testUser, string]
}{
	ID: column.UUIDColumn[testUser]{
		Column: column.Column[testUser, uuid.UUID]{Name: "id"},
	},
	Email: column.StringColumn[testUser, string]{
		Column: column.Column[testUser, string]{Name: "email"},
	},
	Name: column.StringColumn[testUser, string]{
		Column: column.Column[testUser, string]{Name: "name"},
	},
}

// testPostCols defines typed columns for testPost queries.
var testPostCols = struct {
	ID        column.UUIDColumn[testPost]
	UserID    column.UUIDColumn[testPost]
	Title     column.StringColumn[testPost, string]
	Status    column.StringColumn[testPost, testStatus]
	Subtitle  column.Column[testPost, *string]
	Labels    column.ArrayColumn[testPost, string]
	Codes     column.ArrayColumn[testPost, string]
	Meta      column.JSONColumn[testPost, []byte]
	Price     column.DecimalColumn[testPost, pgtype.Numeric]
	Bonus     column.Column[testPost, *pgtype.Numeric]
	Duration  column.Column[testPost, pgtype.Interval]
	ClientIP  column.Column[testPost, netip.Addr]
	MAC       column.Column[testPost, net.HardwareAddr]
	CreatedAt column.TimestampColumn[testPost, time.Time]
}{
	ID: column.UUIDColumn[testPost]{
		Column: column.Column[testPost, uuid.UUID]{Name: "id"},
	},
	UserID: column.UUIDColumn[testPost]{
		Column: column.Column[testPost, uuid.UUID]{Name: "user_id"},
	},
	Title: column.StringColumn[testPost, string]{
		Column: column.Column[testPost, string]{Name: "title"},
	},
	Status: column.StringColumn[testPost, testStatus]{
		Column: column.Column[testPost, testStatus]{Name: "status"},
	},
	Subtitle: column.Column[testPost, *string]{Name: "subtitle"},
	Labels: column.ArrayColumn[testPost, string]{
		Column: column.Column[testPost, []string]{Name: "labels"},
	},
	Codes: column.ArrayColumn[testPost, string]{
		Column: column.Column[testPost, []string]{Name: "codes"},
	},
	Meta: column.JSONColumn[testPost, []byte]{
		Column: column.Column[testPost, []byte]{Name: "meta"},
	},
	Price: column.DecimalColumn[testPost, pgtype.Numeric]{
		Column: column.Column[testPost, pgtype.Numeric]{Name: "price"},
	},
	Bonus:    column.Column[testPost, *pgtype.Numeric]{Name: "bonus"},
	Duration: column.Column[testPost, pgtype.Interval]{Name: "duration"},
	ClientIP: column.Column[testPost, netip.Addr]{Name: "client_ip"},
	MAC:      column.Column[testPost, net.HardwareAddr]{Name: "mac"},
	CreatedAt: column.TimestampColumn[testPost, time.Time]{
		Column: column.Column[testPost, time.Time]{Name: "created_at"},
	},
}

// testTagCols defines typed columns for testTag queries.
var testTagCols = struct {
	ID   column.UUIDColumn[testTag]
	Name column.StringColumn[testTag, string]
}{
	ID: column.UUIDColumn[testTag]{
		Column: column.Column[testTag, uuid.UUID]{Name: "id"},
	},
	Name: column.StringColumn[testTag, string]{
		Column: column.Column[testTag, string]{Name: "name"},
	},
}

// testPostAuthorRel defines the BelongsTo relation from testPost to testUser.
var testPostAuthorRel = relation.BelongsTo[testPost, testUser, testUserMutator]{
	Relation: relation.Relation[testPost, testUser, testUserMutator]{
		ForeignKeyColumns: []contract.Column[testUser]{testUserCols.ID},
		ChildQueryFactory: newTestUserQuery,
		LocalKeyExtractor: func(p *testPost) any { return p.UserID },
		ForeignKeyExtractor: func(u *testUser) any {
			return u.ID
		},
		Hydrator: func(p *testPost, authors []testUser) {
			if len(authors) > 0 {
				p.Author = &authors[0]
			}
		},
	},
}

// testPostTagsRel defines the BelongsToMany relation via public.post_tags.
var testPostTagsRel = relation.BelongsToMany[
	testPost, testTag, testTagMutator,
]{
	PivotSchema:             "public",
	PivotTable:              "post_tags",
	PivotForeignKeyToParent: "post_id",
	PivotForeignKeyToChild:  "tag_id",
	ChildForeignKeyColumn:   testTagCols.ID,
	ChildQueryFactory:       newTestTagQuery,
	LocalKeyExtractor:       func(p *testPost) any { return p.ID },
	ChildKeyExtractor:       func(tag *testTag) any { return tag.ID },
	Hydrator: func(p *testPost, tags []testTag) {
		ptrs := make([]*testTag, len(tags))
		for i := range tags {
			ptrs[i] = &tags[i]
		}
		p.Tags = ptrs
	},
}

func TestMain(m *testing.M) {
	ctxTimeout, cancel := context.WithTimeout(
		context.Background(), 2*time.Minute,
	)
	defer cancel()

	container, err := tcpostgres.Run(
		ctxTimeout, testPGImage, tcpostgres.WithDatabase("testdb"),
		tcpostgres.WithUsername("user"), tcpostgres.WithPassword("password"),
		testcontainers.WithWaitStrategy(
			wait.ForLog(
				"database system is ready to accept connections",
			).WithOccurrence(2).WithStartupTimeout(60*time.Second),
		),
	)
	if err == nil {
		err = setupTemplateDatabase(ctxTimeout, container)
		if err != nil {
			_ = container.Terminate(ctxTimeout)
			container = nil
		}
	}

	testPGContainer = container
	code := m.Run()
	if testPGContainer != nil {
		ctxStop, cancelStop := context.WithTimeout(
			context.Background(), 15*time.Second,
		)
		defer cancelStop()
		_ = testPGContainer.Terminate(ctxStop)
	}
	os.Exit(code)
}

// ScanRow scans the first column into s.First to test pgx.RowScanner support.
func (s *testRowScanner) ScanRow(rows pgx.Rows) error {
	return rows.Scan(&s.First)
}

// Schemes returns the URL schemes handled by stubDriver.
func (d *stubDriver) Schemes() []string {
	return []string{"stub"}
}

// Open returns an in-memory *sql.DB backed by stubConnector.
func (d *stubDriver) Open(cfg db.Config) (*sql.DB, db.Dialect, error) {
	conn := &stubConnector{
		columns: d.columns, colTypes: d.colTypes, rows: d.rows,
	}
	return sql.OpenDB(cfg.WrapConnector(conn)), db.Postgres, nil
}

// Failure classifies stubDriver errors as OtherFailure.
func (d *stubDriver) Failure(_ error) db.Failure {
	return db.OtherFailure
}

// Code returns an empty error code for stubDriver.
func (d *stubDriver) Code(_ error) string {
	return ""
}

// Open implements database/sql/driver.Driver.
func (c *stubConnector) Open(_ string) (sqldriver.Conn, error) {
	return &stubConn{
		columns: c.columns, colTypes: c.colTypes, rows: c.rows,
	}, nil
}

// Connect implements database/sql/driver.Connector.
func (c *stubConnector) Connect(_ context.Context) (sqldriver.Conn, error) {
	return &stubConn{
		columns: c.columns, colTypes: c.colTypes, rows: c.rows,
	}, nil
}

// Driver implements database/sql/driver.Connector.
func (c *stubConnector) Driver() sqldriver.Driver {
	return c
}

// Prepare returns an error because stubConn uses QueryContext directly.
func (c *stubConn) Prepare(_ string) (sqldriver.Stmt, error) {
	return nil, errors.New("stub prepare unsupported")
}

// Close closes the stub connection.
func (c *stubConn) Close() error {
	return nil
}

// Begin starts a no-op stub transaction for db.Transaction replayRows tests.
func (c *stubConn) Begin() (sqldriver.Tx, error) {
	return stubTx{}, nil
}

// BeginTx starts a no-op stub transaction for db.Transaction replayRows tests.
func (c *stubConn) BeginTx(
	_ context.Context, _ sqldriver.TxOptions,
) (sqldriver.Tx, error) {
	return stubTx{}, nil
}

// Commit commits the stub transaction.
func (t stubTx) Commit() error {
	return nil
}

// Rollback rolls back the stub transaction.
func (t stubTx) Rollback() error {
	return nil
}

// QueryContext returns stubRows for unit tests.
func (c *stubConn) QueryContext(
	_ context.Context, _ string, _ []sqldriver.NamedValue,
) (sqldriver.Rows, error) {
	return &stubRows{
		columns: c.columns, colTypes: c.colTypes, rows: c.rows,
	}, nil
}

// ExecContext returns one affected row on stubConn.
func (c *stubConn) ExecContext(
	_ context.Context, _ string, _ []sqldriver.NamedValue,
) (sqldriver.Result, error) {
	return sqldriver.RowsAffected(1), nil
}

// Columns returns the stub column names.
func (r *stubRows) Columns() []string {
	return r.columns
}

// ColumnTypeDatabaseTypeName returns configured colTypes[index] or "".
func (r *stubRows) ColumnTypeDatabaseTypeName(index int) string {
	if index < 0 || index >= len(r.colTypes) {
		return ""
	}
	return r.colTypes[index]
}

// Close closes the stub rows.
func (r *stubRows) Close() error {
	return nil
}

// Next copies the next row into dest or returns io.EOF.
func (r *stubRows) Next(dest []sqldriver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

// setupTemplateDatabase initializes the template database with testSchemaDDL.
func setupTemplateDatabase(
	ctx context.Context, container *tcpostgres.PostgresContainer,
) error {
	rawConn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return err
	}

	adminURL, err := url.Parse(rawConn)
	if err != nil {
		return err
	}
	adminURL.Path = "/postgres"

	adminConn, err := db.Open(
		db.Config{URL: adminURL.String(), MaxConnections: 2}, postgres.Driver,
	)
	if err != nil {
		return err
	}
	defer func() { _ = adminConn.Close() }()

	safeName := pgx.Identifier{testTemplateDBName}.Sanitize()
	_, err = adminConn.ExecContext(ctx, "CREATE DATABASE "+safeName)
	if err != nil {
		return err
	}

	tplURL, err := url.Parse(rawConn)
	if err != nil {
		return err
	}
	tplURL.Path = "/" + testTemplateDBName

	tplConn, err := db.Open(
		db.Config{URL: tplURL.String(), MaxConnections: 2}, postgres.Driver,
	)
	if err != nil {
		return err
	}

	_, err = tplConn.Unprepared(ctx, testSchemaDDL)
	closeErr := tplConn.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}

	_, err = adminConn.ExecContext(
		ctx, "ALTER DATABASE "+safeName+" IS_TEMPLATE = true",
	)
	return err
}

// setupIsolatedDB clones the test template DB into an isolated *db.DB.
func setupIsolatedDB(
	t *testing.T, ctx context.Context, listener db.Listener,
) (*db.DB, func()) {
	t.Helper()
	if testPGContainer == nil {
		t.Skip("docker postgres container unavailable")
	}

	rawConn, err := testPGContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	adminURL, err := url.Parse(rawConn)
	require.NoError(t, err)
	adminURL.Path = "/postgres"

	adminConn, err := db.Open(
		db.Config{URL: adminURL.String(), MaxConnections: 2}, postgres.Driver,
	)
	require.NoError(t, err)
	defer func() { _ = adminConn.Close() }()

	hash := md5.Sum([]byte(t.Name()))
	dbName := fmt.Sprintf("test_adapter_%s", hex.EncodeToString(hash[:]))
	safeDB := pgx.Identifier{dbName}.Sanitize()
	safeTpl := pgx.Identifier{testTemplateDBName}.Sanitize()
	createQ := fmt.Sprintf(
		"CREATE DATABASE %s WITH TEMPLATE %s", safeDB, safeTpl,
	)
	_, err = adminConn.ExecContext(ctx, createQ)
	require.NoError(t, err)

	targetURL, err := url.Parse(rawConn)
	require.NoError(t, err)
	targetURL.Path = "/" + dbName

	conn, err := db.Open(
		db.Config{
			URL:            targetURL.String(),
			MaxConnections: 4,
			Listener:       listener,
		},
		postgres.Driver,
	)
	require.NoError(t, err)

	adminStr := adminURL.String()
	cleanup := func() {
		_ = conn.Close()
		ctxDrop, cancelDrop := context.WithTimeout(
			context.Background(), 10*time.Second,
		)
		defer cancelDrop()

		dropConn, dropErr := db.Open(
			db.Config{URL: adminStr, MaxConnections: 1}, postgres.Driver,
		)
		if dropErr == nil {
			defer func() { _ = dropConn.Close() }()
			_, _ = dropConn.ExecContext(
				ctxDrop, "DROP DATABASE IF EXISTS "+safeDB+" WITH (FORCE)",
			)
		}
	}
	return conn, cleanup
}

// newTestUserQuery constructs an orm.QueryBuilder for testUser.
func newTestUserQuery(
	conn contract.DB,
) *orm.QueryBuilder[testUser, testUserMutator] {
	return orm.NewQueryBuilder[testUser, testUserMutator](
		conn, grammar.NewPostgresGrammar(),
		contract.TableMetadata[testUser]{
			SchemaName: "public",
			TableName:  "users",
			DefaultColumns: []contract.Column[testUser]{
				testUserCols.ID, testUserCols.Email, testUserCols.Name,
			},
		},
		func(m *testUser, cols []string) []any {
			ptrs := make([]any, len(cols))
			for i, col := range cols {
				switch col {
				case "id":
					ptrs[i] = &m.ID
				case "email":
					ptrs[i] = &m.Email
				case "name":
					ptrs[i] = &m.Name
				default:
					var discard any
					ptrs[i] = &discard
				}
			}
			return ptrs
		},
		func(mut *testUserMutator) ([]string, []any) {
			var cols []string
			var vals []any
			if mut.ID.IsSet {
				cols = append(cols, "id")
				vals = append(vals, mut.ID.Value)
			}
			if mut.Email.IsSet {
				cols = append(cols, "email")
				vals = append(vals, mut.Email.Value)
			}
			if mut.Name.IsSet {
				cols = append(cols, "name")
				vals = append(vals, mut.Name.Value)
			}
			return cols, vals
		},
	)
}

// newTestPostQuery constructs an orm.QueryBuilder for testPost.
func newTestPostQuery(
	conn contract.DB,
) *orm.QueryBuilder[testPost, testPostMutator] {
	return orm.NewQueryBuilder[testPost, testPostMutator](
		conn, grammar.NewPostgresGrammar(),
		contract.TableMetadata[testPost]{
			SchemaName: "public",
			TableName:  "posts",
			DefaultColumns: []contract.Column[testPost]{
				testPostCols.ID, testPostCols.UserID, testPostCols.Title,
				testPostCols.Status, testPostCols.Subtitle, testPostCols.Labels,
				testPostCols.Codes, testPostCols.Meta, testPostCols.Price,
				testPostCols.Bonus, testPostCols.Duration,
				testPostCols.ClientIP, testPostCols.MAC, testPostCols.CreatedAt,
			},
		},
		func(m *testPost, cols []string) []any {
			ptrs := make([]any, len(cols))
			for i, col := range cols {
				switch col {
				case "id":
					ptrs[i] = &m.ID
				case "user_id":
					ptrs[i] = &m.UserID
				case "title":
					ptrs[i] = &m.Title
				case "status":
					ptrs[i] = &m.Status
				case "subtitle":
					ptrs[i] = &m.Subtitle
				case "labels":
					ptrs[i] = &m.Labels
				case "codes":
					ptrs[i] = &m.Codes
				case "meta":
					ptrs[i] = &m.Meta
				case "price":
					ptrs[i] = &m.Price
				case "bonus":
					ptrs[i] = &m.Bonus
				case "duration":
					ptrs[i] = &m.Duration
				case "client_ip":
					ptrs[i] = &m.ClientIP
				case "mac":
					ptrs[i] = &m.MAC
				case "created_at":
					ptrs[i] = &m.CreatedAt
				default:
					var discard any
					ptrs[i] = &discard
				}
			}
			return ptrs
		},
		func(mut *testPostMutator) ([]string, []any) {
			var cols []string
			var vals []any
			if mut.ID.IsSet {
				cols = append(cols, "id")
				vals = append(vals, mut.ID.Value)
			}
			if mut.UserID.IsSet {
				cols = append(cols, "user_id")
				vals = append(vals, mut.UserID.Value)
			}
			if mut.Title.IsSet {
				cols = append(cols, "title")
				vals = append(vals, mut.Title.Value)
			}
			if mut.Status.IsSet {
				cols = append(cols, "status")
				vals = append(vals, mut.Status.Value)
			}
			if mut.Subtitle.IsSet {
				cols = append(cols, "subtitle")
				vals = append(vals, mut.Subtitle.Value)
			}
			if mut.Labels.IsSet {
				cols = append(cols, "labels")
				vals = append(vals, mut.Labels.Value)
			}
			if mut.Codes.IsSet {
				cols = append(cols, "codes")
				vals = append(vals, mut.Codes.Value)
			}
			if mut.Meta.IsSet {
				cols = append(cols, "meta")
				vals = append(vals, mut.Meta.Value)
			}
			if mut.Price.IsSet {
				cols = append(cols, "price")
				vals = append(vals, mut.Price.Value)
			}
			if mut.Bonus.IsSet {
				cols = append(cols, "bonus")
				vals = append(vals, mut.Bonus.Value)
			}
			if mut.Duration.IsSet {
				cols = append(cols, "duration")
				vals = append(vals, mut.Duration.Value)
			}
			if mut.ClientIP.IsSet {
				cols = append(cols, "client_ip")
				vals = append(vals, mut.ClientIP.Value)
			}
			if mut.MAC.IsSet {
				cols = append(cols, "mac")
				vals = append(vals, mut.MAC.Value)
			}
			if mut.CreatedAt.IsSet {
				cols = append(cols, "created_at")
				vals = append(vals, mut.CreatedAt.Value)
			}
			return cols, vals
		},
	)
}

// newTestTagQuery constructs an orm.QueryBuilder for testTag.
func newTestTagQuery(
	conn contract.DB,
) *orm.QueryBuilder[testTag, testTagMutator] {
	return orm.NewQueryBuilder[testTag, testTagMutator](
		conn, grammar.NewPostgresGrammar(),
		contract.TableMetadata[testTag]{
			SchemaName: "public",
			TableName:  "tags",
			DefaultColumns: []contract.Column[testTag]{
				testTagCols.ID, testTagCols.Name,
			},
		},
		func(m *testTag, cols []string) []any {
			ptrs := make([]any, len(cols))
			for i, col := range cols {
				switch col {
				case "id":
					ptrs[i] = &m.ID
				case "name":
					ptrs[i] = &m.Name
				default:
					var discard any
					ptrs[i] = &discard
				}
			}
			return ptrs
		},
		func(mut *testTagMutator) ([]string, []any) {
			var cols []string
			var vals []any
			if mut.ID.IsSet {
				cols = append(cols, "id")
				vals = append(vals, mut.ID.Value)
			}
			if mut.Name.IsSet {
				cols = append(cols, "name")
				vals = append(vals, mut.Name.Value)
			}
			return cols, vals
		},
	)
}

// parseTestNumeric parses a decimal string into pgtype.Numeric for tests.
func parseTestNumeric(t *testing.T, s string) pgtype.Numeric {
	t.Helper()
	var n pgtype.Numeric
	require.NoError(t, n.Scan(s))
	return n
}
