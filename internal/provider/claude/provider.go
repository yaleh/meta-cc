package claude

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/yaleh/meta-cc/internal/locator/path"
	"github.com/yaleh/meta-cc/internal/locator/session"
	"github.com/yaleh/meta-cc/internal/locator/sessionfile"

	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/locator"
	"github.com/yaleh/meta-cc/internal/provider"
)

var _ provider.Provider = (*Provider)(nil)

// errNoMessageEntries marks a session file that is readable and well-formed
// but contains no user/assistant message entries — the "stub" Claude Code
// writes at session start (only mode/permission-mode/system metadata) before
// any turn is exchanged. It is a benign, expected state with nothing
// queryable to report, distinct from a genuine I/O or parse failure, so a
// targeted GetSession for such a file still reports "nothing here" rather
// than pretending the file is absent.
//
// DIR-094: the sentinel itself (and the rule it encodes) now lives in
// internal/locator, shared with the analysis loaders, because the verdict on
// a given file must be the same no matter which corpus-enumerating path reads
// it. This alias keeps the existing errors.Is call sites and tests working.
var errNoMessageEntries = sessionfile.ErrNoMessageEntries

type Provider struct {
	locator    *session.SessionLocator
	workingDir string

	// WarningRecorder holds the per-file diagnostics accumulated by this
	// Provider's corpus-enumerating calls — one entry per session file that
	// was excluded from a listing, in the canonical
	// sessionfile.SessionFileExclusion.Warning() form. Never cleared, so callers
	// see the full history for the instance; the query_sessions handler
	// constructs a fresh Provider per call and folds these into its response
	// warnings (DIR-094). Shared with the codex and agy providers so all three
	// answer "what did you quietly drop?" identically.
	provider.WarningRecorder
}

func NewProvider(loc *session.SessionLocator, workingDir string) *Provider {
	return &Provider{locator: loc, workingDir: workingDir}
}

func (p *Provider) ID() conversation.ProviderID {
	return conversation.ProviderClaude
}

func (p *Provider) IsAvailable(context.Context) bool {
	if p.locator == nil {
		return false
	}
	root := os.Getenv("META_CC_PROJECTS_ROOT")
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return false
		}
		root = filepath.Join(home, ".claude", "projects")
	}
	_, err := os.Stat(root)
	return err == nil
}

func (p *Provider) ListSessions(ctx context.Context) ([]conversation.Session, error) {
	_ = ctx
	projectPath, err := locator.ResolveWorkingDir(p.workingDir)
	if err != nil {
		return nil, err
	}

	// Claude's store is keyed by the session's CWD hash, so the project
	// boundary is "which project corpus to enumerate". Under the default
	// exact policy that is exactly projectPath, preserving the historical
	// behavior. With the opt-in worktree attribution enabled,
	// path.ProjectPaths also yields each linked worktree root, and the
	// worktree sessions are attributed to the main project instead of being
	// invisible through query_sessions.
	corpora := path.ProjectPaths(projectPath)
	files := make([]string, 0)
	var firstErr error
	for _, corpus := range corpora {
		listed, listErr := p.locator.AllTranscriptsFromProject(corpus)
		if listErr != nil {
			// The main project's failure stays fatal (unchanged); a
			// worktree corpus is best-effort, so its failure is recorded
			// rather than erasing the rest of the listing.
			if firstErr == nil {
				firstErr = listErr
			}
			if corpus != corpora[0] {
				p.Record(fmt.Sprintf("worktree project %q: %v", corpus, listErr))
			}
			continue
		}
		files = append(files, listed...)
	}
	if len(files) == 0 && firstErr != nil {
		return nil, firstErr
	}

	sessions := make([]conversation.Session, 0, len(files))
	for _, file := range files {
		entries, parseErr := parseClaudeEntries(file)
		// DIR-094: this is a corpus enumeration, so a single file's problem
		// must never fail the batch. Every exclusion — a zero-message stub
		// (the 2026-07-30 / 8eda8f4e failure), an unreadable file, anything
		// else — is skipped AND recorded, so the caller can surface it
		// instead of the listing either aborting or losing data silently.
		if exclusion := sessionfile.ExclusionFor(file, len(entries), parseErr); exclusion != nil {
			p.Record(exclusion.Warning())
			continue
		}
		sessions = append(sessions, sessionFromEntries(file, entries))
	}
	return sessions, nil
}

