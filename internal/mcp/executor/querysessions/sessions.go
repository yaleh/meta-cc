// Package querysessions owns the DIR-030 metadata-first session discovery
// tool (query_sessions) and its lineage traversal: it lists session/thread
// metadata without loading turn/rollout content, and supports the filter
// dimensions in conversation.SessionFilter. It is a distinct tool from
// scope="session" on the content/signal tools (which means "the most recently
// modified session") — see docs/guides/mcp-query-tools.md.
package querysessions

import (
	"context"
	"fmt"

	"github.com/yaleh/meta-cc/internal/locator/agy"
	cb "github.com/yaleh/meta-cc/internal/locator/codebuddy"
	"github.com/yaleh/meta-cc/internal/locator/codex"
	"github.com/yaleh/meta-cc/internal/locator/path"
	"github.com/yaleh/meta-cc/internal/locator/session"

	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/locator"
	"github.com/yaleh/meta-cc/internal/mcp/executor/dispatch"
	mcquery "github.com/yaleh/meta-cc/internal/mcp/query"
	agyprovider "github.com/yaleh/meta-cc/internal/provider/agy"
	claudeprovider "github.com/yaleh/meta-cc/internal/provider/claude"
	codebuddyprovider "github.com/yaleh/meta-cc/internal/provider/codebuddy"
	codexprovider "github.com/yaleh/meta-cc/internal/provider/codex"
	"github.com/yaleh/meta-cc/internal/provider/rawfiles"
	providerrecords "github.com/yaleh/meta-cc/internal/provider/records"
)

// MaxLineageDepth bounds ancestor-chain traversal (see HandleAncestorsOf):
// a pathological/cyclical parent_thread_id chain must terminate rather than
// looping or recursing without limit.
const MaxLineageDepth = 32

// defaultCodexProvider constructs the Codex provider HandleQuerySessions and
// HandleAncestorsOf use. It's a package-level function (not a hardcoded call at
// each use site) so this package's own tests can substitute a Provider backed
// by a fake app-server (see codexprovider.NewProviderForAppServerTest and
// DIR-039's TestQuerySessions_Codex_LimitToleratesMidPaginationFailure),
// exercising the real FetchSessionsBounded partial-result-plus-warning wiring
// without spawning a subprocess.
func defaultCodexProvider() *codexprovider.Provider {
	return codexprovider.NewProvider(codex.NewCodexLocator())
}

// codexProviderFactory resolves the per-call Codex provider factory: an
// explicit override (the executor's test hook) wins, otherwise the production
// constructor is used.
func codexProviderFactory(override func() *codexprovider.Provider) func() *codexprovider.Provider {
	if override != nil {
		return override
	}
	return defaultCodexProvider
}

// agySessionProvider is the subset of the agy provider query_sessions uses.
// It exists so this package's tests can substitute an instrumented provider
// and assert WHICH listing path was taken — the bounded FetchSessionsBounded
// path or the full ListSessionsFiltered crawl — without needing a store large
// enough to page through.
type agySessionProvider interface {
	IsAvailable(context.Context) bool
	GetSession(context.Context, string) (conversation.Session, error)
	ListSessionsFiltered(context.Context, conversation.SessionFilter) ([]conversation.Session, []string, error)
	FetchSessionsBounded(context.Context, conversation.SessionFilter, int) ([]conversation.Session, error)
	Warnings() []string
}

// agyProviderFactory constructs the provider used for agy listings. It is a
// package-level variable (like newCodexProvider) so tests can swap in an
// instrumented implementation; production always builds a real agy provider
// scoped to the same project boundary as the Claude provider.
var agyProviderFactory = func(loc *agy.AgyLocator, workingDir string) agySessionProvider {
	return agyprovider.NewProvider(loc, workingDir)
}

// codebuddySessionProvider is the subset of the CodeBuddy provider
// query_sessions uses. Like agySessionProvider it exists so this package's
// tests can substitute an instrumented provider and assert WHICH listing path
// was taken — the bounded FetchSessionsBounded path or the full ListSessions
// crawl — without needing a store large enough to page through.
type codebuddySessionProvider interface {
	IsAvailable(context.Context) bool
	GetSession(context.Context, string) (conversation.Session, error)
	ListSessions(context.Context) ([]conversation.Session, error)
	FetchSessionsBounded(context.Context, conversation.SessionFilter, int) ([]conversation.Session, error)
	Warnings() []string
}

