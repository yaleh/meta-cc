package analysis

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/yaleh/meta-cc/internal/locator/session"
	"github.com/yaleh/meta-cc/internal/locator/sessionfile"

	"github.com/yaleh/meta-cc/internal/config"
	"github.com/yaleh/meta-cc/internal/locator"
	"github.com/yaleh/meta-cc/internal/params"
	"github.com/yaleh/meta-cc/internal/parser"
	"github.com/yaleh/meta-cc/internal/provider/rawfiles"
	providerrecords "github.com/yaleh/meta-cc/internal/provider/records"
	"github.com/yaleh/meta-cc/internal/types"
)

// sessionLoader owns the provider/session loading stage of the analysis
// pipeline: resolving the request inputs, locating session files, parsing
// them (raw claude JSONL) or reading them through the provider abstraction,
// and normalizing the result to entries + tool calls + warnings. It carries no
// state, so the zero value is ready to use.
type sessionLoader struct{}

// loadRequest is the resolved input of one load: the four args the loading
// stage interprets, with the working directory and provider defaults filled in.
type loadRequest struct {
	scope        string
	workingDir   string
	providerName string
	sessionID    string
}

// resolveLoadRequest extracts the loader's inputs from the MCP args and fills
// the host defaults: scope defaults to "project", working_dir to the process
// cwd (via locator.ResolveWorkingDir, the single working_dir fallback), and an
// omitted/empty provider to config.OmittedProviderDefault (DIR-073).
func resolveLoadRequest(args map[string]interface{}) (loadRequest, error) {
	req := loadRequest{scope: "project"}
	if v, ok := args["scope"].(string); ok && v != "" {
		req.scope = v
	}

	workingDir, err := locator.ResolveWorkingDir(params.GetStringParam(args, "working_dir", ""))
	if err != nil {
		return loadRequest{}, err
	}
	req.workingDir = workingDir

	req.providerName = params.GetStringParam(args, "provider", "")
	// DIR-073: an omitted/empty provider resolves to the process host
	// default (config.OmittedProviderDefault), never a hard-coded claude.
	if req.providerName == "" {
		req.providerName = config.OmittedProviderDefault()
	}

	// DIR-030: session_id, when set, is an exact-thread selector distinct
	// from scope="session" ("most recent session") — it takes precedence
	// over scope entirely and reads only the one requested session.
	req.sessionID = params.GetStringParam(args, "session_id", "")
	return req, nil
}

// Load locates session files, parses them, and extracts tool calls.
// It supports "project" (default) and "session" scopes, an optional
// working_dir override, an optional provider, and an exact session_id.
//
// The returned warnings slice carries one entry per session file that could
// not be parsed (DIR-018): previously such files were skipped with a bare
// `continue`, so analysis results silently excluded data. Each skipped file
// is also logged at WARN level. Callers must surface the warnings in their
// marshaled results so MCP responses never hide data exclusion.
func (sessionLoader) Load(args map[string]interface{}) ([]types.SessionEntry, []types.ToolCall, []string, error) {
	req, err := resolveLoadRequest(args)
	if err != nil {
		return nil, nil, nil, err
	}
	if req.providerName != "claude" {
		// DIR-094: the provider path already accumulates per-session and
		// per-file diagnostics (providerrecords.Build / BuildForSession), but
		// this call site dropped them on the floor — so a codex/all analysis
		// silently excluded sessions while the claude path warned about the
		// same class of problem. Thread them through instead.
		return loadProviderData(req)
	}

	files, err := locateSessionFiles(req)
	if err != nil {
		return nil, nil, nil, err
	}

	var allEntries []types.SessionEntry
	var warnings []string
	for _, f := range files {
		p := parser.NewSessionParser(f)
		entries, err := p.ParseEntries()
		// DIR-018 (skip-and-report) extended by DIR-094 to the zero-entry
		// case: a file that parses cleanly but yields no message entries —
		// literally empty, or a metadata-only session stub — is just as
		// excluded from the result as an unparseable one, so it must be
		// warned about too. Only warning on the parse error left the
		// 8eda8f4e-style empty file invisible here. sessionfile.ExclusionFor is
		// the shared rule the claude listing path applies to the same file,
		// so both paths reach one verdict.
		if exclusion := sessionfile.ExclusionFor(f, len(entries), err); exclusion != nil {
			slog.Warn("skipping session file that contributed no data", "file", f, "error", exclusion.Err)
			warnings = append(warnings, exclusion.Warning())
			continue
		}
		allEntries = append(allEntries, entries...)
	}

	toolCalls := types.ExtractToolCalls(allEntries)
	return allEntries, toolCalls, warnings, nil
}

