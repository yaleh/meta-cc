package codebuddy

// Session listing: the transcript inventory every listing path shares, the
// bounded keyset/offset pagination surface (ListSessionsPage /
// FetchSessionsBounded), and the provider metadata bag the FTS index reads.
//
// CodeBuddy has no metadata database, so nothing can page on a stored index.
// The bounded path therefore pages over an inventory of transcript PATHS
// ordered by (file mtime DESC, path ASC) and fully parses only the transcripts
// in the current page. That bounds per-call parse work to O(page size)
// transcripts instead of walking every transcript in the corpus, which is the
// defect this closes (docs/reference/codebuddy-history-model.md §"No metadata
// database exists"). Mtime is the settled stand-in for the session's own
// UpdatedAt: it is the transcript's last write. The canonical
// conversation.SortSessionsDeterministic order still applies to the sessions a
// page returns and to the collected bounded result, so a corpus that fits in
// one page is indistinguishable from a full listing.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/yaleh/meta-cc/internal/conversation"
	cb "github.com/yaleh/meta-cc/internal/locator/codebuddy"
	projpath "github.com/yaleh/meta-cc/internal/locator/path"
)

// codebuddySessionPageSize is how many transcripts one ListSessionsPage call
// parses (and how many inventory positions FetchSessionsBounded consumes per
// iteration). It bounds the per-call transcript parse work.
const codebuddySessionPageSize = 128

// transcriptPathExtensionKey is the Session.Extensions field carrying the
// absolute transcript path. ftsindex.DefaultSourceMeta resolves it and uses the
// file's (size, mtime) as the reindex fingerprint, with UpdatedAt as the
// fallback when the file cannot be stat'd.
const transcriptPathExtensionKey = "transcript_path"

// SessionPage is one page of a cursor-based CodeBuddy session listing.
// NextCursor is empty when the transcript inventory has been exhausted.
type SessionPage struct {
	Sessions   []conversation.Session
	NextCursor string
}

// codebuddyPageCursor is the opaque offset into the transcript inventory
// order (file mtime DESC, path ASC). An offset is stable across calls as long
// as the corpus does not change; a transcript created/deleted/touched between
// pages can shift a row, which is the ordinary trade of offset pagination.
type codebuddyPageCursor struct {
	Offset int `json:"o"`
}

func encodeSessionCursor(offset int) string {
	raw, _ := json.Marshal(codebuddyPageCursor{Offset: offset})
	return base64.RawURLEncoding.EncodeToString(raw)
}

// decodeSessionCursor validates an opaque cursor. An empty cursor is the start
// of the listing; a malformed one is a diagnostic error rather than a silently
// restarted (duplicate) or truncated listing.
func decodeSessionCursor(cursor string) (codebuddyPageCursor, error) {
	if cursor == "" {
		return codebuddyPageCursor{}, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return codebuddyPageCursor{}, fmt.Errorf("codebuddy: invalid session cursor %q: %w", cursor, err)
	}
	var key codebuddyPageCursor
	if err := json.Unmarshal(raw, &key); err != nil {
		return codebuddyPageCursor{}, fmt.Errorf("codebuddy: invalid session cursor %q: %w", cursor, err)
	}
	if key.Offset < 0 {
		return codebuddyPageCursor{}, fmt.Errorf("codebuddy: invalid session cursor %q: negative offset", cursor)
	}
	return key, nil
}

// transcriptFile is one validated <sessionId>.jsonl transcript in the store.
type transcriptFile struct {
	id      string
	path    string
	modTime time.Time
}

