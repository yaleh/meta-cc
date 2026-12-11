// Package agy is the Google Antigravity CLI (agy) session provider.
//
// It reads the contract-confirmed agy session store described in
// tests/fixtures/agy/conversation-schema.json and
// docs/guides/integration.md ("Google Antigravity (agy) Integration
// Contract"): a summaries SQLite database for metadata, one SQLite database
// per conversation for the version identity, and the transcript JSONL files
// under brain/<conversation_id>/.system_generated/logs/ for message content.
//
// The provider is deliberately evidence-bound. It consumes only fields the
// contract documents, never assumes the Claude/Codex transcript shape, and
// fails closed with a diagnostic for an unsupported store version, a
// malformed transcript record, a permission error, or a session id that
// would escape the store.
package agy

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/yaleh/meta-cc/internal/locator/agy"
	"github.com/yaleh/meta-cc/internal/locator/path"

	_ "modernc.org/sqlite"

	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/provider"
)

var _ provider.Provider = (*Provider)(nil)

// Contract-confirmed store versions. See tests/fixtures/agy/conversation-schema.json:
// summaries.searchSchemaVersion = 3, conversation.userVersion = 1. A store
// advertising any other version is not one this provider was verified
// against, so it is rejected rather than parsed on a guess.
const (
	supportedSummariesVersion    = 3
	supportedConversationVersion = 1
)

// ErrUnsupportedVersion marks a store whose version identity is outside the
// verified contract. Callers can errors.Is it to distinguish "agy changed its
// format" from an I/O/schema failure.
var ErrUnsupportedVersion = errors.New("unsupported agy session-store version")

// ErrSessionNotFound reports that neither the summaries database nor the
// conversation/transcript layout names the requested session.
var ErrSessionNotFound = errors.New("agy session not found")

// Provider is the agy history provider. workingDir is the project boundary
// used to constrain listings, mirroring the Claude provider's project-scoped
// ListSessions: a session whose recorded workspace is a different project is
// excluded. A session with an unknown workspace (e.g. a transcript-only
// fixture) is kept rather than guessed at.
type Provider struct {
	locator    *agy.AgyLocator
	workingDir string

	// WarningRecorder holds the per-session diagnostics accumulated by a
	// listing (a summaries row that could not be scanned, for example). It
	// mirrors the Claude/Codex providers' Warnings() so every provider answers
	// "what did you quietly drop?" the same way.
	provider.WarningRecorder
}

// NewProvider builds an agy provider rooted at loc. workingDir may be empty,
// in which case listings are not project-constrained.
func NewProvider(loc *agy.AgyLocator, workingDir string) *Provider {
	return &Provider{locator: loc, workingDir: workingDir}
}

func (p *Provider) ID() conversation.ProviderID {
	return conversation.ProviderAgy
}

func (p *Provider) IsAvailable(context.Context) bool {
	return p.locator != nil && p.locator.Available()
}

func (p *Provider) ListSessions(ctx context.Context) ([]conversation.Session, error) {
	sessions, warnings, err := p.ListSessionsFiltered(ctx, conversation.SessionFilter{})
	p.Record(warnings...)
	return sessions, err
}

// ListSessionsFiltered lists agy sessions without loading transcript content
// into turns. Metadata comes from the summaries database when it is present and
// at the supported version; conversation/transcript-only sessions are
// enumerated from disk so a store whose summaries table is stale does not
// hide a real session. The one transcript access a listing makes is a bounded
// head scan for the reported model (see enrichSessionModels); the session-level
// token total is materialized only when a single session is resolved through
// GetSession.
func (p *Provider) ListSessionsFiltered(ctx context.Context, filter conversation.SessionFilter) ([]conversation.Session, []string, error) {
	if p.locator == nil || p.locator.Root() == "" {
		return nil, nil, fmt.Errorf("agy locator has no root: set %s or ensure $HOME is available", agy.AgyRootEnv)
	}

	var sessions []conversation.Session
	var warnings []string
	seen := make(map[string]struct{})

	summaries := p.locator.SummariesDB()
	if _, err := os.Stat(summaries); err == nil {
		listed, rowWarnings, err := p.readSummaries(ctx, summaries)
		if err != nil {
			return nil, nil, err
		}
		warnings = append(warnings, rowWarnings...)
		for _, session := range listed {
			sessions = append(sessions, session)
			seen[session.ID] = struct{}{}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, nil, fmt.Errorf("agy summaries database %s: %w", summaries, err)
	}

	ids, err := p.locator.ListSessionIDs()
	if err != nil {
		return nil, nil, err
	}
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		session, ok := p.sessionFromFiles(id)
		if !ok {
			continue
		}
		sessions = append(sessions, session)
	}

	sessions = p.filterByProject(sessions)
	// The model is only recorded in the transcript (the summaries table has
	// no model column), so a listing cannot answer "which model?" without
	// touching a transcript. The probe is deliberately bounded — a short
	// head scan, not a content read — which keeps the listing metadata-first
	// even for a very large transcript. Model-based filtering therefore sees
	// the enriched value below.
	p.enrichSessionModels(sessions)
	sessions = conversation.ApplyFilter(sessions, filter)
	conversation.SortSessionsDeterministic(sessions)
	return sessions, warnings, nil
}