// codebuddyProviderFactory constructs the provider used for CodeBuddy
// listings. It is a package-level variable so tests can swap in an instrumented
// implementation; production builds a real provider scoped to the same project
// boundary as the Claude/agy providers.
var codebuddyProviderFactory = func(loc *cb.Locator, workingDir string) codebuddySessionProvider {
	return codebuddyprovider.NewProvider(loc, workingDir)
}

// sessionListing carries the per-call inputs the per-provider listing helpers
// share. HandleQuerySessions resolves them once (argument normalization) so
// each provider arm only encodes its own listing policy.
type sessionListing struct {
	ctx                context.Context
	providerName       string
	scope              string
	limit              int
	filter             conversation.SessionFilter // as parsed; SessionID intact for exact lookups
	providerFilter     conversation.SessionFilter // boundary-adjusted; pushed down to provider listings
	boundaryCWD        string
	scopeBoundary      string
	attributeWorktrees bool
	codexFactory       func() *codexprovider.Provider
}

// HandleQuerySessions implements query_sessions. newCodexProvider is an
// optional factory override used by the executor's test hook; nil means use the
// production Codex provider.
//
// It owns only argument normalization (provider enumeration, unsupported-filter
// rejection, filter/boundary resolution), the per-provider dispatch loop, and
// the merge/sort/limit tail; each provider's listing policy lives in its own
// list*Sessions helper below.
func HandleQuerySessions(_ dispatch.Dispatcher, scope string, args map[string]interface{}, newCodexProvider func() *codexprovider.Provider) (mcquery.QueryResult, error) {
	providerName := dispatch.ProviderParam(args)
	workingDir := dispatch.GetStringParam(args, "working_dir", "")
	factory := codexProviderFactory(newCodexProvider)

	providers, err := rawfiles.ParseProviderFilter(providerName)
	if err != nil {
		return mcquery.QueryResult{}, err
	}
	if err := rejectUnsupportedFilters(providerName, args); err != nil {
		return mcquery.QueryResult{}, err
	}

	filter, err := buildSessionFilterFromArgs(args)
	if err != nil {
		return mcquery.QueryResult{}, err
	}
	boundaryCWD, err := resolveBoundary(&filter, workingDir)
	if err != nil {
		return mcquery.QueryResult{}, err
	}

	ctx := context.Background()
	if ancestorsOf := dispatch.GetStringParam(args, "ancestors_of", ""); ancestorsOf != "" {
		return handleAncestorsOf(ctx, boundaryCWD, ancestorsOf, factory)
	}

	listing := buildSessionListing(ctx, providerName, scope, dispatch.GetIntParam(args, "limit", 0), filter, boundaryCWD, factory)

	var (
		merged   []conversation.Session
		warnings []string
	)
	for _, pid := range providers {
		var (
			sessions         []conversation.Session
			providerWarnings []string
			providerErr      error
		)
		switch pid {
		case conversation.ProviderCodex:
			sessions, providerWarnings = listCodexSessions(listing)
		case conversation.ProviderAgy:
			sessions, providerWarnings = listAgySessions(listing)
		case conversation.ProviderCodebuddy:
			sessions, providerWarnings = listCodebuddySessions(listing)
		case conversation.ProviderClaude:
			sessions, providerWarnings, providerErr = listClaudeSessions(listing)
		}
		if providerErr != nil {
			return mcquery.QueryResult{}, providerErr
		}
		warnings = append(warnings, providerWarnings...)
		merged = append(merged, sessions...)
	}

	conversation.SortSessionsDeterministic(merged)

	limit := listing.limit
	if limit > 0 && len(merged) > limit {
		merged = merged[:limit]
	}

	entries := make([]interface{}, 0, len(merged))
	for _, s := range merged {
		entries = append(entries, SessionToEntry(s))
	}

	return mcquery.QueryResult{
		Entries:     entries,
		Warnings:    warnings,
		Composition: sessionCountComposition(merged, filter.IncludeSubagents),
	}, nil
}

