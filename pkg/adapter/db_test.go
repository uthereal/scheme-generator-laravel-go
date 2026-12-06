package adapter_test

import (
	"context"
	sqldriver "database/sql/driver"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"go.laravel.com/db"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/adapter"
)

func TestFrom(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
	}{
		{name: "extracts db from context"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()
			require.NoError(t, ctxTimeout.Err())

			unavail := db.Unavailable(errors.New("down"))
			adapted := adapter.From(unavail.Context(ctxTimeout))
			assert.NotNil(t, adapted)
		})
	}
}

func TestWrap(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
	}{
		{name: "wraps non-nil db"},
	}

	errTests := []struct {
		name string
		run  func(ctx context.Context, conn contract.DB) error
	}{
		{
			name: "exec on nil db",
			run: func(ctx context.Context, conn contract.DB) error {
				_, err := conn.Exec(ctx, "SELECT 1")
				return err
			},
		},
		{
			name: "query on nil db",
			run: func(ctx context.Context, conn contract.DB) error {
				_, err := conn.Query(ctx, "SELECT 1")
				return err
			},
		},
		{
			name: "query row on nil db",
			run: func(ctx context.Context, conn contract.DB) error {
				var out int
				return conn.QueryRow(ctx, "SELECT 1").Scan(&out)
			},
		},
		{
			name: "begin on nil db",
			run: func(ctx context.Context, conn contract.DB) error {
				_, err := conn.Begin(ctx)
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()
			require.NoError(t, ctxTimeout.Err())

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{columns: []string{"id"}},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			assert.NotNil(t, adapter.Wrap(conn))
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			err := tt.run(ctxTimeout, adapter.Wrap(nil))
			require.Error(t, err)
			assert.ErrorIs(t, err, adapter.ErrNilDB)
		})
	}
}

