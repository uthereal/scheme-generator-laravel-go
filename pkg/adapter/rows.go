package adapter

import (
	"cmp"
	"database/sql"
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

// pgxRows adapts *sql.Rows (including Laravel replayRows) to pgx.Rows.
type pgxRows struct {
	sqlRows  *sql.Rows
	typeMap  *pgtype.Map
	colNames []string
	colTypes []*sql.ColumnType
	err      error
	closed   bool
}

// pgxRow adapts a single-row *pgxRows result to pgx.Row.
type pgxRow struct {
	rows *pgxRows
	err  error
}

// newPGXRows constructs a pgxRows wrapper around sqlRows.
func newPGXRows(sqlRows *sql.Rows) *pgxRows {
	colNames, colErr := sqlRows.Columns()
	colTypes, typeErr := sqlRows.ColumnTypes()
	if len(colNames) == 0 && typeErr == nil && len(colTypes) > 0 {
		colNames = make([]string, len(colTypes))
		for i, ct := range colTypes {
			colNames[i] = ct.Name()
		}
	}

	return &pgxRows{
		sqlRows:  sqlRows,
		typeMap:  pgtype.NewMap(),
		colNames: colNames,
		colTypes: colTypes,
		err:      colErr,
	}
}

// Close closes the underlying *sql.Rows.
func (r *pgxRows) Close() {
	if r.closed {
		return
	}
	r.closed = true
	if r.sqlRows != nil {
		closeErr := r.sqlRows.Close()
		if r.err == nil {
			r.err = closeErr
		}
	}
}

// Err returns the first scan or row iteration error encountered.
func (r *pgxRows) Err() error {
	if r.sqlRows == nil {
		return r.err
	}
	return cmp.Or(r.err, r.sqlRows.Err())
}

// CommandTag returns an empty CommandTag for *sql.Rows results.
func (r *pgxRows) CommandTag() pgconn.CommandTag {
	return pgconn.CommandTag{}
}

// FieldDescriptions builds pgconn.FieldDescription metadata for each column.
func (r *pgxRows) FieldDescriptions() []pgconn.FieldDescription {
	count := max(len(r.colTypes), len(r.colNames))
	fields := make([]pgconn.FieldDescription, count)
	for i := range count {
		if i < len(r.colNames) {
			fields[i].Name = r.colNames[i]
		}
		if i < len(r.colTypes) {
			fields[i].Name = r.colTypes[i].Name()
			dbType := strings.ToLower(r.colTypes[i].DatabaseTypeName())
			if dbType != "" {
				dt, ok := r.typeMap.TypeForName(dbType)
				if ok {
					fields[i].DataTypeOID = dt.OID
				}
			}
		}
		fields[i].Format = pgtype.TextFormatCode
	}
	return fields
}

// Next advances to the next row, closing rows when iteration completes.
func (r *pgxRows) Next() bool {
	if r.closed || r.err != nil || r.sqlRows == nil {
		return false
	}
	if !r.sqlRows.Next() {
		r.Close()
		return false
	}
	return true
}

// Scan reads the current row into dest using pgtype and Go type decoders.
func (r *pgxRows) Scan(dest ...any) error {
	if r.err != nil {
		r.Close()
		return r.err
	}
	if len(dest) == 1 {
		rowScanner, isRowScanner := dest[0].(pgx.RowScanner)
		if isRowScanner {
			return rowScanner.ScanRow(r)
		}
	}
	if len(dest) != len(r.colNames) {
		err := fmt.Errorf(
			"cannot scan %d columns into %d destinations",
			len(r.colNames), len(dest),
		)
		r.err = err
		r.Close()
		return err
	}

	rawVals := make([]any, len(r.colNames))
	rawDests := make([]any, len(r.colNames))
	for i := range rawVals {
		rawDests[i] = &rawVals[i]
	}

	err := r.sqlRows.Scan(rawDests...)
	if err != nil {
		r.err = err
		r.Close()
		return err
	}

	for i := range dest {
		dbTypeName := r.columnTypeName(i)
		err = decodeColumn(r.typeMap, dbTypeName, rawVals[i], dest[i])
		if err != nil {
			r.err = fmt.Errorf("failed to scan column %d -> %w", i, err)
			r.Close()
			return r.err
		}
	}
	return nil
}

// Values returns the decoded values for the current row.
func (r *pgxRows) Values() ([]any, error) {
	if r.err != nil {
		return nil, r.err
	}

	rawVals := make([]any, len(r.colNames))
	rawDests := make([]any, len(r.colNames))
	for i := range rawVals {
		rawDests[i] = &rawVals[i]
	}

	err := r.sqlRows.Scan(rawDests...)
	if err != nil {
		r.err = err
		r.Close()
		return nil, err
	}

	decoded := make([]any, len(rawVals))
	for i, raw := range rawVals {
		if raw == nil {
			continue
		}
		switch v := raw.(type) {
		case time.Time, bool, int64, float64:
			decoded[i] = v
			continue
		}
		dbTypeName := r.columnTypeName(i)
		b, isBytes := raw.([]byte)
		if isBytes && strings.EqualFold(dbTypeName, "bytea") {
			decoded[i] = slices.Clone(b)
			continue
		}
		dt, ok := r.typeMap.TypeForName(strings.ToLower(dbTypeName))
		if !ok {
			decoded[i] = raw
			continue
		}
		var out any
		scanErr := r.typeMap.Scan(
			dt.OID, pgtype.TextFormatCode, rawToBytes(raw), &out,
		)
		if scanErr != nil {
			decoded[i] = raw
			continue
		}
		decoded[i] = out
	}
	return decoded, nil
}

// RawValues returns nil because database/sql does not expose raw wire slices.
func (r *pgxRows) RawValues() [][]byte {
	return nil
}

// Conn returns nil because *sql.Rows does not expose a *pgx.Conn.
func (r *pgxRows) Conn() *pgx.Conn {
	return nil
}

// TypeMap returns the pgtype.Map associated with this result set.
func (r *pgxRows) TypeMap() *pgtype.Map {
	return r.typeMap
}

// columnTypeName returns the column's database type name, or "" when absent.
func (r *pgxRows) columnTypeName(index int) string {
	if index < 0 || index >= len(r.colTypes) {
		return ""
	}
	return r.colTypes[index].DatabaseTypeName()
}

// Scan reads the single row into dest, returning pgx.ErrNoRows when empty.
func (r *pgxRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	defer r.rows.Close()

	if !r.rows.Next() {
		rowErr := r.rows.Err()
		if rowErr != nil {
			return rowErr
		}
		return pgx.ErrNoRows
	}

	err := r.rows.Scan(dest...)
	r.rows.Close()
	if err != nil {
		return err
	}
	return r.rows.Err()
}

// decodeColumn decodes a single driver.Value into dest safely across both
// streaming pgx stdlib rows and Laravel replayRows (empty DatabaseTypeName).
func decodeColumn(
	typeMap *pgtype.Map, dbTypeName string, raw any, dest any,
) error {
	if dest == nil {
		return nil
	}

	rv := reflect.ValueOf(dest)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("scan destination %T must be a non-nil pointer", dest)
	}

	// Unwrap **T nullable pointers first so NULL clears the pointer cleanly.
	if rv.Elem().Kind() == reflect.Pointer {
		if raw == nil {
			rv.Elem().SetZero()
			return nil
		}
		inner := reflect.New(rv.Elem().Type().Elem())
		err := decodeColumn(typeMap, dbTypeName, raw, inner.Interface())
		if err != nil {
			return err
		}
		rv.Elem().Set(inner)
		return nil
	}

	if raw == nil {
		return decodeNull(dest, rv)
	}

	// Handle *any, *net.HardwareAddr, and *[]byte before generic reflect.Slice
	// so bytea, jsonb, and macaddr never enter Postgres {...} array decoding.
	switch d := dest.(type) {
	case *any:
		b, isBytes := raw.([]byte)
		if isBytes {
			*d = slices.Clone(b)
			return nil
		}
		*d = raw
		return nil
	case *net.HardwareAddr:
		addr, err := net.ParseMAC(rawToString(raw))
		if err != nil {
			return fmt.Errorf("failed to parse mac address -> %w", err)
		}
		*d = addr
		return nil
	case *[]byte:
		return decodeBytes(typeMap, dbTypeName, raw, d)
	}

	handled, err := decodePrimitive(typeMap, raw, dest)
	if handled || err != nil {
		return err
	}

	scanner, isScanner := dest.(sql.Scanner)
	if isScanner {
		return scanSQLScanner(scanner, raw)
	}

	unmarshaler, isUnmarshaler := dest.(encoding.TextUnmarshaler)
	if isUnmarshaler {
		return unmarshaler.UnmarshalText(rawToBytes(raw))
	}

	if rv.Elem().Kind() == reflect.String {
		rv.Elem().SetString(rawToString(raw))
		return nil
	}

	if rv.Elem().Kind() == reflect.Slice {
		return decodeSlice(typeMap, dbTypeName, raw, dest, rv.Elem())
	}

	if rv.Elem().Kind() == reflect.Map {
		return json.Unmarshal(rawToBytes(raw), dest)
	}

	oid, hasOID := resolveTypeOID(typeMap, dbTypeName, dest)
	if hasOID {
		return typeMap.Scan(oid, pgtype.TextFormatCode, rawToBytes(raw), dest)
	}

	return fmt.Errorf("unsupported scan destination %T for %T", dest, raw)
}

