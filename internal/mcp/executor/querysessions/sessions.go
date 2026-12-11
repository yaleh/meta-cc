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
	"github.com/yaleh/meta-cc/internal/locator/codex"
	"github.com/yaleh/meta-cc/internal/locator/path"
	"github.com/yaleh/meta-cc/internal/locator/session"

	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/locator"
	"github.com/yaleh/meta-cc/internal/mcp/executor/dispatch"
	mcquery "github.com/yaleh/meta-cc/internal/mcp/query"
	agyprovider "github.com/yaleh/meta-cc/internal/provider/agy"
	claudeprovider "github.com/yaleh/meta-cc/internal/provider/claude"
	codexprovider "github.com/yaleh/meta-cc/internal/provider/codex"
	"github.com/yaleh/meta-cc/internal/provider/rawfiles"
	providerrecords "github.com/yaleh/meta-cc/internal/provider/records"
)

// claudeUnsupportedFilterArgs names the query_sessions arguments that Claude
// sessions can never satisfy: the Claude provider populates none of this
// metadata. Using one of these with an explicit/default provider="claude" can
// never match anything, so it fails closed with an actionable error instead of
// silently returning zero results (which would look identical to "no sessions
// matched", masking the real mistake).
var claudeUnsupportedFilterArgs = []string{"source_kind", "model_provider", "parent_thread_id", "archived", "status", "ancestors_of"}

// agyUnsupportedFilterArgs names the arguments agy sessions still cannot
// carry after the summaries-metadata mapping (internal/provider/agy): the
// store documents no model-provider column, ancestors_of traverses the Codex
// provider's lineage only, and source_kind values are validated against the
// Codex enum (agy's own vocabulary, e.g. USER_EXPLICIT, would be rejected
// before it reached the provider). The remaining metadata filters
// (parent_thread_id, archived, status) compare agy's mapped Session fields
// and are therefore allowed.
var agyUnsupportedFilterArgs = []string{"source_kind", "model_provider", "ancestors_of"}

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

