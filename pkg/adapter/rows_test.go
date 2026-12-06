package adapter_test

import (
	"context"
	sqldriver "database/sql/driver"
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/db"

	"github.com/uthereal/scheme-generator-laravel-go/pkg/adapter"
)

func TestPGXRows_Scan(t *testing.T) {
	t.Parallel()

	id := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	mac := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	ip := netip.MustParseAddr("192.168.1.42")
	cidr := netip.MustParsePrefix("10.0.0.0/8")

	tests := []struct {
		name  string
		cols  []string
		row   []sqldriver.Value
		check func(t *testing.T, rows pgx.Rows)
	}{
		{
			name: "decodes replay rows with empty DatabaseTypeName",
			cols: []string{
				"ptr_nil", "ptr_val", "any_val", "mac_val", "bytes_val",
				"meta_map", "str_arr", "int_arr", "uuid_arr", "status", "ip",
				"cidr", "uid", "num",
			},
			row: []sqldriver.Value{
				nil, "hello", "dynamic", "00:11:22:33:44:55",
				[]byte(`{"k":1}`), []byte(`{"k":"v"}`), `{"a,b",NULL,"c"}`,
				`{10,20,30}`, `{550e8400-e29b-41d4-a716-446655440000}`,
				"active", "192.168.1.42", "10.0.0.0/8",
				"550e8400-e29b-41d4-a716-446655440000", "42.50",
			},
			check: func(t *testing.T, r pgx.Rows) {
				existing := "previous"
				ptrNil := &existing
				var ptrVal *string
				var anyVal any
				var macVal net.HardwareAddr
				var bytesVal []byte
				var metaMap map[string]any
				var strArr []*string
				var intArr []int64
				var uuidArr []uuid.UUID
				var status testStatus
				var gotIP netip.Addr
				var gotCIDR netip.Prefix
				var gotUID uuid.UUID
				var gotNum pgtype.Numeric

				assert.Nil(t, r.RawValues())
				assert.Nil(t, r.Conn())
				assert.Empty(t, r.CommandTag().String())
				assert.Len(t, r.FieldDescriptions(), 14)

				require.True(t, r.Next())
				err := r.Scan(
					&ptrNil, &ptrVal, &anyVal, &macVal, &bytesVal, &metaMap,
					&strArr, &intArr, &uuidArr, &status, &gotIP, &gotCIDR,
					&gotUID, &gotNum,
				)
				require.NoError(t, err)
				assert.Nil(t, ptrNil)
				require.NotNil(t, ptrVal)
				assert.Equal(t, "hello", *ptrVal)
				assert.Equal(t, "dynamic", anyVal)
				assert.Equal(t, mac, macVal)
				assert.JSONEq(t, `{"k":1}`, string(bytesVal))
				assert.Equal(t, map[string]any{"k": "v"}, metaMap)
				require.Len(t, strArr, 3)
				require.NotNil(t, strArr[0])
				assert.Equal(t, "a,b", *strArr[0])
				assert.Nil(t, strArr[1])
				require.NotNil(t, strArr[2])
				assert.Equal(t, "c", *strArr[2])
				assert.Equal(t, []int64{10, 20, 30}, intArr)
				assert.Equal(t, []uuid.UUID{id}, uuidArr)
				assert.Equal(t, testStatusActive, status)
				assert.Equal(t, ip, gotIP)
				assert.Equal(t, cidr, gotCIDR)
				assert.Equal(t, id, gotUID)
				assert.True(t, gotNum.Valid)
				assert.NoError(t, r.Err())
			},
		},
		{
			name: "single destination pgx.RowScanner",
			cols: []string{"first"},
			row:  []sqldriver.Value{"alpha"},
			check: func(t *testing.T, r pgx.Rows) {
				var rs testRowScanner
				require.True(t, r.Next())
				require.NoError(t, r.Scan(&rs))
				assert.Equal(t, "alpha", rs.First)
			},
		},
	}

	errTests := []struct {
		name string
		cols []string
		row  []sqldriver.Value
		scan func(r pgx.Rows) error
	}{
		{
			name: "null into non-nullable scalar",
			cols: []string{"name"},
			row:  []sqldriver.Value{nil},
			scan: func(r pgx.Rows) error {
				var s string
				require.True(t, r.Next())
				return r.Scan(&s)
			},
		},
		{
			name: "invalid mac address",
			cols: []string{"mac"},
			row:  []sqldriver.Value{"not-a-mac"},
			scan: func(r pgx.Rows) error {
				var m net.HardwareAddr
				require.True(t, r.Next())
				return r.Scan(&m)
			},
		},
		{
			name: "invalid postgres array literal",
			cols: []string{"arr"},
			row:  []sqldriver.Value{"not-an-array"},
			scan: func(r pgx.Rows) error {
				var arr []string
				require.True(t, r.Next())
				return r.Scan(&arr)
			},
		},
		{
			name: "destination count mismatch",
			cols: []string{"a", "b"},
			row:  []sqldriver.Value{"x", "y"},
			scan: func(r pgx.Rows) error {
				var only string
				require.True(t, r.Next())
				return r.Scan(&only)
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
				&stubDriver{
					columns: tt.cols,
					rows:    [][]sqldriver.Value{tt.row},
				},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			rows, err := adapter.Wrap(conn).Query(ctxTimeout, "SELECT 1")
			require.NoError(t, err)
			defer rows.Close()
			tt.check(t, rows)

			// Verify identical scan behavior inside db.Transaction.
			txErr := db.Transaction(
				conn.Context(ctxTimeout),
				func(txCtx context.Context) error {
					txRows, qErr := adapter.From(txCtx).Query(txCtx, "SELECT 1")
					require.NoError(t, qErr)
					defer txRows.Close()
					tt.check(t, txRows)
					return nil
				},
			)
			require.NoError(t, txErr)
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

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{
					columns: tt.cols,
					rows:    [][]sqldriver.Value{tt.row},
				},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			rows, err := adapter.Wrap(conn).Query(ctxTimeout, "SELECT 1")
			require.NoError(t, err)
			defer rows.Close()

			err = tt.scan(rows)
			require.Error(t, err)
		})
	}
}