// decodeNull clears nullable targets when the SQL value is NULL.
func decodeNull(dest any, rv reflect.Value) error {
	ptrAny, isPtrAny := dest.(*any)
	if isPtrAny {
		*ptrAny = nil
		return nil
	}
	scanner, isScanner := dest.(sql.Scanner)
	if isScanner {
		return scanner.Scan(nil)
	}
	kind := rv.Elem().Kind()
	if kind == reflect.Slice || kind == reflect.Map ||
		kind == reflect.Interface {
		rv.Elem().SetZero()
		return nil
	}
	return fmt.Errorf("cannot scan NULL into %T", dest)
}

// decodeBytes decodes bytea, json, jsonb, or text payloads into *[]byte.
func decodeBytes(
	typeMap *pgtype.Map, dbTypeName string, raw any, dest *[]byte,
) error {
	b, isBytes := raw.([]byte)
	if isBytes {
		*dest = slices.Clone(b)
		return nil
	}
	s, isString := raw.(string)
	if isString {
		isHexBytea := strings.EqualFold(dbTypeName, "bytea") ||
			strings.HasPrefix(s, `\x`)
		if isHexBytea {
			return typeMap.Scan(
				pgtype.ByteaOID, pgtype.TextFormatCode, []byte(s), dest,
			)
		}
		*dest = []byte(s)
		return nil
	}
	return fmt.Errorf("cannot scan %T into *[]byte", raw)
}

