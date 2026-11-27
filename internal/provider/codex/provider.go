package codex

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/locator"
	"github.com/yaleh/meta-cc/internal/provider"
	"github.com/yaleh/meta-cc/internal/provider/codex/appserver"
	"github.com/yaleh/meta-cc/internal/provider/codex/files"
)

var _ provider.Provider = (*Provider)(nil)

// circuitBreakerThreshold/circuitBreakerCooldown: in ModeAuto, after this
// many consecutive app-server failures, skip attempting the app-server
// backend for circuitBreakerCooldown (falling straight through to files)
// rather than paying its full startup/handshake timeout on every call
// against a backend that's clearly not working right now.
const (
	circuitBreakerThreshold = 3
	circuitBreakerCooldown  = 60 * time.Second
)

// Provider is the Codex history provider. Depending on Mode it consults the
// app-server backend, the files (SQLite/rollout) backend, or both (auto,
// preferring app-server with fallback to files). See ResolveMode.
//
// IsAvailable deliberately reflects only the files backend's on-disk state
// (pre-DIR-029 behavior, unchanged): it answers "is there Codex session
// state to read at all", not "which backend would ModeAuto pick" — probing
// app-server availability requires either a real subprocess spawn or a
// bounded external `codex --version` call, and IsAvailable is called
// frequently (e.g. by rawfiles.NewRegistry) in contexts, including this
// package's own pre-existing tests, that must not depend on whether a
// `codex` binary happens to be installed on the host.
//
// The Provider owns backend selection, dispatch, the circuit breaker, and
// warning accumulation; the two backends themselves live in appserver and
// files (with SQLite access in files/store), so this package stays a facade.
type Provider struct {
	locator  *locator.CodexLocator
	maxLines int
	mode     Mode

	appServer *appserver.Backend
	files     *files.Backend

	mu                  sync.Mutex
	lastBackend         string
	warnings            []string
	consecutiveFailures int
	circuitOpenUntil    time.Time
}

// NewProvider builds a Codex provider using the backend mode from
// META_CC_CODEX_BACKEND (default ModeAuto). NewProvider has no error
// return (an existing, depended-upon signature — see
// internal/provider/rawfiles), so an invalid env value falls back to
// ModeAuto with a warning recorded (visible via Warnings()) rather than
// failing construction.
func NewProvider(loc *locator.CodexLocator) *Provider {
	mode, err := ResolveMode()
	p := newProvider(loc, mode, appserver.NewBackend(loc))
	if err != nil {
		p.mode = ModeAuto
		p.warnings = append(p.warnings, err.Error())
	}
	return p
}

// NewProviderWithMode builds a Codex provider with an explicit mode,
// bypassing META_CC_CODEX_BACKEND. Exposed for callers that need
// programmatic control over backend selection.
func NewProviderWithMode(loc *locator.CodexLocator, mode Mode) *Provider {
	return newProvider(loc, mode, appserver.NewBackend(loc))
}

func newProvider(loc *locator.CodexLocator, mode Mode, appServer *appserver.Backend) *Provider {
	return &Provider{
		locator:   loc,
		maxLines:  500_000,
		mode:      mode,
		appServer: appServer,
		files:     files.New(loc),
	}
}

func (p *Provider) ID() conversation.ProviderID {
	return conversation.ProviderCodex
}

func (p *Provider) IsAvailable(context.Context) bool {
	return p.files.Available()
}

// Backend reports which backend last supplied a ListSessions/GetSession/
// LoadTurns result ("app_server" or "files"), or "" if none has completed
// yet. This is the "reports which backend supplied results" provenance the
// Contract requires for ModeAuto, but is populated in every mode.
func (p *Provider) Backend() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.lastBackend
}

// Warnings returns structured (human-readable) warnings accumulated across
// this Provider's lifetime — app-server connection/call failures in
// ModeAuto, circuit-breaker state changes, files-backend candidate
// fallbacks, and an invalid META_CC_CODEX_BACKEND value falling back to
// ModeAuto. Never cleared, so callers get the full diagnostic history for a
// Provider instance.
func (p *Provider) Warnings() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.warnings...)
}

// DetectAppServer runs a cheap, bounded `codex --version` check (see
// appserver.DetectCLIVersion) and reports whether an app-server backend is
// installed and satisfies appserver.MinSupportedVersion. This is an
// operational diagnostic — e.g. for a future "why is meta-cc using files
// instead of app_server" CLI command — and is independent of IsAvailable
// (which only reflects files-backend state) and of Mode (it never actually
// spawns the app-server or performs the initialize handshake, so success
// here doesn't guarantee ListSessions/GetSession/LoadTurns will succeed
// against app_server).
func (p *Provider) DetectAppServer(ctx context.Context) appserver.DetectResult {
	return p.appServer.Available(ctx)
}

