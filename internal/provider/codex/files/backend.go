// Package files is the Codex on-disk "files" backend: the SQLite
// state-database reader (backed by the store subpackage) with a
// metadata-light rollout-tree fallback, plus the rollout-path resolution
// every Codex backend needs to satisfy the rollout-path contract.
//
// It owns no backend selection or circuit-breaking (that stays in the codex
// facade), so it can be swapped for the app-server backend without either
// side importing the other.
package files

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/yaleh/meta-cc/internal/locator/codex"

	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/provider/codex/store"
)

// Backend reads Codex history from the local Codex home: the highest
// schema-compatible state_N.sqlite threads table when one exists, otherwise
// (or after every candidate is unusable) the rollout trees.
type Backend struct {
	loc      *codex.CodexLocator
	maxLines int
}

// New builds a files backend over loc. A nil locator degrades to "nothing is
// available" rather than panicking, matching the provider's tolerance for a
// nil locator.
func New(loc *codex.CodexLocator) *Backend {
	return &Backend{loc: loc, maxLines: 500_000}
}

// Available reports whether there is any on-disk Codex session state to read
// at all: a plausible state database candidate or at least one rollout file.
// It deliberately does not probe the app-server (see codex.Provider).
func (b *Backend) Available() bool {
	if b.loc == nil {
		return false
	}
	if len(b.loc.SQLiteDBCandidates()) > 0 {
		return true
	}
	return hasRollouts(b.loc.SessionsRoot()) || hasRollouts(b.loc.ArchivedSessionsRoot())
}

func hasRollouts(root string) bool {
	found := false
	_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && filepath.Ext(path) == ".jsonl" {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

// ListSessions lists every session the files backend can find.
func (b *Backend) ListSessions(ctx context.Context) ([]conversation.Session, []string, error) {
	return b.ListSessionsFiltered(ctx, conversation.SessionFilter{})
}

// ListSessionsFiltered pushes filter.CWD into the SQLite WHERE clause (see
// store.ListSessionsFiltered) and records any per-row warnings (e.g. a
// corrupted threads-table row) so the caller can surface them via its own
// Warnings() rather than losing them — the caller's dispatch signature only
// carries a single result, so warnings from a successful-but-imperfect
// listing are returned alongside it.
func (b *Backend) ListSessionsFiltered(ctx context.Context, filter conversation.SessionFilter) ([]conversation.Session, []string, error) {
	var skipped []string
	for _, dbPath := range b.loc.SQLiteDBCandidates() {
		if err := store.CompatibleSchema(ctx, dbPath); err != nil {
			skipped = append(skipped, fmt.Sprintf("%s: %v", dbPath, err))
			continue
		}
		sessions, warnings, err := store.ListSessionsFiltered(ctx, dbPath, filter)
		if err != nil {
			skipped = append(skipped, fmt.Sprintf("%s: %v", dbPath, err))
			continue
		}
		if len(skipped) > 0 {
			warnings = append(warnings, stateDBWarning(skipped, "trying an older candidate; selected "+dbPath))
		}
		return sessions, warnings, nil
	}

	sessions, warnings, err := DiscoverRolloutSessions([]RolloutRoot{
		{Path: b.loc.SessionsRoot()},
		{Path: b.loc.ArchivedSessionsRoot(), Archived: true},
	}, filter)
	if len(skipped) > 0 {
		warnings = append(warnings, stateDBWarning(skipped, "no usable candidate remains; using cwd-enforced rollout fallback"))
	}
	return sessions, warnings, err
}

const maxStateDBWarningCandidates = 3

func stateDBWarning(skipped []string, action string) string {
	shown := skipped
	suffix := ""
	if len(shown) > maxStateDBWarningCandidates {
		shown = shown[:maxStateDBWarningCandidates]
		suffix = fmt.Sprintf("; and %d more", len(skipped)-len(shown))
	}
	return "codex files backend: unusable state database candidate(s): " + strings.Join(shown, "; ") + suffix + "; " + action
}

// GetSession reads exactly one session from the files backend, preferring
// the highest usable state database and falling back to the rollout trees.
// It returns any skipped-candidate diagnostics alongside the result.
func (b *Backend) GetSession(ctx context.Context, sessionID string) (conversation.Session, []string, error) {
	var skipped []string
	for _, dbPath := range b.loc.SQLiteDBCandidates() {
		if err := store.CompatibleSchema(ctx, dbPath); err != nil {
			skipped = append(skipped, fmt.Sprintf("%s: %v", dbPath, err))
			continue
		}
		session, err := store.GetSession(ctx, dbPath, sessionID)
		if err == nil || err == store.ErrSessionNotFound {
			if len(skipped) > 0 {
				return session, []string{stateDBWarning(skipped, "trying an older candidate; selected "+dbPath)}, err
			}
			return session, nil, err
		}
		skipped = append(skipped, fmt.Sprintf("%s: %v", dbPath, err))
	}
	sessions, warnings, err := DiscoverRolloutSessions([]RolloutRoot{
		{Path: b.loc.SessionsRoot()},
		{Path: b.loc.ArchivedSessionsRoot(), Archived: true},
	}, conversation.SessionFilter{SessionID: sessionID})
	if len(skipped) > 0 {
		warnings = append(warnings, stateDBWarning(skipped, "no usable candidate remains; using cwd-enforced rollout fallback"))
	}
	if err != nil {
		return conversation.Session{}, warnings, err
	}
	for _, session := range sessions {
		if session.ID == sessionID {
			return session, warnings, nil
		}
	}
	return conversation.Session{}, warnings, store.ErrSessionNotFound
}

// LoadTurns loads a session's turns from its rollout file.
func (b *Backend) LoadTurns(ctx context.Context, sessionID string) ([]conversation.Turn, []string, error) {
	session, warnings, err := b.GetSession(ctx, sessionID)
	if err != nil {
		return nil, warnings, err
	}
	turns, _, err := loadTurnsFromSession(session, b.maxLines)
	return turns, warnings, err
}