// decodePrimitive handles built-in Go scalar targets directly.
func decodePrimitive(typeMap *pgtype.Map, raw any, dest any) (bool, error) {
	switch d := dest.(type) {
	case *time.Time:
		t, isTime := raw.(time.Time)
		if isTime {
			*d = t
			return true, nil
		}
		err := typeMap.Scan(
			pgtype.TimestamptzOID, pgtype.TextFormatCode, rawToBytes(raw), d,
		)
		return true, err
	case *string:
		*d = rawToString(raw)
		return true, nil
	case *bool:
		b, err := rawToBool(raw)
		if err != nil {
			return true, err
		}
		*d = b
		return true, nil
	case *int:
		v, err := rawToInt(raw, strconv.IntSize)
		if err != nil {
			return true, err
		}
		*d = int(v)
		return true, nil
	case *int8:
		v, err := rawToInt(raw, 8)
		if err != nil {
			return true, err
		}
		*d = int8(v)
		return true, nil
	case *int16:
		v, err := rawToInt(raw, 16)
		if err != nil {
			return true, err
		}
		*d = int16(v)
		return true, nil
	case *int32:
		v, err := rawToInt(raw, 32)
		if err != nil {
			return true, err
		}
		*d = int32(v)
		return true, nil
	case *int64:
		v, err := rawToInt(raw, 64)
		if err != nil {
			return true, err
		}
		*d = v
		return true, nil
	case *uint:
		v, err := rawToUint(raw, strconv.IntSize)
		if err != nil {
			return true, err
		}
		*d = uint(v)
		return true, nil
	case *uint8:
		v, err := rawToUint(raw, 8)
		if err != nil {
			return true, err
		}
		*d = uint8(v)
		return true, nil
	case *uint16:
		v, err := rawToUint(raw, 16)
		if err != nil {
			return true, err
		}
		*d = uint16(v)
		return true, nil
	case *uint32:
		v, err := rawToUint(raw, 32)
		if err != nil {
			return true, err
		}
		*d = uint32(v)
		return true, nil
	case *uint64:
		v, err := rawToUint(raw, 64)
		if err != nil {
			return true, err
		}
		*d = v
		return true, nil
	case *float32:
		v, err := rawToFloat(raw, 32)
		if err != nil {
			return true, err
		}
		*d = float32(v)
		return true, nil
	case *float64:
		v, err := rawToFloat(raw, 64)
		if err != nil {
			return true, err
		}
		*d = v
		return true, nil
	default:
		return false, nil
	}
}

