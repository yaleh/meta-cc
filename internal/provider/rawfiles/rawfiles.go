// Package rawfiles provides a provider-aware raw-file selection service shared
// by the MCP convenience query pipeline (internal/mcp/executor) and the Stage 1
// discovery tools (internal/mcp/query: get_session_directory, get_session_metadata).
//
// Unlike internal/provider/records (which normalizes Claude, Codex, agy and
// CodeBuddy sessions into one common jq-queryable schema for the convenience
// query tools), this package resolves the *raw* on-disk files backing each
// provider's sessions — the shape that Stage 1 discovery tools hand back to
// Claude for stage2 jq queries. Their raw files never share a schema, so
// callers must keep per-provider results separate.
package rawfiles

import (
	"context"
	"fmt"
	"os"

	"github.com/yaleh/meta-cc/internal/locator/agy"
	cb "github.com/yaleh/meta-cc/internal/locator/codebuddy"
	"github.com/yaleh/meta-cc/internal/locator/codex"
	"github.com/yaleh/meta-cc/internal/locator/path"
	"github.com/yaleh/meta-cc/internal/locator/session"

	"github.com/yaleh/meta-cc/internal/conversation"
	providerpkg "github.com/yaleh/meta-cc/internal/provider"
	agyprovider "github.com/yaleh/meta-cc/internal/provider/agy"
	claudeprovider "github.com/yaleh/meta-cc/internal/provider/claude"
	codebuddyprovider "github.com/yaleh/meta-cc/internal/provider/codebuddy"
	codexprovider "github.com/yaleh/meta-cc/internal/provider/codex"
	providerrecords "github.com/yaleh/meta-cc/internal/provider/records"
	"github.com/yaleh/meta-cc/internal/provider/selection"
)

// File describes a single raw session-log file selected for a specific
// provider, as opposed to a normalized record.
type File struct {
	Path      string                  `json:"path"`
	Provider  conversation.ProviderID `json:"provider"`
	SessionID string                  `json:"session_id"`
}

// NewRegistry builds the standard Claude+Codex+agy+CodeBuddy provider registry
// rooted at projectPath. This is the single construction point shared by the
// convenience query pipeline and the Stage 1 discovery tools so that both
// describe the same underlying corpus for a given provider. The agy and
// CodeBuddy providers are scoped to projectPath like the Claude provider, so a
// provider="all" query aggregates those providers' sessions of the requested
// project even when the host also has sessions from other projects.
func NewRegistry(projectPath string) *providerpkg.Registry {
	return providerpkg.NewRegistry(
		claudeprovider.NewProvider(session.NewSessionLocator(), projectPath),
		codexprovider.NewProvider(codex.NewCodexLocator()),
		agyprovider.NewProvider(agy.NewAgyLocator(), projectPath),
		codebuddyprovider.NewProvider(cb.NewLocator(), projectPath),
	)
}

// ParseProviderFilter parses a "provider" tool argument into a filter list of
// conversation.ProviderID. The name set and the canonical invalid-provider
// error are owned by provider/selection — the same resolver the Stage 1
// provider dispatcher uses — so adding a provider or fixing the error text
// lands once instead of drifting between copies (finding
// dup-provider-dispatch-and-validation). An empty string resolves to the
// process host default (DIR-073), never a hard-coded provider.
func ParseProviderFilter(providerName string) ([]conversation.ProviderID, error) {
	return selection.Resolve(providerName)
}

// SelectCodexFiles resolves the raw Codex rollout files available for the
// given scope/project. It fails closed — returning an actionable error —
// when the Codex provider is unavailable (no session state found) or when no
// Codex sessions match the requested scope, rather than silently returning
// an empty result that could be mistaken for "Codex has no data".
func SelectCodexFiles(ctx context.Context, registry *providerpkg.Registry, scope, projectPath string) ([]File, error) {
	providers := registry.Providers([]conversation.ProviderID{conversation.ProviderCodex})
	if len(providers) == 0 {
		return nil, fmt.Errorf("codex provider not registered")
	}
	p := providers[0]

	if !p.IsAvailable(ctx) {
		return nil, fmt.Errorf("codex provider unavailable: no Codex session state found at %s (set META_CC_CODEX_ROOT or CODEX_HOME to override)", codex.NewCodexLocator().SQLiteDB())
	}

	sessions, err := p.ListSessions(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list codex sessions: %w", err)
	}

	sessions = providerrecords.FilterSessionsForScope(sessions, scope, projectPath, conversation.ProviderCodex)
	if len(sessions) == 0 {
		return nil, fmt.Errorf("no codex sessions found for project %q (scope=%s)", projectPath, scope)
	}

	files := make([]File, 0, len(sessions))
	for _, session := range sessions {
		path, pathErr := codexprovider.RolloutPath(session)
		if pathErr != nil {
			return nil, fmt.Errorf("failed to resolve rollout path for codex session %s: %w", session.ID, pathErr)
		}
		files = append(files, File{Path: path, Provider: conversation.ProviderCodex, SessionID: session.ID})
	}
	return files, nil
}