// transcriptFiles inventories the store: every project directory is read, each
// session id is lexically validated, and the files are ordered by (mtime DESC,
// path ASC) so a bounded page is deterministic. It reads directory entries and
// file metadata only — never transcript content.
func (p *Provider) transcriptFiles() ([]transcriptFile, error) {
	if p.locator == nil || p.locator.Root() == "" {
		return nil, fmt.Errorf("codebuddy locator has no root: set %s or ensure $HOME is available", cb.CodebuddyRootEnv)
	}
	dirs, err := p.locator.ListProjectDirs()
	if err != nil {
		return nil, err
	}

	var files []transcriptFile
	for _, dir := range dirs {
		entries, readErr := os.ReadDir(dir)
		if readErr != nil {
			// An unreadable project directory is a diagnostic, not a reason to
			// hide every other project: record it and continue.
			p.Record(fmt.Sprintf("codebuddy project directory %s: %v", dir, readErr))
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".jsonl") {
				continue
			}
			id := strings.TrimSuffix(entry.Name(), ".jsonl")
			if err := p.locator.ValidateSessionID(id); err != nil {
				p.Record(fmt.Sprintf("codebuddy transcript %s: %v", entry.Name(), err))
				continue
			}
			info, infoErr := entry.Info()
			if infoErr != nil {
				p.Record(fmt.Sprintf("codebuddy transcript %s: %v", entry.Name(), infoErr))
				continue
			}
			files = append(files, transcriptFile{
				id:      id,
				path:    filepath.Join(dir, entry.Name()),
				modTime: info.ModTime(),
			})
		}
	}

	sort.Slice(files, func(i, j int) bool {
		if !files[i].modTime.Equal(files[j].modTime) {
			return files[i].modTime.After(files[j].modTime)
		}
		return files[i].path < files[j].path
	})
	return files, nil
}

// sessionFromFile parses one inventoried transcript and projects its listing
// metadata. A corrupt/unreadable transcript is recorded as a diagnostic and
// skipped, never allowed to hide the rest of the listing. The project boundary
// is the shared exact-physical-path predicate (path.WithinProject): a session
// recorded for a sibling/worktree directory is excluded unless the process
// opted into worktree attribution.
func (p *Provider) sessionFromFile(file transcriptFile) (conversation.Session, bool) {
	data, err := parseTranscript(file.path)
	if err != nil {
		p.Record(err.Error())
		return conversation.Session{}, false
	}
	if !projpath.WithinProject(data.cwd, p.workingDir) {
		return conversation.Session{}, false
	}
	return sessionFromData(file.id, file.path, data), true
}

// sessionFromData projects parsed transcript data onto the canonical listing
// Session. transcriptPath is recorded in Extensions so the FTS index can use
// the file's size/mtime as its invalidation fingerprint.
func sessionFromData(id, transcriptPath string, data sessionData) conversation.Session {
	return conversation.Session{
		ID:         id,
		Provider:   conversation.ProviderCodebuddy,
		Title:      data.title,
		CWD:        data.cwd,
		Model:      data.model,
		CreatedAt:  data.createdAt,
		UpdatedAt:  data.updatedAt,
		TokenUsage: data.tokenUsage,
		Extensions: sessionExtensions(id, transcriptPath),
	}
}

// sessionExtensions builds the provider metadata bag. transcript_path is the
// absolute transcript whose (size, mtime) fp the FTS index fingerprints; it is
// omitted only when no path is known, which makes the index fall back to
// UpdatedAt.
func sessionExtensions(sessionID, transcriptPath string) json.RawMessage {
	fields := map[string]string{
		"source": "codebuddy:" + sessionID,
	}
	if transcriptPath != "" {
		fields[transcriptPathExtensionKey] = transcriptPath
	}
	ext, _ := json.Marshal(fields)
	return ext
}

// listingFilter removes the dimensions the provider itself has already
// enforced. The project boundary is enforced physically by workingDir
// (path.WithinProject), so re-applying the byte-exact filter.CWD comparison
// would drop a session whose recorded cwd is a symlinked spelling of the
// project. The exact-session selector is a fast path handled before listing.
func (p *Provider) listingFilter(filter conversation.SessionFilter) conversation.SessionFilter {
	if p.workingDir != "" {
		filter.CWD = ""
	}
	filter.SessionID = ""
	return filter
}