// locateSessionFiles resolves the raw claude JSONL files for one load request.
// The session_id branch takes precedence over scope entirely (DIR-030).
func locateSessionFiles(req loadRequest) ([]string, error) {
	loc := session.NewSessionLocator()
	switch {
	case req.sessionID != "":
		// DIR-033: loc.FromSessionID (the raw, unscoped primitive) searches
		// every project-hash directory on disk for a matching
		// {session_id}.jsonl and returns whatever it finds, with no
		// comparison against workingDir — a cross-project leak letting any
		// caller who knows a session_id read that session's content
		// regardless of the working_dir they claim to be scoped to. This was
		// the third independent instance of this exact bug class (after
		// ExecuteQueryForSession in internal/mcp/executor/provider_query.go
		// and findSessionFile in internal/provider/claude/provider.go).
		// FromSessionIDScoped crystallizes the boundary check (via
		// path.PathToHash, the same directory-naming scheme Claude Code
		// itself uses) so it is enforced once, not re-derived at each call
		// site.
		sessionFile, err := loc.FromSessionIDScoped(req.sessionID, req.workingDir)
		if err != nil {
			return nil, err
		}
		return []string{sessionFile}, nil
	case req.scope == "session":
		sessionFile, err := loc.FromProjectPath(req.workingDir)
		if err != nil {
			return nil, fmt.Errorf("failed to locate session: %w", err)
		}
		return []string{sessionFile}, nil
	default:
		files, err := loc.AllSessionsFromProject(req.workingDir)
		if err != nil {
			return nil, fmt.Errorf("failed to locate project sessions: %w", err)
		}
		return files, nil
	}
}

// loadProviderData is Load's non-claude branch: it reads the corpus through
// the provider abstraction (providerrecords.Build / BuildForSession) rather
// than the raw claude JSONL parser. It returns warnings with the same shape
// and meaning as Load's own, so callers surface them identically regardless of
// which provider answered (DIR-094).
func loadProviderData(req loadRequest) ([]types.SessionEntry, []types.ToolCall, []string, error) {
	// req.workingDir was already absolutized by resolveLoadRequest via
	// locator.ResolveWorkingDir; re-running filepath.Abs here was a second
	// encoding of that same normalization. Use the resolved value directly.
	projectPath := req.workingDir
	filters, err := rawfiles.ParseProviderFilter(req.providerName)
	if err != nil {
		return nil, nil, nil, err
	}
	registry := rawfiles.NewRegistry(projectPath)

	var (
		records  []map[string]interface{}
		warnings []string
	)
	if req.sessionID != "" {
		// DIR-030 exact-session fast path: GetSession/LoadTurns for this
		// one ID only, never ListSessions across the whole project.
		records, warnings, err = providerrecords.BuildForSession(context.Background(), registry, filters, req.sessionID, projectPath)
	} else {
		records, warnings, err = providerrecords.Build(context.Background(), registry, filters, req.scope, projectPath)
	}
	if err != nil {
		return nil, nil, warnings, err
	}
	// The providers' own listing diagnostics (per-file skips on the claude
	// path, backend degradation on the codex one) are a separate channel from
	// providerrecords' per-session warnings; fold both in.
	for _, p := range registry.Providers(filters) {
		if wp, ok := p.(interface{ Warnings() []string }); ok {
			warnings = append(warnings, wp.Warnings()...)
		}
	}
	entries, err := entriesFromRecords(records)
	if err != nil {
		return nil, nil, warnings, err
	}
	return entries, types.ExtractToolCalls(entries), warnings, nil
}

func entriesFromRecords(records []map[string]interface{}) ([]types.SessionEntry, error) {
	entries := make([]types.SessionEntry, 0, len(records))
	for _, record := range records {
		data, err := json.Marshal(record)
		if err != nil {
			return nil, err
		}
		var entry types.SessionEntry
		if err := json.Unmarshal(data, &entry); err != nil {
			return nil, err
		}
		if entry.IsMessage() {
			entries = append(entries, entry)
		}
	}
	return entries, nil
}