// ── Bounded (cursor) listing ────────────────────────────────────────────────
//
// ListSessionsFiltered above always walks the whole summaries table. The
// DIR-034-style bounded path below reads the same metadata one keyset page at
// a time, in the same order (CreatedAt DESC, conversation ID ASC), so a
// caller that only needs the first N sessions never pays for the rest of the
// table. It never opens a transcript beyond the same bounded model probe a
// full listing already makes.

// agySessionPageSize is how many summaries rows one ListSessionsPage call
// reads (before filtering). It bounds both the SQL result set and the
// per-page model probe. FetchSessionsBounded pages through this until its
// caller's limit is satisfied.
const agySessionPageSize = 128

// SessionPage is one page of a cursor-based agy session listing. NextCursor
// is empty when the summaries table has been exhausted.
type SessionPage struct {
	Sessions   []conversation.Session
	NextCursor string
}

// agyPageCursor is the opaque keyset position inside the listing order used
// by conversation.SortSessionsDeterministic. Created is the raw summaries
// timestamp text (last_user_input_time, or last_modified_time when the former
// is absent/empty) — deliberately the stored text rather than a reparsed
// time, so a cursor round-trips the exact key the next query compares
// against.
type agyPageCursor struct {
	Created string `json:"c"`
	ID      string `json:"id"`
}

func encodeAgyCursor(cursor agyPageCursor) string {
	raw, _ := json.Marshal(cursor)
	return base64.RawURLEncoding.EncodeToString(raw)
}

// decodeAgyCursor validates an opaque cursor. An empty cursor is the start
// of the listing. A malformed one is a diagnostic error rather than a
// silently restarted (duplicate) or truncated listing.
func decodeAgyCursor(cursor string) (agyPageCursor, error) {
	if cursor == "" {
		return agyPageCursor{}, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return agyPageCursor{}, fmt.Errorf("agy: invalid session cursor %q: %w", cursor, err)
	}
	var key agyPageCursor
	if err := json.Unmarshal(raw, &key); err != nil {
		return agyPageCursor{}, fmt.Errorf("agy: invalid session cursor %q: %w", cursor, err)
	}
	// The id is compared, never used as a path, so this only needs to reject
	// a cursor that cannot advance the keyset at all.
	if key.ID == "" {
		return agyPageCursor{}, fmt.Errorf("agy: invalid session cursor %q: missing conversation id", cursor)
	}
	return key, nil
}

// createdOrderExpr is the SQL expression whose ordering mirrors
// sessionFromRow's CreatedAt: last_user_input_time when recorded, otherwise
// last_modified_time, otherwise zero. The verified store emits both columns
// as UTC ISO-8601 text in one layout, so byte order is time order; the
// expression only references columns that actually exist, since an older
// store need not carry both.
func createdOrderExpr(existing map[string]bool) string {
	hasUser := existing["last_user_input_time"]
	hasModified := existing["last_modified_time"]
	switch {
	case hasUser && hasModified:
		return "COALESCE(NULLIF(last_user_input_time, ''), last_modified_time, '')"
	case hasUser:
		return "COALESCE(last_user_input_time, '')"
	case hasModified:
		return "COALESCE(last_modified_time, '')"
	default:
		return "''"
	}
}

// rowCursor is the keyset position of one projected summaries row.
func rowCursor(row summariesRow) agyPageCursor {
	created := row.LastUserInput
	if created == "" {
		created = row.LastModified
	}
	return agyPageCursor{Created: created, ID: row.ID}
}

// ListSessionsPage returns one page of agy session metadata. It is the
// pagination surface behind FetchSessionsBounded, and is exported (mirroring
// the Codex provider's ListSessionsPage) for callers that want to drive the
// keyset themselves.
//
// The page is drawn from the summaries database only: a conversation that
// exists on disk without a summaries row is enumerated by the unbounded
// listing but is not part of a paged sequence, because it has no recorded
// creation time to page on. This is the same boundedness trade Codex's
// cursor path documents.
func (p *Provider) ListSessionsPage(ctx context.Context, filter conversation.SessionFilter, cursor string) (SessionPage, error) {
	return p.listSessionsPage(ctx, filter, cursor, agySessionPageSize)
}

