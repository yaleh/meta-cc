package agy

// Summaries database access: the conversation_summaries projection
// (summariesRow/reader), the column-set scan, the version gate, and the
// run-status mapping. Only columns the verified contract documents are read,
// and an absent column stays at its zero value rather than being guessed at.

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"github.com/yaleh/meta-cc/internal/locator/agy"

	"github.com/yaleh/meta-cc/internal/conversation"
)

// summariesRow is one conversation_summaries row projected onto the
// contract-documented metadata fields. Every value is read through a nullable
// destination, so a NULL column is the field's zero value rather than a scan
// error, and a column absent from an older store is simply not selected (see
// summariesReader) — its field also stays zero. Absence of evidence is never
// turned into a guessed value.
type summariesRow struct {
	ID            string
	Title         string
	WorkspaceURIs string
	LastModified  string
	LastUserInput string
	Status        string
	Source        string
	ParentID      string
	AgentName     string
	NestingDepth  int64

	// hasParentColumn reports whether the store has a parent_conversation_id
	// column at all. Lineage can only be classified as root/child/unknown when
	// the column exists; a store without it leaves Lineage at its zero
	// (unspecified) value, which lineage-aware callers read as "unknown".
	hasParentColumn bool
}

// summariesColumns is the fixed projection of documented summaries columns
// onto summariesRow. The store is read through only the columns that actually
// exist (PRAGMA table_info), so an older store still lists instead of failing
// on an unknown column. Columns the verified contract documents but this
// provider does not map (preview, step_count, project_id, killed, …) are
// deliberately absent: they either have no canonical Session field or carry
// no measured semantics yet, and are not guessed at.
var summariesColumns = []struct {
	column  string
	numeric bool
}{
	{column: "conversation_id"},
	{column: "title"},
	{column: "workspace_uris"},
	{column: "last_modified_time"},
	{column: "last_user_input_time"},
	{column: "status"},
	{column: "source"},
	{column: "parent_conversation_id"},
	{column: "agent_name"},
	{column: "nesting_depth", numeric: true},
}

// applyColumn assigns one scanned column value to the row. Scanning into
// nullable destinations already collapsed NULL to the zero value; a column
// absent from the store was never scanned and keeps the zero value.
func (r summariesRow) applyColumn(column, value string, number int64) summariesRow {
	switch column {
	case "conversation_id":
		r.ID = value
	case "title":
		r.Title = value
	case "workspace_uris":
		r.WorkspaceURIs = value
	case "last_modified_time":
		r.LastModified = value
	case "last_user_input_time":
		r.LastUserInput = value
	case "status":
		r.Status = value
	case "source":
		r.Source = value
	case "parent_conversation_id":
		r.ParentID = value
	case "agent_name":
		r.AgentName = value
	case "nesting_depth":
		r.NestingDepth = number
	}
	return r
}

// summariesReader holds the SELECT projection and scan destinations for the
// documented columns present in one summaries database.
type summariesReader struct {
	selectList string
	columns    []string
	numeric    []bool
	index      map[string]int
	existing   map[string]bool
	strs       []sql.NullString
	nums       []sql.NullInt64
	dest       []interface{}
}

func newSummariesReader(ctx context.Context, db *sql.DB, path string) (*summariesReader, error) {
	existing, err := summariesColumnSet(ctx, db, path)
	if err != nil {
		return nil, err
	}
	if !existing["conversation_id"] {
		return nil, fmt.Errorf("agy summaries database %s: conversation_summaries has no conversation_id column", path)
	}

	reader := &summariesReader{existing: existing, index: make(map[string]int)}
	var names []string
	for _, spec := range summariesColumns {
		if !existing[spec.column] {
			continue
		}
		reader.index[spec.column] = len(reader.columns)
		reader.columns = append(reader.columns, spec.column)
		reader.numeric = append(reader.numeric, spec.numeric)
		// The measured store declares its timestamp columns DATETIME while
		// storing ISO-8601 text (PRAGMA table_info: declared datetime,
		// typeof(value)=text). The SQLite driver honours that declaration and
		// hands such a value back as time.Time on a raw scan, which the
		// keyset path cannot project, and which would also reformat the
		// stored text. Selecting every non-numeric column through
		// CAST(<col> AS TEXT) makes the driver return the stored bytes, so
		// the cursor key stays byte-identical to what ORDER BY compared.
		// Numeric columns keep their native type (and their integer scan).
		if spec.numeric {
			names = append(names, spec.column)
			continue
		}
		names = append(names, "CAST("+spec.column+" AS TEXT)")
	}
	reader.strs = make([]sql.NullString, len(reader.columns))
	reader.nums = make([]sql.NullInt64, len(reader.columns))
	reader.dest = make([]interface{}, len(reader.columns))
	for i, numeric := range reader.numeric {
		if numeric {
			reader.dest[i] = &reader.nums[i]
		} else {
			reader.dest[i] = &reader.strs[i]
		}
	}
	reader.selectList = strings.Join(names, ", ")
	return reader, nil
}

