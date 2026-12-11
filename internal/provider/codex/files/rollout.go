package files

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/yaleh/meta-cc/internal/locator/codex"

	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/provider/codex/rollout"
	"github.com/yaleh/meta-cc/internal/provider/codex/store"
)

// Rollout-path resolution and discovery.
//
// The event-stream parser itself lives in the rollout subpackage (mirroring
// appserver): it has no dependency on the SQLite/discovery layer, while path
// resolution below does — so the dependency points one way, from files to
// rollout.

func loadTurnsFromSession(session conversation.Session, maxLines int) ([]conversation.Turn, conversation.TokenUsage, error) {
	path, err := RolloutPath(session)
	if err != nil {
		return nil, conversation.TokenUsage{}, err
	}
	return rollout.ParseFile(path, maxLines)
}

// ErrRolloutPathUnavailable reports that a session carries no on-disk
// rollout path, so the raw rollout file backing it cannot be named. It is
// the *defined degradation* of the rollout-path contract (see
// AttachRolloutPaths): a single session whose file genuinely cannot be
// located is reported as unavailable to the caller that asked for that one
// session, rather than as an untyped error indistinguishable from a real
// failure. Callers that enumerate many sessions should treat it per
// session (skip/report) instead of aborting the whole listing.
var ErrRolloutPathUnavailable = errors.New("rollout path unavailable")

// RolloutPath extracts the on-disk rollout file path recorded for a Codex
// session (stored in session.Extensions by whichever backend produced the
// session). Callers that need the raw file backing a Codex session — e.g.
// Stage 1 discovery tools — should use this instead of re-deriving the path
// themselves.
//
// The rollout-path contract is: every session the Codex provider lists
// carries this field, whichever backend answered (see AttachRolloutPaths for
// the backend that cannot supply it natively). This accessor therefore
// reports a missing value as ErrRolloutPathUnavailable rather than assuming
// it and failing the caller.
func RolloutPath(session conversation.Session) (string, error) {
	path := RolloutPathOf(session)
	if path == "" {
		return "", fmt.Errorf("%w: missing rollout_path for session %s", ErrRolloutPathUnavailable, session.ID)
	}
	return path, nil
}

// RolloutPathOf reads the rollout_path extension field, returning "" when it
// is absent, empty, or the extension blob is unparseable — the same
// "unknown metadata" convention the SQLite scanner uses.
func RolloutPathOf(session conversation.Session) string {
	if len(session.Extensions) == 0 {
		return ""
	}
	var ext struct {
		RolloutPath string `json:"rollout_path"`
	}
	if err := json.Unmarshal(session.Extensions, &ext); err != nil {
		return ""
	}
	return ext.RolloutPath
}

// SetRolloutPath records path as the session's rollout_path extension,
// merging it into whatever extension fields the producing backend already
// set (the app-server backend's backend/session_id/source record) so nothing
// a backend reported is lost. Values are carried through as raw JSON, so an
// existing nested/null field survives the round-trip unchanged.
func SetRolloutPath(session *conversation.Session, path string) error {
	ext := map[string]json.RawMessage{}
	if len(session.Extensions) > 0 {
		if err := json.Unmarshal(session.Extensions, &ext); err != nil {
			ext = map[string]json.RawMessage{}
		}
	}
	encoded, err := json.Marshal(path)
	if err != nil {
		return err
	}
	ext["rollout_path"] = encoded
	merged, err := json.Marshal(ext)
	if err != nil {
		return err
	}
	session.Extensions = merged
	return nil
}

// AttachRolloutPaths upholds the rollout-path contract for sessions that
// arrived from a backend (the app-server) which cannot name the on-disk file
// backing them: every Codex session the provider lists must carry the
// rollout file, because Stage 1 discovery (rawfiles.SelectCodexFiles) and
// FTS indexing consume that field directly and have no way to obtain it
// themselves.
//
// thread/list and thread/read cannot supply it — the app-server protocol has
// no rollout-path field at all (see docs/reference/codex-app-server.md) — so
// for the sessions that arrive without one the path is resolved from the
// same local Codex state the files backend reads (IndexRolloutPaths), rather
// than re-derived from scratch. Sessions already carrying a path are left
// untouched, and the index is only built when at least one session actually
// lacks one, so the files-backed paths pay nothing.
//
// A session whose file genuinely cannot be located keeps an empty
// rollout_path: RolloutPath then reports that one session as
// ErrRolloutPathUnavailable, instead of the discovery call hard-failing for
// the whole corpus.
func AttachRolloutPaths(ctx context.Context, loc *codex.CodexLocator, sessions []conversation.Session) {
	if loc == nil {
		return
	}
	missing := false
	for _, session := range sessions {
		if RolloutPathOf(session) == "" {
			missing = true
			break
		}
	}
	if !missing {
		return
	}
	if len(sessions) == 1 {
		// One lookup cannot amortize the corpus scan IndexRolloutPaths
		// performs (and this is the LoadTurns/GetSession hot path), so a
		// single session is resolved directly.
		if path := ResolveRolloutPath(ctx, loc, sessions[0].ID); path != "" {
			_ = SetRolloutPath(&sessions[0], path)
		}
		return
	}
	byID := IndexRolloutPaths(ctx, loc)
	for i := range sessions {
		if RolloutPathOf(sessions[i]) != "" {
			continue
		}
		if path := byID[sessions[i].ID]; path != "" {
			_ = SetRolloutPath(&sessions[i], path)
		}
	}
}

