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
//
// The implementation is split by concern: this file holds the Provider type
// and its provider.Provider identity plus session lookup/turn loading;
// sessions.go the listing and cursor pagination path; summaries.go the
// summaries-database projection; transcript.go the transcript parser and turn
// builder; models.go the bounded model/token enrichment.
package agy

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/yaleh/meta-cc/internal/locator/agy"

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