func (r *summariesReader) scan(rows *sql.Rows) (summariesRow, error) {
	if err := rows.Scan(r.dest...); err != nil {
		return summariesRow{}, err
	}
	row := summariesRow{}
	for i, column := range r.columns {
		switch column {
		case "parent_conversation_id":
			row.hasParentColumn = true
		}
		if r.numeric[i] {
			row = row.applyColumn(column, "", r.nums[i].Int64)
			continue
		}
		row = row.applyColumn(column, r.strs[i].String, 0)
	}
	return row, nil
}

// rowFromValues projects raw driver values onto summariesRow using the same
// conversions a typed database/sql scan would: text columns accept only
// string/[]byte/NULL, and nesting_depth accepts an integer (or its textual
// form). Anything else is a malformed store and is reported rather than
// coerced.
func (r *summariesReader) rowFromValues(values []interface{}) (summariesRow, error) {
	row := summariesRow{}
	for i, column := range r.columns {
		if column == "parent_conversation_id" {
			row.hasParentColumn = true
		}
		if i >= len(values) {
			break
		}
		if r.numeric[i] {
			number, err := driverInt64(values[i])
			if err != nil {
				return summariesRow{}, fmt.Errorf("column %q: %w", column, err)
			}
			row = row.applyColumn(column, "", number)
			continue
		}
		text, err := driverString(values[i])
		if err != nil {
			return summariesRow{}, fmt.Errorf("column %q: %w", column, err)
		}
		row = row.applyColumn(column, text, 0)
	}
	return row, nil
}

func driverString(v interface{}) (string, error) {
	switch value := v.(type) {
	case nil:
		return "", nil
	case string:
		return value, nil
	case []byte:
		return string(value), nil
	default:
		return "", fmt.Errorf("unexpected driver value %T for a text column", v)
	}
}

func driverInt64(v interface{}) (int64, error) {
	switch value := v.(type) {
	case nil:
		return 0, nil
	case int64:
		return value, nil
	case []byte:
		return parseDriverInt(string(value))
	case string:
		return parseDriverInt(value)
	default:
		return 0, fmt.Errorf("unexpected driver value %T for an integer column", v)
	}
}

func parseDriverInt(value string) (int64, error) {
	parsed, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("not an integer: %q", value)
	}
	return parsed, nil
}

// summariesColumnSet reads the table's actual column names. The projection is
// intersected with this set rather than assumed: the version gate (search
// schema 3) confirms the store family, not that every documented column is
// present in one particular file.
func summariesColumnSet(ctx context.Context, db *sql.DB, path string) (map[string]bool, error) {
	rows, err := db.QueryContext(ctx, `PRAGMA table_info(conversation_summaries)`)
	if err != nil {
		return nil, fmt.Errorf("agy summaries database %s: read conversation_summaries columns: %w", path, err)
	}
	defer rows.Close()

	columns := make(map[string]bool)
	for rows.Next() {
		var (
			cid        int
			name       string
			columnType string
			notNull    int
			defaultVal sql.NullString
			primaryKey int
		)
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultVal, &primaryKey); err != nil {
			return nil, fmt.Errorf("agy summaries database %s: read conversation_summaries columns: %w", path, err)
		}
		columns[name] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("agy summaries database %s: read conversation_summaries columns: %w", path, err)
	}
	return columns, nil
}