// buildSessionListing resolves the shared per-call inputs (including the
// worktree-attribution boundary pushdown decision) once for the provider
// listing helpers.
func buildSessionListing(ctx context.Context, providerName, scope string, limit int, filter conversation.SessionFilter, boundaryCWD string, codexFactory func() *codexprovider.Provider) sessionListing {
	attributeWorktrees := path.WorktreeAttributionEnabled()
	listing := sessionListing{
		ctx:                ctx,
		providerName:       providerName,
		scope:              scope,
		limit:              limit,
		filter:             filter,
		boundaryCWD:        boundaryCWD,
		attributeWorktrees: attributeWorktrees,
		codexFactory:       codexFactory,
	}
	listing.providerFilter, listing.scopeBoundary = pushdownBoundary(filter, boundaryCWD, attributeWorktrees)
	return listing
}

// rejectUnsupportedFilters (see filter.go) fails closed when the caller passes
// a filter the requested provider can never satisfy.

// resolveBoundary normalizes the project boundary every provider listing is
// scoped to: projectPath and an explicit cwd filter both get the same
// physical-path normalization (a symlinked alias would otherwise match no
// session's physical CWD and silently return an empty listing), and the
// resolved boundary is returned as boundaryCWD.
func resolveBoundary(filter *conversation.SessionFilter, workingDir string) (string, error) {
	projectPath, err := locator.ResolveWorkingDir(workingDir)
	if err != nil {
		return "", err
	}
	projectPath = path.PhysicalPath(projectPath)
	// The project/cwd boundary: an explicit "cwd" filter narrows further,
	// but scope always stays bounded to projectPath — query_sessions never
	// lists sessions across every project on disk (matching every other
	// query/analysis tool's default project scope).
	boundaryCWD := projectPath
	if filter.CWD != "" {
		filter.CWD = path.PhysicalPath(filter.CWD)
		boundaryCWD = filter.CWD
	} else {
		filter.CWD = projectPath
	}
	return boundaryCWD, nil
}

// pushdownBoundary applies the shared project-boundary policy to the filter
// handed to the providers. Default (exact physical path) is pushed down as
// filter.CWD exactly as before. Under the opt-in worktree attribution, an
// exact-CWD pushdown would exclude the very sessions the policy means to
// include (their CWD is a worktree root, not projectPath) and a descendant
// predicate cannot be pushed into the Codex SQL WHERE clause — so the boundary
// is enforced after listing with path.WithinProject, the same predicate every
// provider uses. scopeBoundary is cleared in that case because the boundary is
// already enforced by the listing.
func pushdownBoundary(filter conversation.SessionFilter, boundaryCWD string, attributeWorktrees bool) (providerFilter conversation.SessionFilter, scopeBoundary string) {
	providerFilter = filter
	scopeBoundary = boundaryCWD
	if attributeWorktrees {
		providerFilter.CWD = ""
		scopeBoundary = ""
	}
	return providerFilter, scopeBoundary
}

// listCodexSessions lists Codex sessions for one provider arm of
// query_sessions. Provider failures and warnings are returned as warnings (the
// caller keeps the other providers' results) — never as a hard error.
func listCodexSessions(l sessionListing) ([]conversation.Session, []string) {
	p := l.codexFactory()
	if !p.IsAvailable(l.ctx) {
		return nil, []string{"provider codex unavailable"}
	}
	var (
		sessions []conversation.Session
		err      error
	)
	// DIR-034: use the DIR-032 cursor-based ListSessionsPage (via
	// FetchSessionsBounded) instead of a full-corpus
	// ListSessionsFiltered crawl, but only when it's actually safe
	// to bound: providerName=="codex" alone (not merged with other
	// providers' unbounded results), a real limit was requested, no
	// exact session_id lookup is in play (already O(1) via
	// ListSessionsFiltered), scope != "session" (that scope needs
	// the true most-recently-modified session across the WHOLE
	// corpus, which a partial fetch cannot guarantee), and
	// filter.Archived is already resolved to a single boolean
	// (ListSessionsPage fetches one archived-state pass per call —
	// see FetchSessionsBounded's doc). Anything else keeps the
	// existing unbounded behavior unchanged. Worktree attribution
	// also keeps the unbounded path: its descendant boundary cannot
	// be pushed down, so a bounded page could be exhausted by
	// other projects' sessions before the boundary filter runs.
	if l.providerName == "codex" && l.limit > 0 && l.scope != "session" &&
		l.providerFilter.SessionID == "" && l.providerFilter.Archived != nil &&
		!l.attributeWorktrees {
		sessions, err = p.FetchSessionsBounded(l.ctx, l.providerFilter, l.limit)
	} else {
		sessions, err = p.ListSessionsFiltered(l.ctx, l.providerFilter)
	}
	if err != nil {
		return nil, []string{fmt.Sprintf("provider codex: %v", err)}
	}
	warnings := append([]string{}, p.Warnings()...)
	if l.attributeWorktrees {
		sessions = filterWithinProject(sessions, l.boundaryCWD)
	}
	sessions = reduceForScope(sessions, l.scope, l.scopeBoundary, conversation.ProviderCodex)
	return sessions, warnings
}