func (p *Provider) ListSessions(ctx context.Context) ([]conversation.Session, error) {
	return dispatch(p, ctx, p.appServerListSessions, p.filesListSessions)
}

// appServerListSessions wraps appserver.Backend.ListSessions and folds any
// per-page warnings it accumulated (see Backend.listAll) into
// Provider.Warnings(), so a partial-but-successful listing's diagnostics
// are never silently dropped just because the overall call "succeeded". It
// also attaches the on-disk rollout path every app-server session must
// carry (see files.AttachRolloutPaths).
func (p *Provider) appServerListSessions(ctx context.Context) ([]conversation.Session, error) {
	sessions, err := p.appServer.ListSessions(ctx)
	p.drainAppServerWarnings()
	if err == nil {
		files.AttachRolloutPaths(ctx, p.locator, sessions)
	}
	return sessions, err
}

func (p *Provider) drainAppServerWarnings() {
	if w := p.appServer.DrainWarnings(); len(w) > 0 {
		p.mu.Lock()
		p.warnings = append(p.warnings, w...)
		p.mu.Unlock()
	}
}

// ListSessionsFiltered is ListSessions extended with DIR-030 metadata
// filters (see conversation.SessionFilter): cwd/archived/modelProvider/
// sourceKinds are pushed into the underlying app-server thread/list call
// or SQLite WHERE clause (see appserver.Backend.ListSessionsFiltered and
// files.Backend.ListSessionsFiltered) so filtering happens before — not
// after — any deep loading; conversation.ApplyFilter is then applied as a
// correctness backstop covering every filter dimension a given backend
// didn't push down. No rollout content or turn is parsed at any point.
//
// filter.SessionID, if set, takes an exact-lookup fast path (GetSession)
// that reads only the one requested thread, rather than listing every
// session in the project. This satisfies the "exact session lookup reads
// only the requested thread" contract regardless of Mode/backend.
//
// Results are sorted by conversation.SortSessionsDeterministic so repeated
// calls (and offset-based pagination over them) are stable.
func (p *Provider) ListSessionsFiltered(ctx context.Context, filter conversation.SessionFilter) ([]conversation.Session, error) {
	if filter.SessionID != "" {
		session, err := p.GetSession(ctx, filter.SessionID)
		if err != nil {
			return nil, err
		}
		exact := filter
		exact.SessionID = ""
		return conversation.ApplyFilter([]conversation.Session{session}, exact), nil
	}

	sessions, err := dispatch(p, ctx,
		func(ctx context.Context) ([]conversation.Session, error) {
			sessions, err := p.appServer.ListSessionsFiltered(ctx, filter)
			p.drainAppServerWarnings()
			if err == nil {
				files.AttachRolloutPaths(ctx, p.locator, sessions)
			}
			return sessions, err
		},
		func(ctx context.Context) ([]conversation.Session, error) {
			return p.filesListSessionsFiltered(ctx, filter)
		},
	)
	if err != nil {
		return nil, err
	}
	sessions = conversation.ApplyFilter(sessions, filter)
	conversation.SortSessionsDeterministic(sessions)
	return sessions, nil
}

// SessionPage is one page of a DIR-032 cursor-based session listing: see
// ListSessionsPage.
type SessionPage struct {
	Sessions []conversation.Session
	// NextCursor is empty when there are no more pages.
	NextCursor string
	// Backend reports which backend actually answered this page
	// ("app_server" or "files"), mirroring Provider.Backend()'s per-call
	// provenance.
	Backend string
}

// ListSessionsPage is DIR-032's capability-negotiated, cursor-based
// continuation API: when app-server is reachable (ModeAppServer, or
// ModeAuto with the circuit closed), it fetches exactly one real
// thread/list page and returns the server's own nextCursor, so a caller can
// iterate a large corpus page by page instead of loading everything at
// once. The files backend has no server-side pagination surface at all, so
// whenever app-server isn't in play (ModeFiles, or ModeAuto having fallen
// back), this returns the full filtered result as a single page with an
// empty NextCursor ("no more pages") rather than a partial/broken cursor
// contract — the Contract's "if not supported, fail safely to the existing
// non-paginated behavior".
//
// A cursor value is only ever meaningful for the backend that issued it: a
// files-backend cursor is always "" (there's nothing to resume), and an
// app-server cursor should not be replayed after falling back to files.
// Callers that need to resume across a backend switch should simply
// restart the page sequence from cursor="".
func (p *Provider) ListSessionsPage(ctx context.Context, filter conversation.SessionFilter, cursor string) (SessionPage, error) {
	switch p.mode {
	case ModeFiles:
		return p.filesSessionPage(ctx, filter)

	case ModeAppServer:
		sessions, nextCursor, err := p.appServer.ListSessionsPage(ctx, filter, cursor)
		if err != nil {
			p.recordBackend("app_server", err)
			return SessionPage{}, fmt.Errorf("codex app_server backend: %w", err)
		}
		files.AttachRolloutPaths(ctx, p.locator, sessions)
		p.recordBackend("app_server", nil)
		return SessionPage{Sessions: sessions, NextCursor: nextCursor, Backend: "app_server"}, nil

	default: // ModeAuto
		if !p.circuitOpen() {
			sessions, nextCursor, err := p.appServer.ListSessionsPage(ctx, filter, cursor)
			if err == nil {
				files.AttachRolloutPaths(ctx, p.locator, sessions)
				p.recordSuccess()
				return SessionPage{Sessions: sessions, NextCursor: nextCursor, Backend: "app_server"}, nil
			}
			p.recordFailure(err)
		}
		return p.filesSessionPage(ctx, filter)
	}
}