func TestDB_Exec(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		sql     string
		wantTag string
	}{
		{
			name:    "insert command tag",
			sql:     "INSERT INTO users (id) VALUES ($1)",
			wantTag: "INSERT 0 1",
		},
		{
			name:    "update command tag",
			sql:     "UPDATE users SET name = $1",
			wantTag: "UPDATE 1",
		},
		{
			name:    "delete command tag",
			sql:     "DELETE FROM users",
			wantTag: "DELETE 1",
		},
		{
			name:    "select command tag",
			sql:     "SELECT 1",
			wantTag: "SELECT 1",
		},
		{
			name:    "generic command tag",
			sql:     "CREATE TABLE t (id int)",
			wantTag: "EXEC 1",
		},
		{
			name:    "empty query command tag",
			sql:     "   ",
			wantTag: "EXEC 1",
		},
	}

	errTests := []struct {
		name    string
		conn    *db.DB
		wantErr error
	}{
		{
			name:    "nil db returns ErrNilDB",
			conn:    nil,
			wantErr: adapter.ErrNilDB,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()
			require.NoError(t, ctxTimeout.Err())

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{columns: []string{"id"}},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			tag, err := adapter.Wrap(conn).Exec(ctxTimeout, tt.sql)
			require.NoError(t, err)
			assert.Equal(t, tt.wantTag, tag.String())
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()
			require.NoError(t, ctxTimeout.Err())

			_, err := adapter.Wrap(tt.conn).Exec(ctxTimeout, "SELECT 1")
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestDB_Query(t *testing.T) {
	t.Parallel()

	// Explicit proof: this E2E suite executes sequential stateful PostgreSQL
	// operations (INSERT, UNNEST bulk insert, RETURNING, typed scans, eager
	// loading across BelongsTo/BelongsToMany, and query logging) on one
	// isolated database instance, which cannot be represented as independent
	// stateless table rows.
	ctxTimeout, cancel := context.WithTimeout(
		context.Background(), 30*time.Second,
	)
	defer cancel()

	var mu sync.Mutex
	var loggedSQL []string
	listener := func(_ context.Context, q db.ExecutedQuery) {
		mu.Lock()
		defer mu.Unlock()
		loggedSQL = append(loggedSQL, q.SQL)
	}

	conn, cleanup := setupIsolatedDB(t, ctxTimeout, listener)
	defer cleanup()

	ctx := conn.Context(ctxTimeout)
	userID := uuid.New()
	post1ID := uuid.New()
	post2ID := uuid.New()
	tag1ID := uuid.New()
	tag2ID := uuid.New()
	now := time.Now().UTC().Truncate(time.Microsecond)
	subtitle := "Subheading"
	mac := net.HardwareAddr{0x02, 0x42, 0xac, 0x11, 0x00, 0x02}
	ip := netip.MustParseAddr("10.20.30.40")
	price := parseTestNumeric(t, "19.99")
	bonus := parseTestNumeric(t, "5.00")
	interval := pgtype.Interval{Microseconds: 90 * 1e6, Valid: true}

	insertedUser, err := newTestUserQuery(adapter.From(ctx)).InsertReturning(
		ctx, testUserMutator{
			ID:    contract.Set[uuid.UUID]{IsSet: true, Value: userID},
			Email: contract.Set[string]{IsSet: true, Value: "alice@example.com"},
			Name:  contract.Set[string]{IsSet: true, Value: "Alice"},
		},
	)
	require.NoError(t, err)
	assert.Equal(t, userID, insertedUser.ID)
	assert.Equal(t, "alice@example.com", insertedUser.Email)

	n, err := newTestPostQuery(adapter.From(ctx)).InsertMany(
		ctx, []testPostMutator{
			{
				ID:        contract.Set[uuid.UUID]{IsSet: true, Value: post1ID},
				UserID:    contract.Set[uuid.UUID]{IsSet: true, Value: userID},
				Title:     contract.Set[string]{IsSet: true, Value: "First Post"},
				Status:    contract.Set[testStatus]{IsSet: true, Value: testStatusActive},
				Subtitle:  contract.Set[*string]{IsSet: true, Value: &subtitle},
				Labels:    contract.Set[[]string]{IsSet: true, Value: []string{"go", "laravel"}},
				Codes:     contract.Set[[]string]{IsSet: true, Value: []string{"c1", "c2"}},
				Meta:      contract.Set[json.RawMessage]{IsSet: true, Value: json.RawMessage(`{"featured":true}`)},
				Price:     contract.Set[pgtype.Numeric]{IsSet: true, Value: price},
				Bonus:     contract.Set[*pgtype.Numeric]{IsSet: true, Value: &bonus},
				Duration:  contract.Set[pgtype.Interval]{IsSet: true, Value: interval},
				ClientIP:  contract.Set[netip.Addr]{IsSet: true, Value: ip},
				MAC:       contract.Set[net.HardwareAddr]{IsSet: true, Value: mac},
				CreatedAt: contract.Set[time.Time]{IsSet: true, Value: now},
			},
			{
				ID:        contract.Set[uuid.UUID]{IsSet: true, Value: post2ID},
				UserID:    contract.Set[uuid.UUID]{IsSet: true, Value: userID},
				Title:     contract.Set[string]{IsSet: true, Value: "Second Post"},
				Status:    contract.Set[testStatus]{IsSet: true, Value: testStatusDraft},
				Labels:    contract.Set[[]string]{IsSet: true, Value: []string{"orm"}},
				Codes:     contract.Set[[]string]{IsSet: true, Value: []string{"c3"}},
				Meta:      contract.Set[json.RawMessage]{IsSet: true, Value: json.RawMessage(`{"featured":false}`)},
				Price:     contract.Set[pgtype.Numeric]{IsSet: true, Value: price},
				Duration:  contract.Set[pgtype.Interval]{IsSet: true, Value: interval},
				ClientIP:  contract.Set[netip.Addr]{IsSet: true, Value: ip},
				MAC:       contract.Set[net.HardwareAddr]{IsSet: true, Value: mac},
				CreatedAt: contract.Set[time.Time]{IsSet: true, Value: now},
			},
		},
	)
	require.NoError(t, err)
	assert.Equal(t, int64(2), n)

	_, err = newTestTagQuery(adapter.From(ctx)).InsertMany(
		ctx, []testTagMutator{
			{
				ID:   contract.Set[uuid.UUID]{IsSet: true, Value: tag1ID},
				Name: contract.Set[string]{IsSet: true, Value: "postgres"},
			},
			{
				ID:   contract.Set[uuid.UUID]{IsSet: true, Value: tag2ID},
				Name: contract.Set[string]{IsSet: true, Value: "scheme"},
			},
		},
	)
	require.NoError(t, err)

	_, err = conn.Exec(
		ctx, "INSERT INTO post_tags (post_id, tag_id) VALUES (?, ?), (?, ?)",
		post1ID, tag1ID, post1ID, tag2ID,
	)
	require.NoError(t, err)

	posts, err := newTestPostQuery(adapter.From(ctx)).
		With(testPostAuthorRel, testPostTagsRel).
		OrderBy(testPostCols.Title.Asc()).
		Get(ctx)
	require.NoError(t, err)
	require.Len(t, posts, 2)

	first := posts[0]
	assert.Equal(t, post1ID, first.ID)
	assert.Equal(t, testStatusActive, first.Status)
	require.NotNil(t, first.Subtitle)
	assert.Equal(t, subtitle, *first.Subtitle)
	assert.Equal(t, []string{"go", "laravel"}, first.Labels)
	assert.Equal(t, []string{"c1", "c2"}, first.Codes)
	assert.JSONEq(t, `{"featured":true}`, string(first.Meta))
	assert.Equal(t, ip, first.ClientIP)
	assert.Equal(t, mac, first.MAC)
	assert.Equal(t, now, first.CreatedAt.UTC().Truncate(time.Microsecond))
	assert.Nil(t, posts[1].Subtitle)
	assert.Nil(t, posts[1].Bonus)
	require.NotNil(t, first.Author)
	assert.Equal(t, "Alice", first.Author.Name)
	assert.Len(t, first.Tags, 2)

	mu.Lock()
	assert.NotEmpty(t, loggedSQL)
	mu.Unlock()
}

func TestDB_QueryRow(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		rows [][]sqldriver.Value
		want string
	}{
		{
			name: "scans single row",
			rows: [][]sqldriver.Value{{"alpha"}},
			want: "alpha",
		},
	}

	errTests := []struct {
		name    string
		nilDB   bool
		rows    [][]sqldriver.Value
		wantErr error
	}{
		{
			name:    "nil db returns ErrNilDB",
			nilDB:   true,
			wantErr: adapter.ErrNilDB,
		},
		{
			name:    "empty result returns pgx.ErrNoRows",
			rows:    [][]sqldriver.Value{},
			wantErr: pgx.ErrNoRows,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()
			require.NoError(t, ctxTimeout.Err())

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{columns: []string{"val"}, rows: tt.rows},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			var got string
			err = adapter.Wrap(conn).QueryRow(ctxTimeout, "SELECT 1").Scan(&got)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()
			require.NoError(t, ctxTimeout.Err())

			var rawConn *db.DB
			if !tt.nilDB {
				opened, err := db.Open(
					db.Config{URL: "stub://mem"},
					&stubDriver{columns: []string{"val"}, rows: tt.rows},
				)
				require.NoError(t, err)
				defer func() { _ = opened.Close() }()
				rawConn = opened
			}

			var got string
			err := adapter.Wrap(rawConn).
				QueryRow(ctxTimeout, "SELECT 1").
				Scan(&got)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestDB_Begin(t *testing.T) {
	t.Parallel()

	// Explicit proof: this E2E suite executes sequential stateful PostgreSQL
	// transaction steps (seed rows, read inside db.Transaction, savepoint
	// rollback on contract.ErrMultipleRowsAffected, outer rollback check)
	// on one isolated database, which cannot be modeled as stateless rows.
	ctxTimeout, cancel := context.WithTimeout(
		context.Background(), 30*time.Second,
	)
	defer cancel()

	conn, cleanup := setupIsolatedDB(t, ctxTimeout, nil)
	defer cleanup()

	ctx := conn.Context(ctxTimeout)
	userID := uuid.New()
	post1ID := uuid.New()
	post2ID := uuid.New()
	tagID := uuid.New()
	now := time.Now().UTC().Truncate(time.Microsecond)
	mac := net.HardwareAddr{0x02, 0x42, 0xac, 0x11, 0x00, 0x02}
	ip := netip.MustParseAddr("10.20.30.40")
	price := parseTestNumeric(t, "19.99")
	interval := pgtype.Interval{Microseconds: 90 * 1e6, Valid: true}

	_, err := newTestUserQuery(adapter.From(ctx)).InsertReturning(
		ctx, testUserMutator{
			ID:    contract.Set[uuid.UUID]{IsSet: true, Value: userID},
			Email: contract.Set[string]{IsSet: true, Value: "tx@example.com"},
			Name:  contract.Set[string]{IsSet: true, Value: "TxUser"},
		},
	)
	require.NoError(t, err)

	_, err = newTestPostQuery(adapter.From(ctx)).InsertMany(
		ctx, []testPostMutator{
			{
				ID:        contract.Set[uuid.UUID]{IsSet: true, Value: post1ID},
				UserID:    contract.Set[uuid.UUID]{IsSet: true, Value: userID},
				Title:     contract.Set[string]{IsSet: true, Value: "First Post"},
				Status:    contract.Set[testStatus]{IsSet: true, Value: testStatusActive},
				Labels:    contract.Set[[]string]{IsSet: true, Value: []string{"go"}},
				Codes:     contract.Set[[]string]{IsSet: true, Value: []string{"c1"}},
				Meta:      contract.Set[json.RawMessage]{IsSet: true, Value: json.RawMessage(`{}`)},
				Price:     contract.Set[pgtype.Numeric]{IsSet: true, Value: price},
				Duration:  contract.Set[pgtype.Interval]{IsSet: true, Value: interval},
				ClientIP:  contract.Set[netip.Addr]{IsSet: true, Value: ip},
				MAC:       contract.Set[net.HardwareAddr]{IsSet: true, Value: mac},
				CreatedAt: contract.Set[time.Time]{IsSet: true, Value: now},
			},
			{
				ID:        contract.Set[uuid.UUID]{IsSet: true, Value: post2ID},
				UserID:    contract.Set[uuid.UUID]{IsSet: true, Value: userID},
				Title:     contract.Set[string]{IsSet: true, Value: "Second Post"},
				Status:    contract.Set[testStatus]{IsSet: true, Value: testStatusDraft},
				Labels:    contract.Set[[]string]{IsSet: true, Value: []string{"orm"}},
				Codes:     contract.Set[[]string]{IsSet: true, Value: []string{"c2"}},
				Meta:      contract.Set[json.RawMessage]{IsSet: true, Value: json.RawMessage(`{}`)},
				Price:     contract.Set[pgtype.Numeric]{IsSet: true, Value: price},
				Duration:  contract.Set[pgtype.Interval]{IsSet: true, Value: interval},
				ClientIP:  contract.Set[netip.Addr]{IsSet: true, Value: ip},
				MAC:       contract.Set[net.HardwareAddr]{IsSet: true, Value: mac},
				CreatedAt: contract.Set[time.Time]{IsSet: true, Value: now},
			},
		},
	)
	require.NoError(t, err)

	_, err = newTestTagQuery(adapter.From(ctx)).Insert(ctx, testTagMutator{
		ID:   contract.Set[uuid.UUID]{IsSet: true, Value: tagID},
		Name: contract.Set[string]{IsSet: true, Value: "kept"},
	})
	require.NoError(t, err)

	err = db.Transaction(ctx, func(txCtx context.Context) error {
		postsInTx, txGetErr := newTestPostQuery(adapter.From(txCtx)).
			Where(testPostCols.ID.Eq(post1ID)).
			Get(txCtx)
		require.NoError(t, txGetErr)
		require.Len(t, postsInTx, 1)
		assert.Equal(t, []string{"go"}, postsInTx[0].Labels)

		updateErr := newTestPostQuery(adapter.From(txCtx)).
			Where(testPostCols.UserID.Eq(userID)).
			Update(txCtx, testPostMutator{
				Title: contract.Set[string]{IsSet: true, Value: "Overwrite All"},
			})
		require.Error(t, updateErr)
		assert.ErrorIs(t, updateErr, contract.ErrMultipleRowsAffected)

		ok, insErr := newTestTagQuery(adapter.From(txCtx)).Insert(
			txCtx, testTagMutator{
				ID:   contract.Set[uuid.UUID]{IsSet: true, Value: uuid.New()},
				Name: contract.Set[string]{IsSet: true, Value: "rolled-back"},
			},
		)
		require.NoError(t, insErr)
		assert.True(t, ok)
		return errors.New("abort outer transaction")
	})
	require.Error(t, err)

	tagCount, err := newTestTagQuery(adapter.From(ctx)).Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, uint64(1), tagCount)

	unchanged, err := newTestPostQuery(adapter.From(ctx)).
		Where(testPostCols.ID.Eq(post1ID)).
		First(ctx)
	require.NoError(t, err)
	assert.Equal(t, "First Post", unchanged.Title)
}