// SelectAgyFiles resolves the raw agy transcript files available for the
// given scope/project. Like SelectCodexFiles it fails closed — returning an
// actionable error — when the agy provider is unavailable or no agy sessions
// match, rather than returning an empty list that could be mistaken for "agy
// has no data". agy transcripts never share a schema with Claude/Codex, so
// callers must keep per-provider results separate.
func SelectAgyFiles(ctx context.Context, registry *providerpkg.Registry, scope, projectPath string) ([]File, error) {
	providers := registry.Providers([]conversation.ProviderID{conversation.ProviderAgy})
	if len(providers) == 0 {
		return nil, fmt.Errorf("agy provider not registered")
	}
	p := providers[0]

	agyLocator := agy.NewAgyLocator()
	if !p.IsAvailable(ctx) {
		return nil, fmt.Errorf("agy provider unavailable: no agy session state found at %s (set %s to override)", agyLocator.Root(), agy.AgyRootEnv)
	}

	sessions, err := p.ListSessions(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list agy sessions: %w", err)
	}

	// The agy provider already enforces the project boundary it was built
	// with; this second pass keeps SelectAgyFiles honest when a caller hands
	// it a registry scoped to a different project, mirroring
	// FilterSessionsForScope's cwd comparison.
	filtered := make([]conversation.Session, 0, len(sessions))
	boundary := ""
	if projectPath != "" {
		boundary = path.PhysicalPath(projectPath)
	}
	for _, session := range sessions {
		if boundary != "" && session.CWD != "" && path.PhysicalPath(session.CWD) != boundary {
			continue
		}
		filtered = append(filtered, session)
	}
	if len(filtered) == 0 {
		return nil, fmt.Errorf("no agy sessions found for project %q (scope=%s)", projectPath, scope)
	}

	files := make([]File, 0, len(filtered))
	for _, session := range filtered {
		path, pathErr := agyLocator.TranscriptPath(session.ID)
		if pathErr != nil {
			return nil, fmt.Errorf("failed to resolve transcript path for agy session %s: %w", session.ID, pathErr)
		}
		if _, statErr := os.Stat(path); statErr != nil {
			return nil, fmt.Errorf("failed to read agy transcript for session %s at %s: %w", session.ID, path, statErr)
		}
		files = append(files, File{Path: path, Provider: conversation.ProviderAgy, SessionID: session.ID})
	}
	return files, nil
}

// SelectCodebuddyFiles resolves the raw CodeBuddy transcript files available
// for the given scope/project. Like SelectAgyFiles it fails closed — returning
// an actionable error — when the CodeBuddy provider is unavailable or no
// CodeBuddy sessions match, rather than returning an empty list that could be
// mistaken for "CodeBuddy has no data". CodeBuddy transcripts never share a
// schema with Claude/Codex/agy, so callers must keep per-provider results
// separate.
func SelectCodebuddyFiles(ctx context.Context, registry *providerpkg.Registry, scope, projectPath string) ([]File, error) {
	providers := registry.Providers([]conversation.ProviderID{conversation.ProviderCodebuddy})
	if len(providers) == 0 {
		return nil, fmt.Errorf("codebuddy provider not registered")
	}
	p := providers[0]

	cbLocator := cb.NewLocator()
	if !p.IsAvailable(ctx) {
		return nil, fmt.Errorf("codebuddy provider unavailable: no CodeBuddy session state found at %s (set %s to override)", cbLocator.Root(), cb.CodebuddyRootEnv)
	}

	sessions, err := p.ListSessions(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list codebuddy sessions: %w", err)
	}

	// The CodeBuddy provider already enforces the project boundary it was
	// built with (path.WithinProject, an exact physical-path comparison);
	// this second pass keeps SelectCodebuddyFiles honest when a caller hands
	// it a registry scoped to a different project, mirroring
	// SelectAgyFiles/FilterSessionsForScope's cwd comparison.
	//
	// A transcript with no recorded cwd cannot be attributed to the requested
	// project. Because the store is host-global (one projects/ tree for every
	// workspace), admitting unknown-cwd sessions would leak every such
	// transcript into a project-scoped result — so a boundary request admits
	// only an exact physical-path match.
	filtered := make([]conversation.Session, 0, len(sessions))
	boundary := ""
	if projectPath != "" {
		boundary = path.PhysicalPath(projectPath)
	}
	for _, session := range sessions {
		if boundary != "" && (session.CWD == "" || path.PhysicalPath(session.CWD) != boundary) {
			continue
		}
		filtered = append(filtered, session)
	}
	if len(filtered) == 0 {
		return nil, fmt.Errorf("no codebuddy sessions found for project %q (scope=%s)", projectPath, scope)
	}

	files := make([]File, 0, len(filtered))
	for _, session := range filtered {
		// A session's transcript path is only knowable from its recorded cwd;
		// fall back to the id-only scan for a session whose cwd was never
		// recorded, so a resolvable transcript is not dropped as "no data".
		path, pathErr := cbLocator.TranscriptPath(session.CWD, session.ID)
		if pathErr != nil {
			path, pathErr = cbLocator.FindTranscript(session.ID)
			if pathErr != nil {
				return nil, fmt.Errorf("failed to resolve transcript path for codebuddy session %s: %w", session.ID, pathErr)
			}
		}
		if _, statErr := os.Stat(path); statErr != nil {
			return nil, fmt.Errorf("failed to read codebuddy transcript for session %s at %s: %w", session.ID, path, statErr)
		}
		files = append(files, File{Path: path, Provider: conversation.ProviderCodebuddy, SessionID: session.ID})
	}
	return files, nil
}