// listAgySessions lists agy sessions for one provider arm of query_sessions.
// Provider failures and warnings are returned as warnings — never as a hard
// error.
func listAgySessions(l sessionListing) ([]conversation.Session, []string) {
	// The provider is scoped to the same boundary as the Claude provider, so a
	// provider="all" listing over one project never picks up agy sessions
	// recorded for a different workspace.
	p := agyProviderFactory(agy.NewAgyLocator(), l.boundaryCWD)
	if !p.IsAvailable(l.ctx) {
		return nil, []string{"provider agy unavailable"}
	}
	var (
		sessions []conversation.Session
		warnings []string
	)
	switch {
	case l.filter.SessionID != "":
		session, err := p.GetSession(l.ctx, l.filter.SessionID)
		if err != nil {
			return nil, []string{fmt.Sprintf("provider agy: session %s not found: %v", l.filter.SessionID, err)}
		}
		sessions = []conversation.Session{session}
	case l.providerName == "agy" && l.limit > 0 && l.scope != "session":
		// DIR-034 parity with Codex: a provider="agy" request with a real
		// limit, no exact session_id lookup, and a scope that doesn't need
		// the whole corpus' most-recent session gets the bounded keyset path
		// instead of a full ListSessionsFiltered crawl. Anything else keeps
		// the existing unbounded behavior.
		bounded, err := p.FetchSessionsBounded(l.ctx, l.providerFilter, l.limit)
		if err != nil {
			return nil, []string{fmt.Sprintf("provider agy: %v", err)}
		}
		sessions = bounded
		warnings = append(warnings, p.Warnings()...)
	default:
		listed, listWarnings, err := p.ListSessionsFiltered(l.ctx, l.providerFilter)
		warnings = append(warnings, listWarnings...)
		if err != nil {
			return nil, append(warnings, fmt.Sprintf("provider agy: %v", err))
		}
		sessions = listed
	}
	agyFilter := l.providerFilter
	agyFilter.SessionID = "" // already resolved via GetSession above
	sessions = conversation.ApplyFilter(sessions, agyFilter)
	sessions = reduceForScope(sessions, l.scope, l.scopeBoundary, conversation.ProviderAgy)
	return sessions, warnings
}