// listSessionsPage is ListSessionsPage with an explicit page size (the
// package's own tests drive small pages through it).
func (p *Provider) listSessionsPage(ctx context.Context, filter conversation.SessionFilter, cursor string, pageSize int) (SessionPage, error) {
	if pageSize <= 0 {
		pageSize = agySessionPageSize
	}
	if p.locator == nil || p.locator.Root() == "" {
		return SessionPage{}, fmt.Errorf("agy locator has no root: set %s or ensure $HOME is available", agy.AgyRootEnv)
	}

	key, err := decodeAgyCursor(cursor)
	if err != nil {
		return SessionPage{}, err
	}

	// An exact lookup has no page semantics; answer it with the one session.
	if filter.SessionID != "" {
		session, err := p.GetSession(ctx, filter.SessionID)
		if err != nil {
			return SessionPage{}, err
		}
		exact := filter
		exact.SessionID = ""
		return SessionPage{Sessions: conversation.ApplyFilter([]conversation.Session{session}, exact)}, nil
	}

	summaries := p.locator.SummariesDB()
	if _, err := os.Stat(summaries); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return SessionPage{}, fmt.Errorf("agy summaries database %s: %w", summaries, err)
		}
		// No summaries database means no pagination surface at all: fall
		// back to the existing full listing as a single, final page rather
		// than inventing an empty one.
		sessions, warnings, err := p.ListSessionsFiltered(ctx, filter)
		p.Record(warnings...)
		if err != nil {
			return SessionPage{}, err
		}
		return SessionPage{Sessions: sessions}, nil
	}

	db, err := sql.Open("sqlite", readOnlyDSN(summaries))
	if err != nil {
		return SessionPage{}, fmt.Errorf("agy summaries database %s: %w", summaries, err)
	}
	defer db.Close()

	if err := validateSummariesVersion(ctx, db, summaries); err != nil {
		return SessionPage{}, err
	}
	reader, err := newSummariesReader(ctx, db, summaries)
	if err != nil {
		return SessionPage{}, err
	}

	orderExpr := createdOrderExpr(reader.existing)
	query := `SELECT ` + reader.selectList + ` FROM conversation_summaries`
	var args []interface{}
	if cursor != "" {
		// Keyset continuation: strictly after the last row already returned.
		// The id tie-break makes the position total even when two sessions
		// share a creation timestamp.
		query += ` WHERE (` + orderExpr + ` < ?) OR (` + orderExpr + ` = ? AND conversation_id > ?)`
		args = append(args, key.Created, key.Created, key.ID)
	}
	query += ` ORDER BY ` + orderExpr + ` DESC, conversation_id ASC LIMIT ?`
	args = append(args, pageSize+1)

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return SessionPage{}, fmt.Errorf("agy summaries database %s: query conversation_summaries: %w", summaries, err)
	}
	defer rows.Close()

	var (
		sessions []conversation.Session
		warnings []string
		nextKey  agyPageCursor
		scanned  int
		hasMore  bool
	)
	for rows.Next() {
		values, err := scanSummaryValues(rows, len(reader.columns))
		if err != nil {
			return SessionPage{}, fmt.Errorf("agy summaries database %s: %w", summaries, err)
		}
		scanned++
		if scanned > pageSize {
			// One extra row proves a further page exists; it is not part of
			// this page, so the cursor stays at the last returned row.
			hasMore = true
			break
		}
		row, err := reader.rowFromValues(values)
		if err != nil {
			return SessionPage{}, fmt.Errorf("agy summaries database %s: %w", summaries, err)
		}
		nextKey = rowCursor(row)
		if !agy.IsValidAgySessionID(row.ID) {
			warnings = append(warnings, fmt.Sprintf("agy summaries: skipped row with unsafe conversation id %q", row.ID))
			continue
		}
		sessions = append(sessions, p.sessionFromRow(row))
	}
	if err := rows.Err(); err != nil {
		return SessionPage{}, fmt.Errorf("agy summaries database %s: %w", summaries, err)
	}
	p.Record(warnings...)

	sessions = p.filterByProject(sessions)
	p.enrichSessionModels(sessions)
	sessions = conversation.ApplyFilter(sessions, filter)
	conversation.SortSessionsDeterministic(sessions)

	page := SessionPage{Sessions: sessions}
	if hasMore {
		page.NextCursor = encodeAgyCursor(nextKey)
	}
	return page, nil
}

// FetchSessionsBounded is agy's bounded counterpart to
// ListSessionsFiltered: it pages through ListSessionsPage only until enough
// filtered sessions have been collected to satisfy limit, or the summaries
// table is exhausted, instead of walking the whole corpus. It mirrors the
// Codex provider's DIR-034 entry point (and therefore query_sessions'
// provider="codex" semantics): limit <= 0 falls back to the full listing, the
// collected result is re-sorted with the canonical order, and a failure after
// at least one page succeeded degrades to the sessions collected so far plus
// a resumable-cursor warning rather than discarding them.
func (p *Provider) FetchSessionsBounded(ctx context.Context, filter conversation.SessionFilter, limit int) ([]conversation.Session, error) {
	if limit <= 0 {
		sessions, warnings, err := p.ListSessionsFiltered(ctx, filter)
		p.Record(warnings...)
		return sessions, err
	}

	var collected []conversation.Session
	cursor := ""
	for {
		page, err := p.listSessionsPage(ctx, filter, cursor, agySessionPageSize)
		if err != nil {
			if len(collected) == 0 {
				// No progress yet: preserve fail-fast rather than turning a
				// broken store into a silently empty listing.
				return nil, err
			}
			p.Record(fmt.Sprintf(
				"agy FetchSessionsBounded: page fetch failed after collecting %d session(s), resume from cursor=%q: %v",
				len(collected), cursor, err))
			break
		}
		collected = append(collected, conversation.ApplyFilter(page.Sessions, filter)...)
		if page.NextCursor == "" || len(collected) >= limit {
			break
		}
		cursor = page.NextCursor
	}

	conversation.SortSessionsDeterministic(collected)
	if len(collected) > limit {
		collected = collected[:limit]
	}
	return collected, nil
}