func TestPGXRows_Values(t *testing.T) {
	t.Parallel()

	ts := time.Date(2026, 11, 10, 12, 0, 0, 0, time.UTC)
	rawBytea := []byte(`\x4142`)

	tests := []struct {
		name     string
		cols     []string
		colTypes []string
		row      []sqldriver.Value
		want     []any
	}{
		{
			name: "preserves bytea bytes and native scalar types",
			cols: []string{"raw", "ts", "flag", "cnt", "score", "nilcol"},
			colTypes: []string{
				"BYTEA", "TIMESTAMPTZ", "BOOL", "INT8", "FLOAT8", "TEXT",
			},
			row:  []sqldriver.Value{rawBytea, ts, true, int64(42), 3.5, nil},
			want: []any{rawBytea, ts, true, int64(42), 3.5, nil},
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
				&stubDriver{
					columns:  tt.cols,
					colTypes: tt.colTypes,
					rows:     [][]sqldriver.Value{tt.row},
				},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			rows, err := adapter.Wrap(conn).Query(ctxTimeout, "SELECT 1")
			require.NoError(t, err)
			defer rows.Close()

			require.True(t, rows.Next())
			vals, err := rows.Values()
			require.NoError(t, err)
			assert.Equal(t, tt.want, vals)
		})
	}
}

func TestPGXRow_Scan(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		val  string
	}{
		{name: "scans single scalar value", val: "row-ok"},
	}

	errTests := []struct {
		name    string
		wantErr error
	}{
		{name: "empty result returns pgx.ErrNoRows", wantErr: pgx.ErrNoRows},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{
					columns: []string{"val"},
					rows:    [][]sqldriver.Value{{tt.val}},
				},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			var got string
			err = adapter.Wrap(conn).QueryRow(ctxTimeout, "SELECT 1").Scan(&got)
			require.NoError(t, err)
			assert.Equal(t, tt.val, got)
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			conn, err := db.Open(
				db.Config{URL: "stub://mem"},
				&stubDriver{columns: []string{"val"}},
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			var got string
			err = adapter.Wrap(conn).QueryRow(ctxTimeout, "SELECT 1").Scan(&got)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