// listCodebuddySessions lists CodeBuddy sessions for one provider arm of
// query_sessions. Provider failures and warnings are returned as warnings —
// never as a hard error. The provider is scoped to the same project boundary as
// the Claude/agy providers, so a provider="all" listing over one project never
// picks up CodeBuddy sessions recorded for a different workspace; CodeBuddy has
// no metadata database, so every session fact (including its cwd) is derived
// from the transcript itself.
//
// A provider="codebuddy" request with a real limit, no exact session_id lookup,
// and a scope that does not need the whole corpus' most-recent session goes
// through FetchSessionsBounded — the bounded transcript-inventory path — instead
// of the full ListSessions crawl, mirroring the Codex and agy arms. provider=
// "all" keeps the unbounded listing because the other providers' results are
// merged.
func listCodebuddySessions(l sessionListing) ([]conversation.Session, []string) {
	p := codebuddyProviderFactory(cb.NewLocator(), l.boundaryCWD)
	if !p.IsAvailable(l.ctx) {
		return nil, []string{"provider codebuddy unavailable"}
	}
	var (
		sessions []conversation.Session
		warnings []string
	)
	switch {
	case l.filter.SessionID != "":
		session, err := p.GetSession(l.ctx, l.filter.SessionID)
		if err != nil {
			// A session outside the requested project boundary is reported
			// here rather than silently disappearing from the listing.
			return nil, []string{fmt.Sprintf("provider codebuddy: session %s not found: %v", l.filter.SessionID, err)}
		}
		// The provider keeps a transcript with no recorded cwd as "unknown"
		// rather than guessing it; an exact lookup within a project boundary
		// cannot verify such a session belongs here, so it is refused with a
		// visible diagnostic instead of being attributed to the project.
		if l.boundaryCWD != "" && session.CWD == "" {
			return nil, []string{fmt.Sprintf("provider codebuddy: session %s has no recorded cwd; excluded from project-scoped lookup", l.filter.SessionID)}
		}
		sessions = []conversation.Session{session}
	case l.providerName == "codebuddy" && l.limit > 0 && l.scope != "session":
		bounded, err := p.FetchSessionsBounded(l.ctx, l.providerFilter, l.limit)
		if err != nil {
			return nil, []string{fmt.Sprintf("provider codebuddy: %v", err)}
		}
		sessions = bounded
		warnings = append(warnings, p.Warnings()...)
		sessions, warnings = excludeCodebuddyUnknownCWD(sessions, warnings, l.boundaryCWD)
	default:
		listed, err := p.ListSessions(l.ctx)
		if err != nil {
			return nil, []string{fmt.Sprintf("provider codebuddy: %v", err)}
		}
		sessions = listed
		// DIR-094 parity: fold the listing's per-file skips (unreadable or
		// corrupt transcripts) into the response warnings, so a session
		// excluded from the listing is always named rather than silently
		// missing from the results.
		warnings = append(warnings, p.Warnings()...)
		sessions, warnings = excludeCodebuddyUnknownCWD(sessions, warnings, l.boundaryCWD)
	}
	cbFilter := l.providerFilter
	cbFilter.SessionID = "" // already resolved via GetSession above
	// The provider enforces the project boundary with the shared physical-path
	// predicate (path.WithinProject). Re-applying the byte-exact CWD comparison
	// here would drop a session whose recorded cwd is a symlinked spelling of
	// the project, so the already-enforced dimension is cleared.
	if l.boundaryCWD != "" {
		cbFilter.CWD = ""
	}
	sessions = conversation.ApplyFilter(sessions, cbFilter)
	sessions = reduceForScope(sessions, l.scope, l.scopeBoundary, conversation.ProviderCodebuddy)
	return sessions, warnings
}

// excludeCodebuddyUnknownCWD drops sessions the host-global CodeBuddy store
// could not attribute to the requested project (a transcript that never
// recorded a cwd). A project-scoped listing must not guess, but silently
// omitting the session would look like "the project has no such session", so
// each one is named in the warnings.
func excludeCodebuddyUnknownCWD(sessions []conversation.Session, warnings []string, boundaryCWD string) ([]conversation.Session, []string) {
	if boundaryCWD == "" {
		return sessions, warnings
	}
	kept := make([]conversation.Session, 0, len(sessions))
	for _, session := range sessions {
		if session.CWD == "" {
			warnings = append(warnings, fmt.Sprintf("provider codebuddy: session %s has no recorded cwd; excluded from project-scoped listing", session.ID))
			continue
		}
		kept = append(kept, session)
	}
	return kept, warnings
}