// scanSummaryValues reads one summaries row into raw driver values. Reading
// raw values (instead of the typed scan destinations) keeps the keyset key
// available even if an unexpected column type would fail the projection.
func scanSummaryValues(rows *sql.Rows, n int) ([]interface{}, error) {
	values := make([]interface{}, n)
	dest := make([]interface{}, n)
	for i := range values {
		dest[i] = &values[i]
	}
	if err := rows.Scan(dest...); err != nil {
		return nil, err
	}
	return values, nil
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

// filterByProject drops sessions whose recorded workspace is a *different*
// project than the one this provider was built for. The decision is the
// shared project-boundary predicate (path.WithinProject), so agy answers
// "same project?" exactly like the Claude and Codex providers: exact physical
// path by default, with the optional worktree attribution opt-in. Unknown
// workspaces are kept: absence of boundary evidence must not be read as a
// mismatch.
func (p *Provider) filterByProject(sessions []conversation.Session) []conversation.Session {
	if p.workingDir == "" {
		return sessions
	}
	out := sessions[:0]
	for _, session := range sessions {
		if !path.WithinProject(session.CWD, p.workingDir) {
			continue
		}
		out = append(out, session)
	}
	return out
}

func (p *Provider) GetSession(ctx context.Context, sessionID string) (conversation.Session, error) {
	if err := p.validate(sessionID); err != nil {
		return conversation.Session{}, err
	}

	summaries := p.locator.SummariesDB()
	if _, err := os.Stat(summaries); err == nil {
		session, found, err := p.readSummary(ctx, summaries, sessionID)
		if err != nil {
			return conversation.Session{}, err
		}
		if found {
			p.enrichSession(ctx, &session)
			return session, nil
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return conversation.Session{}, fmt.Errorf("agy summaries database %s: %w", summaries, err)
	}

	if session, ok := p.sessionFromFiles(sessionID); ok {
		p.enrichSession(ctx, &session)
		return session, nil
	}
	return conversation.Session{}, fmt.Errorf("%w: %q under %s", ErrSessionNotFound, sessionID, p.locator.Root())
}

// enrichSession fills the two metadata fields that live only in the
// transcript: the model (first non-empty model reported by a planner step) and
// the session-level cumulative token usage.
//
// It is deliberately best-effort. GetSession answers "does this session
// exist / what is its metadata"; a damaged transcript must not turn a metadata
// lookup into an error, and a caller that asks for the turns gets the
// line-numbered fail-closed diagnostic from LoadTurns instead. When the
// transcript cannot be read in full, the session is returned without a token
// total rather than with a partially-summed one.
func (p *Provider) enrichSession(ctx context.Context, session *conversation.Session) {
	if session.Model == "" {
		session.Model = p.sessionModel(session.ID)
	}
	turns, err := p.LoadTurns(ctx, session.ID)
	if err != nil {
		return
	}
	var usage conversation.TokenUsage
	for _, turn := range turns {
		usage.InputTokens += turn.TokenUsage.InputTokens
		usage.OutputTokens += turn.TokenUsage.OutputTokens
		usage.CacheTokens += turn.TokenUsage.CacheTokens
	}
	if usage.HasAny() {
		session.TokenUsage = usage
	}
}

// enrichSessionModels sets the reported model on every session that does not
// already carry one. Sessions without a readable transcript keep the zero
// value: like every other listing field, an absent model means "unknown", not
// an error.
func (p *Provider) enrichSessionModels(sessions []conversation.Session) {
	for i := range sessions {
		if sessions[i].Model != "" {
			continue
		}
		sessions[i].Model = p.sessionModel(sessions[i].ID)
	}
}

const (
	// modelScanMaxLines / modelScanMaxBytes bound the listing-time model
	// probe. The contract puts the model on the PLANNER_RESPONSE step that
	// follows the user input, so the first few lines carry it. The bounds
	// exist so one pathological transcript (e.g. a multi-megabyte user
	// prompt on line 1) cannot turn a metadata listing into a full content
	// read; giving up past the bound leaves the model unknown rather than
	// guessing.
	modelScanMaxLines = 64
	modelScanMaxBytes = 256 << 10
)

// sessionModel resolves the first non-empty model reported by the session's
// transcript. The compact transcript is authoritative; the full transcript is
// consulted only when the compact file is missing or reports no model, since a
// truncated line may be the one carrying the model.
func (p *Provider) sessionModel(sessionID string) string {
	if path, err := p.locator.TranscriptPath(sessionID); err == nil {
		if model := firstTranscriptModel(path); model != "" {
			return model
		}
	}
	if path, err := p.locator.TranscriptFullPath(sessionID); err == nil && path != "" {
		return firstTranscriptModel(path)
	}
	return ""
}

// firstTranscriptModel scans at most modelScanMaxLines lines / modelScanMaxBytes
// bytes for the first non-empty model value. It is tolerant by design: an
// unreadable file, a malformed line, or a line whose model field is not a
// string simply does not contribute a model (the strict, fail-closed parse
// lives in readTranscriptLines).
func firstTranscriptModel(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	reader := bufio.NewReader(io.LimitReader(f, modelScanMaxBytes))
	for line := 0; line < modelScanMaxLines; line++ {
		raw, readErr := reader.ReadBytes('\n')
		if len(raw) > 0 {
			trimmed := strings.TrimSpace(string(raw))
			if trimmed != "" {
				// A dedicated mini-struct keeps the model probe independent
				// of the token counters: a corrupt token value must not hide
				// the model from a metadata listing.
				var probe struct {
					Model string `json:"model"`
				}
				if err := json.Unmarshal([]byte(trimmed), &probe); err == nil {
					if model := strings.TrimSpace(probe.Model); model != "" {
						return model
					}
				}
			}
		}
		if readErr != nil {
			return ""
		}
	}
	return ""
}

// sourcePath returns the absolute on-disk file whose (size, mtime) fingerprint
// the FTS index uses to decide whether a session needs reindexing. The compact
// transcript is preferred because it is the content the index reads; the
// per-conversation database is the fallback for a session that only has its
// version-identity DB on disk. An empty result means no local file backs the
// session, so ftsindex.DefaultSourceMeta degrades to UpdatedAt.
func (p *Provider) sourcePath(sessionID string) string {
	if path, err := p.locator.TranscriptPath(sessionID); err == nil && path != "" {
		if _, statErr := os.Stat(path); statErr == nil {
			return path
		}
	}
	if path, err := p.locator.ConversationDB(sessionID); err == nil && path != "" {
		if _, statErr := os.Stat(path); statErr == nil {
			return path
		}
	}
	return ""
}

// sessionExtensions builds the provider metadata bag. "path" is the absolute
// on-disk fingerprint source (ftsindex.DefaultSourceMeta reads it); it is
// omitted when no local file backs the session, which makes the index fall back
// to UpdatedAt.
func sessionExtensions(sessionID, sourcePath string) json.RawMessage {
	fields := map[string]string{
		"app_data_dir": "antigravity-cli",
		"source":       "agy:" + sessionID,
	}
	if sourcePath != "" {
		fields["path"] = sourcePath
	}
	ext, _ := json.Marshal(fields)
	return ext
}

// sessionFromFiles builds best-effort metadata for a conversation that has no
// summaries row, from the contract-confirmed on-disk layout and file
// timestamps only.
func (p *Provider) sessionFromFiles(sessionID string) (conversation.Session, bool) {
	var modTime time.Time
	found := false
	var sourcePath string

	if path, err := p.locator.ConversationDB(sessionID); err == nil {
		if info, statErr := os.Stat(path); statErr == nil {
			modTime = info.ModTime()
			found = true
			sourcePath = path
		}
	}
	if path, err := p.locator.TranscriptPath(sessionID); err == nil {
		if info, statErr := os.Stat(path); statErr == nil {
			if modTime.IsZero() || info.ModTime().After(modTime) {
				modTime = info.ModTime()
			}
			found = true
			// Prefer the transcript: it is the content the FTS index reads, and
			// the more specific fingerprint when both files exist.
			sourcePath = path
		}
	}
	if !found {
		return conversation.Session{}, false
	}

	return conversation.Session{
		ID:         sessionID,
		Provider:   conversation.ProviderAgy,
		UpdatedAt:  modTime.UTC(),
		CreatedAt:  modTime.UTC(),
		Extensions: sessionExtensions(sessionID, sourcePath),
	}, true
}

func (p *Provider) LoadTurns(ctx context.Context, sessionID string) ([]conversation.Turn, error) {
	_ = ctx
	if err := p.validate(sessionID); err != nil {
		return nil, err
	}

	// The per-conversation database is the contract's version identity.
	// Validate it when it exists; a transcript-only fixture has no version to
	// check, so it is parsed as-is rather than rejected.
	if dbPath, err := p.locator.ConversationDB(sessionID); err == nil {
		if _, statErr := os.Stat(dbPath); statErr == nil {
			if err := validateConversationVersion(ctx, dbPath); err != nil {
				return nil, err
			}
		} else if !errors.Is(statErr, os.ErrNotExist) {
			return nil, fmt.Errorf("agy conversation database %s: %w", dbPath, statErr)
		}
	}

	transcript, err := p.locator.TranscriptPath(sessionID)
	if err != nil {
		return nil, err
	}
	fullTranscript, _ := p.locator.TranscriptFullPath(sessionID)

	if _, err := os.Stat(transcript); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("agy transcript %s: %w", transcript, err)
		}
		if fullTranscript == "" {
			return nil, fmt.Errorf("%w: %q has no transcript at %s", ErrSessionNotFound, sessionID, transcript)
		}
		if _, err := os.Stat(fullTranscript); err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				return nil, fmt.Errorf("agy transcript %s: %w", fullTranscript, err)
			}
			return nil, fmt.Errorf("%w: %q has no transcript at %s or %s", ErrSessionNotFound, sessionID, transcript, fullTranscript)
		}
		return parseTranscript(fullTranscript, "")
	}
	return parseTranscript(transcript, fullTranscript)
}