func (p *Provider) readSummaries(ctx context.Context, path string) ([]conversation.Session, []string, error) {
	db, err := sql.Open("sqlite", readOnlyDSN(path))
	if err != nil {
		return nil, nil, fmt.Errorf("agy summaries database %s: %w", path, err)
	}
	defer db.Close()

	if err := validateSummariesVersion(ctx, db, path); err != nil {
		return nil, nil, err
	}
	reader, err := newSummariesReader(ctx, db, path)
	if err != nil {
		return nil, nil, err
	}

	rows, err := db.QueryContext(ctx, `SELECT `+reader.selectList+` FROM conversation_summaries`)
	if err != nil {
		return nil, nil, fmt.Errorf("agy summaries database %s: query conversation_summaries: %w", path, err)
	}
	defer rows.Close()

	var sessions []conversation.Session
	var warnings []string
	for rows.Next() {
		row, err := reader.scan(rows)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("agy summaries: skipped unreadable row: %v", err))
			continue
		}
		if !agy.IsValidAgySessionID(row.ID) {
			warnings = append(warnings, fmt.Sprintf("agy summaries: skipped row with unsafe conversation id %q", row.ID))
			continue
		}
		sessions = append(sessions, p.sessionFromRow(row))
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("agy summaries database %s: %w", path, err)
	}
	return sessions, warnings, nil
}

func (p *Provider) readSummary(ctx context.Context, path, sessionID string) (conversation.Session, bool, error) {
	db, err := sql.Open("sqlite", readOnlyDSN(path))
	if err != nil {
		return conversation.Session{}, false, fmt.Errorf("agy summaries database %s: %w", path, err)
	}
	defer db.Close()

	if err := validateSummariesVersion(ctx, db, path); err != nil {
		return conversation.Session{}, false, err
	}
	reader, err := newSummariesReader(ctx, db, path)
	if err != nil {
		return conversation.Session{}, false, err
	}

	rows, err := db.QueryContext(ctx,
		`SELECT `+reader.selectList+` FROM conversation_summaries WHERE conversation_id = ?`, sessionID)
	if err != nil {
		return conversation.Session{}, false, fmt.Errorf("agy summaries database %s: query conversation %q: %w", path, sessionID, err)
	}
	defer rows.Close()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return conversation.Session{}, false, fmt.Errorf("agy summaries database %s: query conversation %q: %w", path, sessionID, err)
		}
		return conversation.Session{}, false, nil
	}
	row, err := reader.scan(rows)
	if err != nil {
		return conversation.Session{}, false, fmt.Errorf("agy summaries database %s: read conversation %q: %w", path, sessionID, err)
	}
	return p.sessionFromRow(row), true, nil
}

func validateSummariesVersion(ctx context.Context, db *sql.DB, path string) error {
	var version int
	if err := db.QueryRowContext(ctx, "SELECT version FROM search_schema_version LIMIT 1").Scan(&version); err != nil {
		return fmt.Errorf("agy summaries database %s: read search_schema_version: %w", path, err)
	}
	if version != supportedSummariesVersion {
		return fmt.Errorf("%w: summaries database %s reports search_schema_version=%d (this meta-cc build was verified against %d)",
			ErrUnsupportedVersion, path, version, supportedSummariesVersion)
	}
	return nil
}

// agySummariesStatusIdle is the one conversation_summaries.status value the
// verified contract observed (every measured row carried it).
const agySummariesStatusIdle = "CASCADE_RUN_STATUS_IDLE"

// summariesStatusMap is the explicit agy-run-status → canonical-status
// mapping. Only values whose measured meaning is known appear here: IDLE means
// the Cascade engine is not executing, which is not an archive marker, and the
// canonical model has no "idle" state — so an idle conversation is "active"
// (not archived). An unrecognized non-empty value is preserved verbatim rather
// than folded into "active", so a status this build has not been verified
// against stays visible instead of being silently mis-reported.
var summariesStatusMap = map[string]string{
	agySummariesStatusIdle: "active",
}

// mapSummariesStatus projects the summaries run-status enum onto
// conversation.Session.Status. An empty column keeps the zero value.
func mapSummariesStatus(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if status, ok := summariesStatusMap[value]; ok {
		return status
	}
	return value
}
