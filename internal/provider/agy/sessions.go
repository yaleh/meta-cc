package agy

// Session listing: the unbounded metadata walk (driven from provider.go), the
// cursor/keyset pagination path, and the session projections built from the
// summaries table or the on-disk layout.

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/yaleh/meta-cc/internal/locator/agy"
	"github.com/yaleh/meta-cc/internal/locator/path"

	"github.com/yaleh/meta-cc/internal/conversation"
)

// ── Bounded (cursor) listing ────────────────────────────────────────────────
//
// ListSessionsFiltered in provider.go always walks the whole summaries table.
// The DIR-034-style bounded path below reads the same metadata one keyset page
// at a time, in the same order (CreatedAt DESC, conversation ID ASC), so a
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