// IndexRolloutPaths maps every Codex session ID known to the local Codex
// state to the rollout file that backs it. It reads the two sources the
// files backends already use, in the order they are authoritative:
//
//  1. the highest-compatible state_N.sqlite threads table, whose
//     rollout_path column records the file for every indexed thread;
//  2. the rollout trees themselves, as a fallback for installs with no
//     usable database (the same cwd-enforced enumeration
//     DiscoverRolloutSessions performs).
//
// It exists so a backend that cannot name files natively (app-server) can
// still honour the rollout-path contract without re-deriving anything the
// local state already records. A nil locator, or one pointing at no Codex
// state, yields an empty index rather than an error: resolution is
// best-effort and its absence is reported per session by RolloutPath.
func IndexRolloutPaths(ctx context.Context, loc *codex.CodexLocator) map[string]string {
	byID := make(map[string]string)
	if loc == nil {
		return byID
	}
	for _, dbPath := range loc.SQLiteDBCandidates() {
		sessions, _, err := store.ListSessionsFiltered(ctx, dbPath, conversation.SessionFilter{})
		if err != nil {
			continue
		}
		recordRolloutPaths(byID, sessions)
		break
	}
	sessions, _, _ := DiscoverRolloutSessions([]RolloutRoot{
		{Path: loc.SessionsRoot()},
		{Path: loc.ArchivedSessionsRoot(), Archived: true},
	}, conversation.SessionFilter{})
	recordRolloutPaths(byID, sessions)
	return byID
}

// ResolveRolloutPath looks up ONE session's rollout file in the local Codex
// state: the single-session counterpart of IndexRolloutPaths, for callers
// (GetSession, and therefore LoadTurns) that would otherwise pay a
// whole-corpus scan per call for a single lookup.
//
// It consults the same two sources, in the same order, but touches only what
// the one lookup needs: an indexed threads-table row, then a filename match
// against the rollout trees (a rollout file is named
// rollout-<timestamp>-<session-id>.jsonl, so the ID identifies it without
// opening anything). Returns "" when the session cannot be located; the
// caller keeps the session and lets RolloutPath report it as unavailable.
func ResolveRolloutPath(ctx context.Context, loc *codex.CodexLocator, sessionID string) string {
	if loc == nil || sessionID == "" {
		return ""
	}
	for _, dbPath := range loc.SQLiteDBCandidates() {
		session, err := store.GetSession(ctx, dbPath, sessionID)
		if err != nil {
			continue
		}
		if path := RolloutPathOf(session); path != "" {
			return path
		}
		break
	}
	for _, root := range []string{loc.SessionsRoot(), loc.ArchivedSessionsRoot()} {
		if path := findRolloutFile(root, sessionID); path != "" {
			return path
		}
	}
	return ""
}

// findRolloutFile returns the rollout file under root whose name embeds
// sessionID, or "" if there is none. Only the entry name is inspected — the
// file is never opened — and the walk stops at the first match.
func findRolloutFile(root, sessionID string) string {
	suffix := "-" + sessionID + ".jsonl"
	found := ""
	_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(entry.Name(), suffix) {
			return nil
		}
		found = path
		return filepath.SkipAll
	})
	return found
}

// recordRolloutPaths adds each session's rollout path to dst, never
// overwriting an entry already present: the SQLite lookup runs first, so its
// recorded path wins over the rollout-tree fallback for the same session.
func recordRolloutPaths(dst map[string]string, sessions []conversation.Session) {
	for _, session := range sessions {
		if session.ID == "" || dst[session.ID] != "" {
			continue
		}
		if path := RolloutPathOf(session); path != "" {
			dst[session.ID] = path
		}
	}
}