func (p *Provider) validate(sessionID string) error {
	if p.locator == nil || p.locator.Root() == "" {
		return fmt.Errorf("agy locator has no root: set %s or ensure $HOME is available", agy.AgyRootEnv)
	}
	return p.locator.ValidateSessionID(sessionID)
}

// validateConversationVersion reads PRAGMA user_version from the
// contract-confirmed per-conversation database and rejects anything outside
// this provider's verified version.
func validateConversationVersion(ctx context.Context, path string) error {
	db, err := sql.Open("sqlite", readOnlyDSN(path))
	if err != nil {
		return fmt.Errorf("agy conversation database %s: %w", path, err)
	}
	defer db.Close()

	var version int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("agy conversation database %s: read user_version: %w", path, err)
	}
	if version != supportedConversationVersion {
		return fmt.Errorf("%w: conversation database %s reports user_version=%d (this meta-cc build was verified against %d)",
			ErrUnsupportedVersion, path, version, supportedConversationVersion)
	}
	return nil
}

func readOnlyDSN(path string) string {
	return "file:" + path + "?mode=ro"
}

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
		names = append(names, spec.column)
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

func (p *Provider) sessionFromRow(row summariesRow) conversation.Session {
	updated := parseAgyTime(row.LastModified)
	// CreatedAt comes from the session's last user input when the store
	// recorded one; otherwise it falls back to last_modified_time, preserving
	// the previous behavior for stores that never populated the column rather
	// than inventing a start time.
	created := parseAgyTime(row.LastUserInput)
	if created.IsZero() {
		created = updated
	}
	cwd := agy.ParseAgyWorkspaceURI(row.WorkspaceURIs)
	parent := strings.TrimSpace(row.ParentID)
	isSubagent := parent != "" || row.NestingDepth > 0

	// Lineage (DIR-032): only a store that actually has the
	// parent_conversation_id column can confirm "no parent". When the column
	// is present and empty, a plain conversation is a confirmed root; a
	// nested one whose spawn metadata was not recorded is unknown rather than
	// silently promoted to root. Without the column the field keeps its zero
	// (unspecified) value, which lineage-aware callers treat as unknown.
	lineage := conversation.LineageStatusUnspecified
	if row.hasParentColumn {
		switch {
		case parent != "":
			lineage = conversation.LineageStatusChild
		case isSubagent:
			lineage = conversation.LineageStatusUnknown
		default:
			lineage = conversation.LineageStatusRoot
		}
	}

	return conversation.Session{
		ID:             row.ID,
		Provider:       conversation.ProviderAgy,
		Title:          row.Title,
		CWD:            cwd,
		SourceKind:     strings.TrimSpace(row.Source),
		Status:         mapSummariesStatus(row.Status),
		ParentThreadID: parent,
		Lineage:        lineage,
		IsSubagent:     isSubagent,
		CreatedAt:      created,
		UpdatedAt:      updated,
		Extensions:     sessionExtensions(row.ID, p.sourcePath(row.ID)),
	}
}