// FetchSessionsBounded is DIR-034's bounded/cursor-based session-listing
// entry point: it pages through ListSessionsPage (DIR-032) only until
// enough sessions matching filter have been collected to satisfy limit, or
// the corpus is exhausted (a page returns an empty NextCursor) — instead of
// ListSessionsFiltered's full-corpus crawl. This is what actually gives
// ListSessionsPage a caller (see docs/reference/codex-history-model.md).
//
// Callers must only use this when filter.Archived is already resolved to a
// single boolean: ListSessionsPage fetches exactly one archived-state pass
// per call (see its own doc comment and codex-history-model.md's "Known
// limitations"), so a filter.Archived == nil request (meaning "both active
// and archived") cannot be satisfied by one bounded page sequence — callers
// in that situation should keep using ListSessionsFiltered instead.
//
// Each page's sessions are still passed through conversation.ApplyFilter
// (the same correctness backstop ListSessionsFiltered applies), since only
// cwd/archived/modelProvider/sourceKinds are pushed down server-side;
// title/time-range/parent-thread-id filter dimensions are applied here per
// page, and only filtered-in sessions count toward limit. The final
// collected batch is re-sorted via conversation.SortSessionsDeterministic
// and trimmed to limit, exactly like the unbounded path — but this local
// sort/trim only orders sessions actually fetched: a bounded fetch trades
// an exact whole-corpus "true most-recent N" guarantee for boundedness,
// relying on thread/list already returning threads in a reasonable (and,
// in practice, recency-oriented) order. limit <= 0 falls back to
// ListSessionsFiltered unchanged, since there is nothing to bound against.
//
// DIR-039 partial-failure semantics: a ListSessionsPage failure draws the
// same first-page-vs-later-page distinction appserver.Backend.listAll
// already established for the unbounded path. A failure on the very FIRST
// page, with zero sessions collected so far, is still a hard error (fast
// failure — "app-server appears to not be working at all"). A failure
// AFTER at least one page already succeeded no longer discards
// collected: it records a warning identifying the failure and the cursor
// to resume from (via Warnings(), draining exactly like
// appServerListSessions/ListSessionsFiltered already do) and returns the
// sessions collected so far with a nil error, so a genuine mid-pagination
// blip degrades gracefully instead of causing whole-corpus loss.
func (p *Provider) FetchSessionsBounded(ctx context.Context, filter conversation.SessionFilter, limit int) ([]conversation.Session, error) {
	if limit <= 0 {
		return p.ListSessionsFiltered(ctx, filter)
	}

	var collected []conversation.Session
	cursor := ""
	for {
		page, err := p.ListSessionsPage(ctx, filter, cursor)
		if err != nil {
			if len(collected) == 0 {
				// No progress at all yet: preserve the existing fail-fast
				// contract rather than silently degrading to zero results
				// with a warning that could be mistaken for "no matches".
				return nil, err
			}
			// At least one page already succeeded: mirror listAll's
			// contract instead of contradicting it — return what was already
			// collected plus a recorded, resumable-cursor warning rather
			// than discarding it.
			p.mu.Lock()
			p.warnings = append(p.warnings, fmt.Sprintf(
				"codex FetchSessionsBounded: page fetch failed after collecting %d session(s), resume from cursor=%q: %v",
				len(collected), cursor, err))
			p.mu.Unlock()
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

// filesSessionPage is ListSessionsPage's files-backend fallback: no
// server-side pagination surface exists here, so it returns the full
// filtered result as a single page with an empty NextCursor.
func (p *Provider) filesSessionPage(ctx context.Context, filter conversation.SessionFilter) (SessionPage, error) {
	sessions, warnings, err := p.files.ListSessionsFiltered(ctx, filter)
	p.addWarnings(warnings)
	p.recordBackend("files", err)
	if err != nil {
		return SessionPage{}, err
	}
	sessions = conversation.ApplyFilter(sessions, filter)
	conversation.SortSessionsDeterministic(sessions)
	return SessionPage{Sessions: sessions, Backend: "files"}, nil
}

func (p *Provider) GetSession(ctx context.Context, sessionID string) (conversation.Session, error) {
	return dispatch(p, ctx,
		func(ctx context.Context) (conversation.Session, error) {
			session, err := p.appServer.GetSession(ctx, sessionID)
			if err == nil {
				sessions := []conversation.Session{session}
				files.AttachRolloutPaths(ctx, p.locator, sessions)
				session = sessions[0]
			}
			return session, err
		},
		func(ctx context.Context) (conversation.Session, error) { return p.filesGetSession(ctx, sessionID) },
	)
}

func (p *Provider) LoadTurns(ctx context.Context, sessionID string) ([]conversation.Turn, error) {
	return dispatch(p, ctx,
		func(ctx context.Context) ([]conversation.Turn, error) { return p.appServer.LoadTurns(ctx, sessionID) },
		func(ctx context.Context) ([]conversation.Turn, error) { return p.filesLoadTurns(ctx, sessionID) },
	)
}

func (p *Provider) filesListSessions(ctx context.Context) ([]conversation.Session, error) {
	return p.filesListSessionsFiltered(ctx, conversation.SessionFilter{})
}

func (p *Provider) filesListSessionsFiltered(ctx context.Context, filter conversation.SessionFilter) ([]conversation.Session, error) {
	sessions, warnings, err := p.files.ListSessionsFiltered(ctx, filter)
	p.addWarnings(warnings)
	return sessions, err
}

func (p *Provider) addWarnings(warnings []string) {
	if len(warnings) == 0 {
		return
	}
	p.mu.Lock()
	p.warnings = append(p.warnings, warnings...)
	p.mu.Unlock()
}

func (p *Provider) filesGetSession(ctx context.Context, sessionID string) (conversation.Session, error) {
	session, warnings, err := p.files.GetSession(ctx, sessionID)
	p.addWarnings(warnings)
	return session, err
}

func (p *Provider) filesLoadTurns(ctx context.Context, sessionID string) ([]conversation.Turn, error) {
	turns, warnings, err := p.files.LoadTurns(ctx, sessionID)
	p.addWarnings(warnings)
	return turns, err
}

// dispatch runs appCall/filesCall according to p.mode:
//
//   - ModeFiles: filesCall only, appCall is never invoked.
//   - ModeAppServer: appCall only; a failure is returned as-is (wrapped),
//     never silently substituted with files.
//   - ModeAuto: appCall first (unless the circuit breaker is open), falling
//     back to filesCall on any appCall error; every fallback and circuit
//     breaker transition is recorded via Warnings().
//
// T is the per-call result type (sessions slice, one session, or turns
// slice), so ListSessions/GetSession/LoadTurns share one dispatch path
// instead of three hand-duplicated copies of this mode/fallback logic.
func dispatch[T any](p *Provider, ctx context.Context, appCall, filesCall func(context.Context) (T, error)) (T, error) {
	switch p.mode {
	case ModeFiles:
		result, err := filesCall(ctx)
		p.recordBackend("files", err)
		return result, err

	case ModeAppServer:
		result, err := appCall(ctx)
		if err != nil {
			p.recordBackend("app_server", err)
			var zero T
			return zero, fmt.Errorf("codex app_server backend: %w", err)
		}
		p.recordBackend("app_server", nil)
		return result, nil

	default: // ModeAuto
		if !p.circuitOpen() {
			result, err := appCall(ctx)
			if err == nil {
				p.recordSuccess()
				return result, nil
			}
			p.recordFailure(err)
		}
		result, err := filesCall(ctx)
		p.recordBackend("files", err)
		return result, err
	}
}

func (p *Provider) circuitOpen() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return time.Now().Before(p.circuitOpenUntil)
}

func (p *Provider) recordFailure(err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.consecutiveFailures++
	p.warnings = append(p.warnings, fmt.Sprintf(
		"codex app_server backend failed (%d/%d consecutive), falling back to files: %v",
		p.consecutiveFailures, circuitBreakerThreshold, err))
	if p.consecutiveFailures >= circuitBreakerThreshold {
		p.circuitOpenUntil = time.Now().Add(circuitBreakerCooldown)
		p.warnings = append(p.warnings, fmt.Sprintf(
			"codex app_server circuit breaker open for %s after %d consecutive failures",
			circuitBreakerCooldown, p.consecutiveFailures))
	}
}

func (p *Provider) recordSuccess() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.consecutiveFailures = 0
	p.circuitOpenUntil = time.Time{}
	p.lastBackend = "app_server"
}

func (p *Provider) recordBackend(backend string, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.lastBackend = backend
	if err != nil {
		p.warnings = append(p.warnings, fmt.Sprintf("codex %s backend error: %v", backend, err))
	}
}