func (p *Provider) GetSession(ctx context.Context, sessionID string) (conversation.Session, error) {
	_ = ctx
	file, err := p.findSessionFile(sessionID)
	if err != nil {
		return conversation.Session{}, err
	}
	return p.sessionFromFile(file)
}

func (p *Provider) LoadTurns(ctx context.Context, sessionID string) ([]conversation.Turn, error) {
	_ = ctx
	file, err := p.findSessionFile(sessionID)
	if err != nil {
		return nil, err
	}
	entries, err := parseClaudeEntries(file)
	if err != nil {
		return nil, err
	}

	pairs := buildTurns(entries)
	resultsByAssistantUUID := userByParentUUID(entries)
	turns := make([]conversation.Turn, 0, len(pairs))
	for idx, pair := range pairs {
		ts := time.Time{}
		if pair.user != nil {
			ts, _ = time.Parse(time.RFC3339, pair.user.Timestamp)
		} else if pair.assistant != nil {
			ts, _ = time.Parse(time.RFC3339, pair.assistant.Timestamp)
		}
		ts = ts.UTC()
		id := fmt.Sprintf("%s-%d", sessionID, idx+1)
		userText := entryText(pair.user)
		assistantText := entryText(pair.assistant)
		calls := joinToolCalls(pair, resultsByAssistantUUID)
		status := conversation.TurnStatusInProgress
		if pair.assistant != nil {
			status = conversation.TurnStatusCompleted
		}
		turns = append(turns, conversation.Turn{
			ID:            id,
			Status:        status,
			UserText:      userText,
			AssistantText: assistantText,
			ToolCalls:     calls,
			Items:         itemsFromPair(id, userText, assistantText, calls, ts),
			Timestamp:     ts,
		})
	}
	return turns, nil
}

// FilePath extracts the on-disk JSONL path recorded for a Claude session
// (stored in session.Extensions by sessionFromFile). Callers that need the
// raw file backing a Claude session — e.g. Stage 1 discovery tools — should
// use this instead of re-deriving the path themselves.
func FilePath(session conversation.Session) (string, error) {
	var ext struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(session.Extensions, &ext); err != nil {
		return "", err
	}
	if ext.Path == "" {
		return "", fmt.Errorf("missing path for session %s", session.ID)
	}
	return ext.Path, nil
}

// SessionFromFile projects one Claude transcript path into a Session — the
// inverse of FilePath, and the entry point for a caller that already holds a
// transcript path rather than a session id. It applies the same exclusion
// rule as every other single-file read (sessionfile.ExclusionFor) so a file is
// never judged healthy here and empty elsewhere: a path that carries no
// message entries is reported as errNoMessageEntries rather than as a
// zero-valued Session.
//
// This is what makes a subagent transcript ATTRIBUTABLE without going through
// the session-id lookup: the path is the evidence (see subagentPathInfo), so
// a caller that already holds a path — e.g. one obtained from the two-stage
// discovery tools — gets is_subagent/parent_thread_id back instead of an
// anonymous transcript.
func SessionFromFile(file string) (conversation.Session, error) {
	entries, err := parseClaudeEntries(file)
	if exclusion := sessionfile.ExclusionFor(file, len(entries), err); exclusion != nil {
		return conversation.Session{}, fmt.Errorf("%w in %s", exclusion.Err, file)
	}
	return sessionFromEntries(file, entries), nil
}

// sessionFromFile is the single-file read used by GetSession and
// findSessionFile. Unlike ListSessions it is a targeted lookup, not a corpus
// enumeration: there is no "rest of the batch" to protect, so an unusable
// file is reported as an error to its caller rather than skipped. It applies
// the same exclusion rule as ListSessions (sessionfile.ExclusionFor) so a file is
// never judged healthy on one path and empty on another — only the response
// to that verdict differs.
func (p *Provider) sessionFromFile(file string) (conversation.Session, error) {
	return SessionFromFile(file)
}
