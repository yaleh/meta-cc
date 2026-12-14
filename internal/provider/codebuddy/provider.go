// Package codebuddy is the CodeBuddy CLI session provider.
//
// It reads the transcript-only store verified in CODEBUDDY-001 and documented
// in docs/reference/codebuddy-history-model.md /
// tests/fixtures/codebuddy/conversation-schema.json. Unlike agy (summaries DB)
// and Codex (state SQLite), CodeBuddy has no metadata database: every session
// fact is derived from projects/<encoded-cwd>/<sessionId>.jsonl.
//
// The provider is deliberately evidence-bound:
//
//   - It consumes only record types and fields the contract documents.
//   - A malformed JSON line, a record with no type, a non-integer timestamp,
//     or a function_call.arguments value that is not a JSON-encoded string
//     fails closed with the transcript path and line number rather than being
//     coerced to a zero value.
//   - Tool calls and results are paired by callId, never by adjacency; an
//     unmatched call/result and a call/result name mismatch are preserved and
//     reported through the shared provider.WarningRecorder.
//   - A record type the contract does not model is preserved as
//     conversation.ItemKindUnknown (capped raw payload), never dropped.
//   - The project boundary is path.WithinProject, an exact physical-path
//     comparison, so a sibling/worktree directory that merely shares a name
//     is not admitted.
//   - Model identity, session title, and token usage are parsed from the
//     documented providerData/ai-title/summary surfaces (CODEBUDDY-003) and
//     projected onto the canonical Session/Turn fields, so the shared
//     query_session_signals(type="tokens") normalization path works for
//     CodeBuddy. A non-numeric token value fails closed with the transcript
//     path, field name, and line number rather than being coerced to zero.
package codebuddy

import (
	"context"
	"fmt"

	"github.com/yaleh/meta-cc/internal/conversation"
	cb "github.com/yaleh/meta-cc/internal/locator/codebuddy"
	projpath "github.com/yaleh/meta-cc/internal/locator/path"
	"github.com/yaleh/meta-cc/internal/provider"
)

var _ provider.Provider = (*Provider)(nil)

// ErrSessionNotFound aliases the locator's sentinel so callers of this
// package can errors.Is it without importing the locator.
var ErrSessionNotFound = cb.ErrSessionNotFound

// Provider is the CodeBuddy history provider. workingDir is the project
// boundary used to constrain listings: a session whose recorded cwd is a
// different physical project is excluded. An empty workingDir means "no
// boundary requested"; a session with no recorded cwd is kept as unknown
// rather than guessed at.
type Provider struct {
	locator    *cb.Locator
	workingDir string

	// WarningRecorder holds the per-file/per-session diagnostics a listing or
	// parse would otherwise have to drop silently (a corrupt transcript that
	// was skipped, an unmatched tool call, a call/result name mismatch). It is
	// the same shared accumulator every provider answers Warnings() with.
	provider.WarningRecorder
}

// NewProvider builds a CodeBuddy provider rooted at loc. workingDir may be
// empty, in which case listings are not project-constrained.
func NewProvider(loc *cb.Locator, workingDir string) *Provider {
	return &Provider{locator: loc, workingDir: workingDir}
}

func (p *Provider) ID() conversation.ProviderID {
	return conversation.ProviderCodebuddy
}

func (p *Provider) IsAvailable(context.Context) bool {
	return p.locator != nil && p.locator.Available()
}

func (p *Provider) ListSessions(ctx context.Context) ([]conversation.Session, error) {
	_ = ctx
	files, err := p.transcriptFiles()
	if err != nil {
		return nil, err
	}

	var sessions []conversation.Session
	for _, file := range files {
		if session, ok := p.sessionFromFile(file); ok {
			sessions = append(sessions, session)
		}
	}
	conversation.SortSessionsDeterministic(sessions)
	return sessions, nil
}

func (p *Provider) GetSession(ctx context.Context, sessionID string) (conversation.Session, error) {
	_ = ctx
	transcript, err := p.transcript(sessionID)
	if err != nil {
		return conversation.Session{}, err
	}
	data, err := parseTranscript(transcript)
	if err != nil {
		return conversation.Session{}, err
	}
	session := sessionFromData(sessionID, transcript, data)
	if !projpath.WithinProject(session.CWD, p.workingDir) {
		return conversation.Session{}, fmt.Errorf("%w: %q is outside project %s", ErrSessionNotFound, sessionID, p.workingDir)
	}
	return session, nil
}

func (p *Provider) LoadTurns(ctx context.Context, sessionID string) ([]conversation.Turn, error) {
	_ = ctx
	transcript, err := p.transcript(sessionID)
	if err != nil {
		return nil, err
	}
	data, err := parseTranscript(transcript)
	if err != nil {
		return nil, err
	}
	p.Record(data.warnings...)
	if !projpath.WithinProject(data.cwd, p.workingDir) {
		return nil, fmt.Errorf("%w: %q is outside project %s", ErrSessionNotFound, sessionID, p.workingDir)
	}
	return data.turns, nil
}

// transcript validates the session id and resolves its file. The locator
// validation is the fail-closed gate for "../..", separators, and absolute
// paths before any join.
func (p *Provider) transcript(sessionID string) (string, error) {
	if p.locator == nil || p.locator.Root() == "" {
		return "", fmt.Errorf("codebuddy locator has no root: set %s or ensure $HOME is available", cb.CodebuddyRootEnv)
	}
	if err := p.locator.ValidateSessionID(sessionID); err != nil {
		return "", err
	}
	return p.locator.FindTranscript(sessionID)
}