// parseAgyTime accepts the timestamp shapes the verified store emits. A value
// that matches neither is left zero (best-effort metadata, never fatal for a
// listing).
func parseAgyTime(value string) time.Time {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}
	}
	for _, layout := range []string{
		time.RFC3339Nano,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
	} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.UTC()
		}
	}
	return time.Time{}
}

// transcriptRecord is the contract-documented transcript line. Only the
// fields listed in tests/fixtures/agy/README.md are consumed; anything else
// on the line is not guessed at.
//
// Model and the three token counters are reported on PLANNER_RESPONSE steps
// (docs/reference/agy-history-model.md "Model and token usage"). They are
// plain ints so a non-numeric value fails json.Unmarshal and is reported by
// readTranscriptLines as a line-numbered diagnostic instead of being coerced
// to zero; an absent field stays its zero value, which is the documented
// "source did not report it" reading.
type transcriptRecord struct {
	StepIndex       int              `json:"step_index"`
	Source          string           `json:"source"`
	Type            string           `json:"type"`
	Status          string           `json:"status"`
	CreatedAt       string           `json:"created_at"`
	Content         string           `json:"content"`
	Thinking        string           `json:"thinking"`
	ToolCalls       []transcriptCall `json:"tool_calls"`
	Error           string           `json:"error"`
	TruncatedFields []string         `json:"truncated_fields"`

	Model           string `json:"model"`
	InputTokens     int    `json:"input_tokens"`
	CacheReadTokens int    `json:"cache_read_tokens"`
	OutputTokens    int    `json:"output_tokens"`
}

// tokenUsage projects the record's token counters onto the canonical model.
// cache_read_tokens maps to CacheTokens (cached input reads), per the
// TokenUsage field semantics in internal/conversation/types.go.
func (r transcriptRecord) tokenUsage() conversation.TokenUsage {
	return conversation.TokenUsage{
		InputTokens:  r.InputTokens,
		OutputTokens: r.OutputTokens,
		CacheTokens:  r.CacheReadTokens,
	}
}

type transcriptCall struct {
	Name string          `json:"name"`
	Args json.RawMessage `json:"args"`
}

type transcriptLine struct {
	lineNo int
	raw    []byte
	record transcriptRecord
}