// scanSQLScanner invokes scanner.Scan with text fallbacks for pgtype values.
func scanSQLScanner(scanner sql.Scanner, raw any) error {
	err := scanner.Scan(raw)
	if err == nil {
		return nil
	}
	b, isBytes := raw.([]byte)
	if isBytes {
		return scanner.Scan(string(b))
	}
	switch raw.(type) {
	case int64, float64, bool:
		return scanner.Scan(fmt.Sprint(raw))
	default:
		return err
	}
}

// decodeSlice decodes PostgreSQL text arrays into typed Go slices.
func decodeSlice(
	typeMap *pgtype.Map, dbTypeName string, raw any, dest any,
	sliceVal reflect.Value,
) error {
	oid, hasOID := resolveTypeOID(typeMap, dbTypeName, dest)
	if hasOID {
		err := typeMap.Scan(oid, pgtype.TextFormatCode, rawToBytes(raw), dest)
		if err == nil {
			return nil
		}
	}

	elems, isNull, err := parseTextArray(rawToString(raw))
	if err != nil {
		return err
	}

	elemDBType := strings.TrimPrefix(strings.ToLower(dbTypeName), "_")
	out := reflect.MakeSlice(sliceVal.Type(), len(elems), len(elems))
	for i := range elems {
		var elemRaw any
		if !isNull[i] {
			elemRaw = elems[i]
		}
		elemErr := decodeColumn(
			typeMap, elemDBType, elemRaw, out.Index(i).Addr().Interface(),
		)
		if elemErr != nil {
			return fmt.Errorf("array element %d -> %w", i, elemErr)
		}
	}
	sliceVal.Set(out)
	return nil
}

// resolveTypeOID looks up a pgtype OID from dbTypeName or Go dest type.
func resolveTypeOID(
	typeMap *pgtype.Map, dbTypeName string, dest any,
) (uint32, bool) {
	if dbTypeName != "" {
		dt, ok := typeMap.TypeForName(strings.ToLower(dbTypeName))
		if ok {
			return dt.OID, true
		}
	}
	dt, ok := typeMap.TypeForValue(dest)
	if ok {
		return dt.OID, true
	}
	return 0, false
}

// parseTextArray parses a PostgreSQL 1D text-format array literal ({...}).
func parseTextArray(src string) ([]string, []bool, error) {
	trimmed := strings.TrimSpace(src)
	if strings.HasPrefix(trimmed, "[") {
		idx := strings.Index(trimmed, "=")
		if idx < 0 {
			return nil, nil, fmt.Errorf("invalid postgres array %q", src)
		}
		trimmed = strings.TrimSpace(trimmed[idx+1:])
	}
	if len(trimmed) < 2 || trimmed[0] != '{' ||
		trimmed[len(trimmed)-1] != '}' {
		return nil, nil, fmt.Errorf("invalid postgres array %q", src)
	}

	body := trimmed[1 : len(trimmed)-1]
	if body == "" {
		return []string{}, []bool{}, nil
	}

	var elems []string
	var isNull []bool
	i := 0
	for i < len(body) {
		if body[i] == '"' {
			val, next, err := readQuotedArrayElem(body, i)
			if err != nil {
				return nil, nil, err
			}
			elems = append(elems, val)
			isNull = append(isNull, false)
			i = next
		} else {
			start := i
			for i < len(body) && body[i] != ',' {
				i++
			}
			token := strings.TrimSpace(body[start:i])
			if strings.EqualFold(token, "NULL") {
				elems = append(elems, "")
				isNull = append(isNull, true)
			} else {
				elems = append(elems, token)
				isNull = append(isNull, false)
			}
		}
		if i < len(body) {
			if body[i] != ',' {
				return nil, nil, fmt.Errorf("invalid postgres array %q", src)
			}
			i++
			if i == len(body) {
				return nil, nil, fmt.Errorf("invalid postgres array %q", src)
			}
		}
	}
	return elems, isNull, nil
}