// HandleQuerySessions implements query_sessions. newCodexProvider is an
// optional factory override used by the executor's test hook; nil means use the
// production Codex provider.
func HandleQuerySessions(_ dispatch.Dispatcher, scope string, args map[string]interface{}, newCodexProvider func() *codexprovider.Provider) (mcquery.QueryResult, error) {
	providerName := dispatch.ProviderParam(args)
	workingDir := dispatch.GetStringParam(args, "working_dir", "")
	factory := codexProviderFactory(newCodexProvider)

	providers, err := rawfiles.ParseProviderFilter(providerName)
	if err != nil {
		return mcquery.QueryResult{}, err
	}

	var unsupported []string
	switch providerName {
	case "claude":
		unsupported = claudeUnsupportedFilterArgs
	case "agy":
		unsupported = agyUnsupportedFilterArgs
	}
	for _, argName := range unsupported {
		if _, set := args[argName]; set {
			// The "provider=\"codex\" or provider=\"all\"" clause is what the
			// sibling Claude-arm tests pin; the trailing parenthetical names the
			// provider that was actually requested so an agy caller is not told
			// about Claude metadata.
			return mcquery.QueryResult{}, fmt.Errorf(
				"filter %q is only supported for provider=\"codex\" or provider=\"all\" (%s sessions don't carry this metadata); "+
					"pass provider explicitly or drop the filter", argName, providerName)
		}
	}

	filter, err := buildSessionFilterFromArgs(args)
	if err != nil {
		return mcquery.QueryResult{}, err
	}

	projectPath, err := locator.ResolveWorkingDir(workingDir)
	if err != nil {
		return mcquery.QueryResult{}, err
	}
	projectPath = path.PhysicalPath(projectPath)
	// The project/cwd boundary: an explicit "cwd" filter narrows further,
	// but scope always stays bounded to projectPath — query_sessions never
	// lists sessions across every project on disk (matching every other
	// query/analysis tool's default project scope).
	boundaryCWD := projectPath
	if filter.CWD != "" {
		// An explicit cwd is a comparison input too, so it gets the SAME
		// physical-path normalization as projectPath: without it, a symlinked
		// alias cwd (the explicit-parameter arm of this defect) would match no
		// session's physical CWD and return a silently empty listing.
		filter.CWD = path.PhysicalPath(filter.CWD)
		boundaryCWD = filter.CWD
	} else {
		filter.CWD = projectPath
	}

	// The shared project-boundary policy. Default (exact physical path) is
	// pushed down as filter.CWD exactly as before. Under the opt-in
	// worktree attribution, an exact-CWD pushdown would exclude the very
	// sessions the policy means to include (their CWD is a worktree root,
	// not projectPath) and a descendant predicate cannot be pushed into the
	// Codex SQL WHERE clause — so the boundary is enforced after listing
	// with path.WithinProject, the same predicate every provider uses.
	attributeWorktrees := path.WorktreeAttributionEnabled()
	providerFilter := filter
	scopeBoundary := boundaryCWD
	if attributeWorktrees {
		providerFilter.CWD = ""
		scopeBoundary = "" // already enforced above; don't re-apply exact CWD
	}

	ctx := context.Background()

	if ancestorsOf := dispatch.GetStringParam(args, "ancestors_of", ""); ancestorsOf != "" {
		return handleAncestorsOf(ctx, boundaryCWD, ancestorsOf, factory)
	}
	var (
		merged   []conversation.Session
		warnings []string
	)

	limit := dispatch.GetIntParam(args, "limit", 0)

	for _, pid := range providers {
		switch pid {
		case conversation.ProviderCodex:
			p := factory()
			if !p.IsAvailable(ctx) {
				warnings = append(warnings, "provider codex unavailable")
				continue
			}
			var sessions []conversation.Session
			var err error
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
			if providerName == "codex" && limit > 0 && scope != "session" &&
				providerFilter.SessionID == "" && providerFilter.Archived != nil &&
				!attributeWorktrees {
				sessions, err = p.FetchSessionsBounded(ctx, providerFilter, limit)
			} else {
				sessions, err = p.ListSessionsFiltered(ctx, providerFilter)
			}
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("provider codex: %v", err))
				continue
			}
			warnings = append(warnings, p.Warnings()...)
			if attributeWorktrees {
				sessions = filterWithinProject(sessions, boundaryCWD)
			}
			sessions = reduceForScope(sessions, scope, scopeBoundary, conversation.ProviderCodex)
			merged = append(merged, sessions...)

		case conversation.ProviderAgy:
			// The provider is scoped to the same boundary as the Claude
			// provider, so a provider="all" listing over one project never
			// picks up agy sessions recorded for a different workspace.
			p := agyProviderFactory(agy.NewAgyLocator(), boundaryCWD)
			if !p.IsAvailable(ctx) {
				warnings = append(warnings, "provider agy unavailable")
				continue
			}
			var sessions []conversation.Session
			if filter.SessionID != "" {
				session, err := p.GetSession(ctx, filter.SessionID)
				if err != nil {
					warnings = append(warnings, fmt.Sprintf("provider agy: session %s not found: %v", filter.SessionID, err))
					continue
				}
				sessions = []conversation.Session{session}
			} else if providerName == "agy" && limit > 0 && scope != "session" {
				// DIR-034 parity with Codex: a provider="agy" request with a
				// real limit, no exact session_id lookup, and a scope that
				// doesn't need the whole corpus' most-recent session gets the
				// bounded keyset path instead of a full ListSessionsFiltered
				// crawl. Anything else keeps the existing unbounded behavior.
				bounded, err := p.FetchSessionsBounded(ctx, providerFilter, limit)
				if err != nil {
					warnings = append(warnings, fmt.Sprintf("provider agy: %v", err))
					continue
				}
				sessions = bounded
				warnings = append(warnings, p.Warnings()...)
			} else {
				listed, listWarnings, err := p.ListSessionsFiltered(ctx, providerFilter)
				warnings = append(warnings, listWarnings...)
				if err != nil {
					warnings = append(warnings, fmt.Sprintf("provider agy: %v", err))
					continue
				}
				sessions = listed
			}
			agyFilter := providerFilter
			agyFilter.SessionID = "" // already resolved via GetSession above
			sessions = conversation.ApplyFilter(sessions, agyFilter)
			sessions = reduceForScope(sessions, scope, scopeBoundary, conversation.ProviderAgy)
			merged = append(merged, sessions...)

		case conversation.ProviderClaude:
			p := claudeprovider.NewProvider(session.NewSessionLocator(), boundaryCWD)
			if !p.IsAvailable(ctx) {
				warnings = append(warnings, "provider claude unavailable")
				continue
			}
			var sessions []conversation.Session
			if filter.SessionID != "" {
				session, err := p.GetSession(ctx, filter.SessionID)
				if err != nil {
					warnings = append(warnings, fmt.Sprintf("provider claude: session %s not found: %v", filter.SessionID, err))
					continue
				}
				sessions = []conversation.Session{session}
			} else {
				sessions, err = p.ListSessions(ctx)
				if err != nil {
					// Only a whole-corpus failure (e.g. the project directory
					// cannot be enumerated at all) reaches here: ListSessions
					// skips and records per-file problems itself. A single bad
					// session file must never produce this error (DIR-094).
					return mcquery.QueryResult{}, fmt.Errorf("provider claude: %w", err)
				}
				// DIR-094: fold the listing's per-file skips into the response
				// warnings, so a session file excluded from the listing is
				// always named rather than silently missing from the results.
				warnings = append(warnings, p.Warnings()...)
			}
			claudeFilter := providerFilter
			claudeFilter.SessionID = "" // already resolved via GetSession above
			sessions = conversation.ApplyFilter(sessions, claudeFilter)
			sessions = reduceForScope(sessions, scope, scopeBoundary, conversation.ProviderClaude)
			merged = append(merged, sessions...)
		}
	}

	conversation.SortSessionsDeterministic(merged)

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