// ListSessionsPage returns one page of CodeBuddy session metadata. It is the
// pagination surface behind FetchSessionsBounded and is exported (mirroring the
// Codex and agy providers' ListSessionsPage) for callers that want to drive the
// pages themselves.
//
// The page is drawn from the transcript inventory only: transcripts are ordered
// by (mtime DESC, path ASC) and exactly one page's worth is parsed, so a caller
// that only needs the first N sessions never parses the rest of the corpus.
func (p *Provider) ListSessionsPage(ctx context.Context, filter conversation.SessionFilter, cursor string) (SessionPage, error) {
	return p.listSessionsPage(ctx, filter, cursor, codebuddySessionPageSize)
}

// listSessionsPage is ListSessionsPage with an explicit page size (the
// package's own tests drive small pages through it).
func (p *Provider) listSessionsPage(ctx context.Context, filter conversation.SessionFilter, cursor string, pageSize int) (SessionPage, error) {
	_ = ctx
	if pageSize <= 0 {
		pageSize = codebuddySessionPageSize
	}
	key, err := decodeSessionCursor(cursor)
	if err != nil {
		return SessionPage{}, err
	}

	// An exact lookup has no page semantics; answer it with the one session,
	// which the provider has already boundary-checked.
	if filter.SessionID != "" {
		session, err := p.GetSession(ctx, filter.SessionID)
		if err != nil {
			return SessionPage{}, err
		}
		exact := p.listingFilter(filter)
		return SessionPage{Sessions: conversation.ApplyFilter([]conversation.Session{session}, exact)}, nil
	}

	files, err := p.transcriptFiles()
	if err != nil {
		return SessionPage{}, err
	}
	if key.Offset > len(files) {
		key.Offset = len(files)
	}
	end := key.Offset + pageSize
	if end > len(files) {
		end = len(files)
	}

	pageFilter := p.listingFilter(filter)
	sessions := make([]conversation.Session, 0, end-key.Offset)
	for _, file := range files[key.Offset:end] {
		session, ok := p.sessionFromFile(file)
		if !ok {
			continue
		}
		if pageFilter.Matches(session) {
			sessions = append(sessions, session)
		}
	}
	conversation.SortSessionsDeterministic(sessions)

	page := SessionPage{Sessions: sessions}
	if end < len(files) {
		page.NextCursor = encodeSessionCursor(end)
	}
	return page, nil
}

// FetchSessionsBounded is CodeBuddy's bounded counterpart to ListSessions: it
// pages through ListSessionsPage only until enough sessions matching filter
// have been collected to satisfy limit, or the transcript inventory is
// exhausted, instead of parsing the whole corpus. It mirrors the Codex/agy
// bounded entry points and keeps the same semantics: limit <= 0 falls back to
// the full listing, the collected result is re-sorted with the canonical order,
// and a failure after at least one page succeeded degrades to the sessions
// collected so far plus a resumable-cursor warning rather than discarding them.
//
// A bounded fetch trades the exact whole-corpus "true most-recent N" guarantee
// for boundedness: the inventory is ordered by transcript mtime (recency), and
// the final canonical sort/trim only orders the sessions actually fetched.
func (p *Provider) FetchSessionsBounded(ctx context.Context, filter conversation.SessionFilter, limit int) ([]conversation.Session, error) {
	return p.fetchSessionsBounded(ctx, filter, limit, codebuddySessionPageSize)
}

// fetchSessionsBounded is FetchSessionsBounded with an explicit page size.
func (p *Provider) fetchSessionsBounded(ctx context.Context, filter conversation.SessionFilter, limit, pageSize int) ([]conversation.Session, error) {
	if limit <= 0 {
		sessions, err := p.ListSessions(ctx)
		if err != nil {
			return nil, err
		}
		return conversation.ApplyFilter(sessions, p.listingFilter(filter)), nil
	}

	var collected []conversation.Session
	cursor := ""
	for {
		page, err := p.listSessionsPage(ctx, filter, cursor, pageSize)
		if err != nil {
			if len(collected) == 0 {
				// No progress yet: preserve fail-fast rather than turning a
				// broken store into a silently empty listing.
				return nil, err
			}
			p.Record(fmt.Sprintf(
				"codebuddy FetchSessionsBounded: page fetch failed after collecting %d session(s), resume from cursor=%q: %v",
				len(collected), cursor, err))
			break
		}
		collected = append(collected, page.Sessions...)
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