// listClaudeSessions lists Claude sessions for one provider arm of
// query_sessions. Unlike the Codex/agy arms, a whole-corpus listing failure is
// returned as an error: Claude cannot degrade to a partial listing the way the
// other providers can, so the caller must fail the call.
func listClaudeSessions(l sessionListing) ([]conversation.Session, []string, error) {
	p := claudeprovider.NewProvider(session.NewSessionLocator(), l.boundaryCWD)
	if !p.IsAvailable(l.ctx) {
		return nil, []string{"provider claude unavailable"}, nil
	}
	var (
		sessions []conversation.Session
		warnings []string
	)
	if l.filter.SessionID != "" {
		session, err := p.GetSession(l.ctx, l.filter.SessionID)
		if err != nil {
			return nil, []string{fmt.Sprintf("provider claude: session %s not found: %v", l.filter.SessionID, err)}, nil
		}
		sessions = []conversation.Session{session}
	} else {
		listed, err := p.ListSessions(l.ctx)
		if err != nil {
			// Only a whole-corpus failure (e.g. the project directory
			// cannot be enumerated at all) reaches here: ListSessions
			// skips and records per-file problems itself. A single bad
			// session file must never produce this error (DIR-094).
			return nil, nil, fmt.Errorf("provider claude: %w", err)
		}
		sessions = listed
		// DIR-094: fold the listing's per-file skips into the response
		// warnings, so a session file excluded from the listing is
		// always named rather than silently missing from the results.
		warnings = append(warnings, p.Warnings()...)
	}
	claudeFilter := l.providerFilter
	claudeFilter.SessionID = "" // already resolved via GetSession above
	sessions = conversation.ApplyFilter(sessions, claudeFilter)
	sessions = reduceForScope(sessions, l.scope, l.scopeBoundary, conversation.ProviderClaude)
	return sessions, warnings, nil
}

// sessionCountComposition describes what a query_sessions listing is made of,
// so a bare `count` is interpretable without knowing the caller's argument
// defaults — `include_subagents` defaults to true, and the count it produces
// (now including subagent transcripts) is not the same number a consumer
// reading `count` as "sessions" used to get.
//
// It is computed from the typed listing rather than from the emitted entries on
// purpose: the entries reach the stats stage only after a possible caller
// jq_filter, which may rename or drop is_subagent entirely — deriving the
// breakdown from them would then report zero subagents for a listing full of
// them, silently reproducing the very defect this exists to close.
//
// subagentCount counts entries the provider positively classified as
// subagents. On the Claude path that classification is derived from every
// transcript's path, so it is exact; a Codex thread whose spawn metadata was
// never recorded stays unclassified and is counted as direct (see the
// is_subagent provenance table in docs/guides/mcp-query-tools.md).
func sessionCountComposition(sessions []conversation.Session, includeSubagents bool) map[string]interface{} {
	subagentCount := 0
	for _, s := range sessions {
		if s.IsSubagent {
			subagentCount++
		}
	}
	total := len(sessions)
	return map[string]interface{}{
		"total":             total,
		"direct_count":      total - subagentCount,
		"subagent_count":    subagentCount,
		"include_subagents": includeSubagents,
	}
}

// Path normalization for the comparison inputs above (projectPath and an
// explicit cwd filter) delegates to path.PhysicalPath: the session corpus
// is keyed by path.PathToHash, which resolves symlinks, so a comparison
// input that only Abs'd would match none of the physical sessions and return
// a silently empty listing.

// reduceForScope applies scope=="session" (most recent) via the same
// providerrecords.FilterSessionsForScope helper the content-query path
// uses, so query_sessions and query_session_content agree on what
// "session scope" means (backward-compatible: "most recently modified
// session", NOT the same thing as an exact session_id — see
// docs/guides/mcp-query-tools.md). scope=="project" (default) is a no-op
// here since these sessions are already cwd-boundary-filtered.
func reduceForScope(sessions []conversation.Session, scope, projectPath string, providerID conversation.ProviderID) []conversation.Session {
	return providerrecords.FilterSessionsForScope(sessions, scope, projectPath, providerID)
}

// filterWithinProject keeps the sessions that satisfy the shared project
// boundary (path.WithinProject). It is used only under the opt-in worktree
// attribution where the exact-CWD pushdown has been cleared: the providers
// that enforce the boundary internally (agy, claude) already applied the very
// same predicate, while Codex has no project scope of its own and receives
// the boundary exclusively through filter.CWD.
func filterWithinProject(sessions []conversation.Session, projectPath string) []conversation.Session {
	out := make([]conversation.Session, 0, len(sessions))
	for _, session := range sessions {
		if path.WithinProject(session.CWD, projectPath) {
			out = append(out, session)
		}
	}
	return out
}