// parseTranscript converts the contract-confirmed transcript JSONL into the
// canonical conversation model.
//
// compactPath is the primary transcript; when a record declares
// truncated_fields, the same step is re-read from fullPath
// (transcript_full.jsonl) per the contract's consumption rule. A malformed
// JSON line, a record with no type, or a missing full-transcript replacement
// is a hard, line-numbered error: a damaged transcript must never be silently
// projected into a partial conversation.
func parseTranscript(compactPath, fullPath string) ([]conversation.Turn, error) {
	lines, err := readTranscriptLines(compactPath)
	if err != nil {
		return nil, err
	}

	var truncated []int
	for i, line := range lines {
		if len(line.record.TruncatedFields) > 0 {
			truncated = append(truncated, i)
		}
	}
	if len(truncated) > 0 {
		if fullPath == "" {
			return nil, fmt.Errorf("agy transcript %s: %d record(s) declare truncated_fields but no transcript_full.jsonl is available",
				compactPath, len(truncated))
		}
		full, err := readTranscriptLines(fullPath)
		if err != nil {
			return nil, err
		}
		byStep := make(map[int]transcriptLine, len(full))
		for _, line := range full {
			byStep[line.record.StepIndex] = line
		}
		for _, index := range truncated {
			replacement, ok := byStep[lines[index].record.StepIndex]
			if !ok {
				return nil, fmt.Errorf("agy transcript %s: line %d (step %d) declares truncated_fields but %s has no record for that step",
					compactPath, lines[index].lineNo, lines[index].record.StepIndex, fullPath)
			}
			lines[index] = replacement
		}
	}

	return buildTurns(lines), nil
}

func readTranscriptLines(path string) ([]transcriptLine, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("agy transcript %s: %w", path, err)
	}
	defer f.Close()

	var lines []transcriptLine
	reader := bufio.NewReader(f)
	lineNo := 0
	for {
		raw, readErr := reader.ReadBytes('\n')
		if len(raw) > 0 {
			lineNo++
			trimmed := strings.TrimSpace(string(raw))
			if trimmed != "" {
				var record transcriptRecord
				if err := json.Unmarshal(raw, &record); err != nil {
					// A well-formed JSON line whose typed field carries the
					// wrong kind of value (e.g. "input_tokens": "15200") is
					// still a damaged transcript: fail closed with the field
					// and line number rather than coercing it to zero.
					var typeErr *json.UnmarshalTypeError
					if errors.As(err, &typeErr) {
						return nil, fmt.Errorf("agy transcript %s: line %d: invalid %q value: %w", path, lineNo, typeErr.Field, err)
					}
					return nil, fmt.Errorf("agy transcript %s: line %d: malformed JSON record: %w", path, lineNo, err)
				}
				if strings.TrimSpace(record.Type) == "" {
					return nil, fmt.Errorf("agy transcript %s: line %d: record has no type field", path, lineNo)
				}
				lines = append(lines, transcriptLine{lineNo: lineNo, raw: append([]byte(nil), raw...), record: record})
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return nil, fmt.Errorf("agy transcript %s: line %d: %w", path, lineNo+1, readErr)
		}
	}
	return lines, nil
}