// readQuotedArrayElem reads a double-quoted PostgreSQL array element.
func readQuotedArrayElem(body string, start int) (string, int, error) {
	var sb strings.Builder
	i := start + 1
	for i < len(body) {
		c := body[i]
		if c == '\\' {
			i++
			if i >= len(body) {
				return "", 0, errors.New(
					"unterminated escape in postgres array",
				)
			}
			sb.WriteByte(body[i])
			i++
			continue
		}
		if c == '"' {
			return sb.String(), i + 1, nil
		}
		sb.WriteByte(c)
		i++
	}
	return "", 0, errors.New("unterminated quote in postgres array")
}

// rawToString converts a driver.Value to a string representation.
func rawToString(raw any) string {
	switch v := raw.(type) {
	case string:
		return v
	case []byte:
		return string(v)
	default:
		return fmt.Sprint(v)
	}
}

// rawToBytes converts a driver.Value to a byte slice representation.
func rawToBytes(raw any) []byte {
	switch v := raw.(type) {
	case []byte:
		return v
	case string:
		return []byte(v)
	default:
		return fmt.Append(nil, v)
	}
}

// rawToBool converts a driver.Value to a bool.
func rawToBool(raw any) (bool, error) {
	switch v := raw.(type) {
	case bool:
		return v, nil
	case string:
		if v == "t" {
			return true, nil
		}
		if v == "f" {
			return false, nil
		}
		return strconv.ParseBool(v)
	case []byte:
		return rawToBool(string(v))
	default:
		return false, fmt.Errorf("cannot convert %T to bool", raw)
	}
}

// rawToInt converts a driver.Value to a signed integer fitting bitSize.
func rawToInt(raw any, bitSize int) (int64, error) {
	var val int64
	switch v := raw.(type) {
	case int64:
		val = v
	case int32:
		val = int64(v)
	case int16:
		val = int64(v)
	case int8:
		val = int64(v)
	case int:
		val = int64(v)
	case uint64:
		if v > math.MaxInt64 {
			return 0, fmt.Errorf("integer overflow converting %d", v)
		}
		val = int64(v)
	case string:
		parsed, err := strconv.ParseInt(v, 10, bitSize)
		if err != nil {
			return 0, err
		}
		return parsed, nil
	case []byte:
		return rawToInt(string(v), bitSize)
	default:
		return 0, fmt.Errorf("cannot convert %T to int", raw)
	}

	if bitSize < 64 {
		minVal := int64(-1) << (bitSize - 1)
		maxVal := (int64(1) << (bitSize - 1)) - 1
		if val < minVal || val > maxVal {
			return 0, fmt.Errorf("value %d overflows int%d", val, bitSize)
		}
	}
	return val, nil
}

// rawToUint converts a driver.Value to an unsigned integer fitting bitSize.
func rawToUint(raw any, bitSize int) (uint64, error) {
	var val uint64
	switch v := raw.(type) {
	case uint64:
		val = v
	case int64:
		if v < 0 {
			return 0, fmt.Errorf("negative value %d for unsigned int", v)
		}
		val = uint64(v)
	case int32:
		if v < 0 {
			return 0, fmt.Errorf("negative value %d for unsigned int", v)
		}
		val = uint64(v)
	case int:
		if v < 0 {
			return 0, fmt.Errorf("negative value %d for unsigned int", v)
		}
		val = uint64(v)
	case string:
		parsed, err := strconv.ParseUint(v, 10, bitSize)
		if err != nil {
			return 0, err
		}
		return parsed, nil
	case []byte:
		return rawToUint(string(v), bitSize)
	default:
		return 0, fmt.Errorf("cannot convert %T to uint", raw)
	}

	if bitSize < 64 {
		maxVal := (uint64(1) << bitSize) - 1
		if val > maxVal {
			return 0, fmt.Errorf("value %d overflows uint%d", val, bitSize)
		}
	}
	return val, nil
}

// rawToFloat converts a driver.Value to a float64 fitting bitSize.
func rawToFloat(raw any, bitSize int) (float64, error) {
	switch v := raw.(type) {
	case float64:
		return v, nil
	case float32:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case string:
		return strconv.ParseFloat(v, bitSize)
	case []byte:
		return strconv.ParseFloat(string(v), bitSize)
	default:
		return 0, fmt.Errorf("cannot convert %T to float", raw)
	}
}