// buildTurns groups the flat step stream into canonical Turns: a USER_INPUT
// starts a turn; planner/system/generic/error steps attach to it (or start a
// turn themselves when the transcript begins mid-stream). Tool calls from a
// PLANNER_RESPONSE are paired with the following GENERIC result rows.
func buildTurns(lines []transcriptLine) []conversation.Turn {
	var turns []conversation.Turn
	var current *conversation.Turn

	flush := func() {
		if current != nil {
			turns = append(turns, *current)
			current = nil
		}
	}
	open := func(step int, ts time.Time) *conversation.Turn {
		current = &conversation.Turn{
			ID:        fmt.Sprintf("agy-step-%d", step),
			Timestamp: ts,
			Items:     []conversation.Item{},
		}
		return current
	}

	for _, line := range lines {
		record := line.record
		ts := parseAgyTime(record.CreatedAt)

		switch record.Type {
		case "USER_INPUT":
			flush()
			turn := open(record.StepIndex, ts)
			turn.UserText = record.Content
			turn.Items = append(turn.Items, conversation.Item{
				Kind:      conversation.ItemKindUserMessage,
				Role:      "user",
				Text:      record.Content,
				Timestamp: ts,
				Source:    "agy:transcript",
			})

		case "PLANNER_RESPONSE":
			if current == nil {
				open(record.StepIndex, ts)
			}
			// A turn can hold several model steps (e.g. a tool call followed
			// by a final answer), so the turn's usage is the sum of every
			// PLANNER_RESPONSE that lands in it — matching TokenUsage's
			// documented "accumulated across the turn's model calls" meaning.
			// A step that reports no counters contributes nothing, so a
			// missing field is a zero value, never an error.
			if usage := record.tokenUsage(); usage.HasAny() {
				current.TokenUsage.InputTokens += usage.InputTokens
				current.TokenUsage.OutputTokens += usage.OutputTokens
				current.TokenUsage.CacheTokens += usage.CacheTokens
			}
			if record.Thinking != "" {
				current.Items = append(current.Items, conversation.Item{
					Kind:      conversation.ItemKindReasoning,
					Text:      record.Thinking,
					Timestamp: ts,
					Source:    "agy:transcript",
				})
			}
			if record.Content != "" {
				current.AssistantText += record.Content
				current.Items = append(current.Items, conversation.Item{
					Kind:      conversation.ItemKindAgentMessage,
					Role:      "assistant",
					Text:      record.Content,
					Timestamp: ts,
					Source:    "agy:transcript",
				})
			}
			for i, call := range record.ToolCalls {
				id := fmt.Sprintf("agy-step-%d-call-%d", record.StepIndex, i)
				input := normalizeToolArgs(call.Args)
				current.ToolCalls = append(current.ToolCalls, conversation.ToolCall{
					ID:        id,
					Name:      call.Name,
					Input:     input,
					Timestamp: ts,
				})
				current.Items = append(current.Items, conversation.Item{
					Kind:       conversation.ItemKindToolCall,
					Role:       "assistant",
					ID:         id,
					ToolCallID: id,
					ToolName:   call.Name,
					Input:      input,
					Timestamp:  ts,
					Source:     "agy:transcript",
				})
			}

		case "SYSTEM_MESSAGE":
			if current == nil {
				open(record.StepIndex, ts)
			}
			current.Items = append(current.Items, conversation.Item{
				Kind:      conversation.ItemKindAgentMessage,
				Role:      "system",
				Phase:     conversation.PhaseCommentary,
				Text:      record.Content,
				Timestamp: ts,
				Source:    "agy:transcript",
			})

		case "GENERIC":
			if current == nil {
				open(record.StepIndex, ts)
			}
			attachToolResult(current, record.Content, record.Status, ts)

		case "ERROR_MESSAGE":
			if current == nil {
				open(record.StepIndex, ts)
			}
			current.Status = conversation.TurnStatusFailed
			text := record.Error
			if text == "" {
				text = record.Content
			}
			current.Items = append(current.Items, conversation.Item{
				Kind:      conversation.ItemKindAgentMessage,
				Role:      "system",
				Text:      text,
				IsError:   true,
				Timestamp: ts,
				Source:    "agy:transcript",
			})
			markPendingCallFailed(current, text)

		default:
			// Not a shape this provider was verified against: preserve the
			// original line as an unknown item rather than dropping or
			// reinterpreting it.
			if current == nil {
				open(record.StepIndex, ts)
			}
			current.Items = append(current.Items, conversation.NewRawItem(conversation.ItemKindUnknown, ts, line.raw))
		}

		mergeStatus(current, record)
	}

	flush()
	return turns
}

func attachToolResult(turn *conversation.Turn, output, status string, ts time.Time) {
	isError := status == "ERROR"
	call := lastPendingCall(turn)
	if call == nil {
		turn.Items = append(turn.Items, conversation.Item{
			Kind:      conversation.ItemKindToolResult,
			Output:    output,
			IsError:   isError,
			Timestamp: ts,
			Source:    "agy:transcript",
		})
		return
	}
	call.Output = output
	call.IsError = isError
	turn.Items = append(turn.Items, conversation.Item{
		Kind:       conversation.ItemKindToolResult,
		ID:         call.ID,
		ToolCallID: call.ID,
		ToolName:   call.Name,
		Output:     output,
		IsError:    isError,
		Timestamp:  ts,
		Source:     "agy:transcript",
	})
}

func lastPendingCall(turn *conversation.Turn) *conversation.ToolCall {
	for i := len(turn.ToolCalls) - 1; i >= 0; i-- {
		if turn.ToolCalls[i].Output == "" && !turn.ToolCalls[i].IsError {
			return &turn.ToolCalls[i]
		}
	}
	return nil
}

func markPendingCallFailed(turn *conversation.Turn, message string) {
	call := lastPendingCall(turn)
	if call == nil {
		return
	}
	call.Output = message
	call.IsError = true
}

func mergeStatus(turn *conversation.Turn, record transcriptRecord) {
	if turn == nil {
		return
	}
	switch record.Status {
	case "ERROR":
		turn.Status = conversation.TurnStatusFailed
	case "RUNNING":
		if turn.Status != conversation.TurnStatusFailed {
			turn.Status = conversation.TurnStatusInProgress
		}
	case "DONE":
		if turn.Status != conversation.TurnStatusFailed {
			turn.Status = conversation.TurnStatusCompleted
		}
	}
}

// normalizeToolArgs keeps tool arguments JSON-shaped for the canonical
// ToolCall.Input field. The contract notes that string argument values may be
// JSON-quoted, so a quoted JSON object is unwrapped; any other string is
// preserved as a JSON string value rather than dropped.
func normalizeToolArgs(args json.RawMessage) json.RawMessage {
	trimmed := strings.TrimSpace(string(args))
	if trimmed == "" {
		return nil
	}
	var asString string
	if err := json.Unmarshal(args, &asString); err == nil {
		inner := strings.TrimSpace(asString)
		if inner != "" && json.Valid([]byte(inner)) {
			return json.RawMessage(inner)
		}
		encoded, err := json.Marshal(asString)
		if err == nil {
			return json.RawMessage(encoded)
		}
	}
	return append(json.RawMessage(nil), args...)
}
