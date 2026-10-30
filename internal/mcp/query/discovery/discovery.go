// Package discovery owns the Stage-1 discovery tools' data-shaping: Claude's
// session-directory metadata, Codex's raw rollout files, the per-provider
// breakdowns, and the JSONL schema/query-template documentation returned by
// get_session_metadata. The MCP argument parsing for those tools lives in the
// sibling stage package; the jq engine they read the corpus through lives in
// the sibling engine package.
package discovery

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/locator"
	"github.com/yaleh/meta-cc/internal/mcp/query/engine"
	providerpkg "github.com/yaleh/meta-cc/internal/provider"
	"github.com/yaleh/meta-cc/internal/provider/rawfiles"
	"github.com/yaleh/meta-cc/internal/query/catalog"
)

// DirectoryMetadata holds metadata about a session directory
type DirectoryMetadata struct {
	FileCount  int
	TotalSize  int64
	OldestFile string // RFC3339 timestamp
	NewestFile string // RFC3339 timestamp
}

// BuildDirectoryResult dispatches get_session_directory's provider-specific
// shaping. An invalid provider name is rejected with the exact message callers
// have always received.
func BuildDirectoryResult(ctx context.Context, providerName, scope, workingDir string) (map[string]interface{}, error) {
	switch providerName {
	case "claude":
		return buildClaudeDirectoryResult(scope, workingDir)
	case "codex":
		return buildCodexDirectoryResult(ctx, scope, workingDir)
	case "all":
		return buildAllDirectoryResult(ctx, scope, workingDir)
	default:
		return nil, fmt.Errorf("invalid provider %q: must be \"claude\", \"codex\", or \"all\"", providerName)
	}
}

// buildClaudeDirectoryResult implements the original (pre-DIR-024) Claude-only
// get_session_directory behavior unchanged, so an explicit provider="claude"
// (and the host default when launched from Claude Code) remains backward
// compatible.
func buildClaudeDirectoryResult(scope, workingDir string) (map[string]interface{}, error) {
	directory, err := GetDirectoryForScope(scope, workingDir)
	if err != nil {
		return nil, err
	}

	metadata, err := CollectDirectoryMetadata(directory)
	if err != nil {
		return nil, err
	}

	// Count subagent files (always, regardless of include_subagents — so callers know what they're opting out of)
	mainFiles, _ := engine.GetQueryFiles(scope, workingDir, false)
	allFiles, _ := engine.GetQueryFiles(scope, workingDir, true)
	subagentFileCount := len(allFiles) - len(mainFiles)
	if subagentFileCount < 0 {
		subagentFileCount = 0
	}

	return map[string]interface{}{
		"provider":            string(conversation.ProviderClaude),
		"directory":           directory,
		"scope":               scope,
		"file_count":          len(mainFiles),
		"total_size_bytes":    metadata.TotalSize,
		"oldest_file":         metadata.OldestFile,
		"newest_file":         metadata.NewestFile,
		"subagent_file_count": subagentFileCount,
		// DIR-098: the corpus is enumerated with its health attached, so a
		// corrupt file (the 8eda8f4e empty/truncated shape) is discoverable
		// here — before it hard-crashes a downstream query_sessions. Empty for
		// a healthy corpus.
		"malformed_files": providerpkg.MalformedFiles(mainFiles, providerpkg.KindClaudeSession),
	}, nil
}

// buildCodexDirectoryResult resolves raw Codex rollout files for the given
// scope/project and summarizes them. Codex sessions are not necessarily
// stored under one flat directory (unlike Claude's per-project session
// directory), so the response exposes an explicit "files" list; "directory"
// is only populated when every selected file happens to share one parent.
func buildCodexDirectoryResult(ctx context.Context, scope, workingDir string) (map[string]interface{}, error) {
	projectPath, err := resolveProjectPath(workingDir)
	if err != nil {
		return nil, err
	}

	registry := rawfiles.NewRegistry(projectPath)
	files, err := rawfiles.SelectCodexFiles(ctx, registry, scope, projectPath)
	if err != nil {
		return nil, err
	}

	paths := make([]string, 0, len(files))
	var totalSize int64
	var oldest, newest time.Time
	for _, f := range files {
		info, statErr := os.Stat(f.Path)
		if statErr != nil {
			continue
		}
		paths = append(paths, f.Path)
		totalSize += info.Size()
		modTime := info.ModTime()
		if oldest.IsZero() || modTime.Before(oldest) {
			oldest = modTime
		}
		if newest.IsZero() || modTime.After(newest) {
			newest = modTime
		}
	}

	// DIR-098: probe every selected rollout, not just the stat-able ones, so a
	// file that could not even be stat'd is named instead of silently vanishing
	// from "files" above. KindRaw: Codex rollouts are not Claude-shaped, so only
	// readability is judged.
	allPaths := make([]string, 0, len(files))
	for _, f := range files {
		allPaths = append(allPaths, f.Path)
	}

	result := map[string]interface{}{
		"provider":         string(conversation.ProviderCodex),
		"scope":            scope,
		"files":            paths,
		"file_count":       len(paths),
		"total_size_bytes": totalSize,
		"directory":        commonDirectory(paths),
		"malformed_files":  providerpkg.MalformedFiles(allPaths, providerpkg.KindRaw),
	}
	if !oldest.IsZero() {
		result["oldest_file"] = oldest.Format(time.RFC3339)
	}
	if !newest.IsZero() {
		result["newest_file"] = newest.Format(time.RFC3339)
	}
	return result, nil
}

// buildAllDirectoryResult returns an explicit per-provider breakdown so
// callers never mistake Claude's directory-based corpus for Codex's raw-file
// corpus (or vice versa). A provider that legitimately has no data produces a
// warning rather than being silently dropped; the call only fails outright
// when *no* provider produced data.
func buildAllDirectoryResult(ctx context.Context, scope, workingDir string) (map[string]interface{}, error) {
	providers := map[string]interface{}{}
	var warnings []string

	if claudeResult, err := buildClaudeDirectoryResult(scope, workingDir); err != nil {
		warnings = append(warnings, fmt.Sprintf("claude: %v", err))
	} else {
		providers["claude"] = claudeResult
	}

	if codexResult, err := buildCodexDirectoryResult(ctx, scope, workingDir); err != nil {
		warnings = append(warnings, fmt.Sprintf("codex: %v", err))
	} else {
		providers["codex"] = codexResult
	}

	if len(providers) == 0 {
		return nil, fmt.Errorf("no session data available for any provider: %s", strings.Join(warnings, "; "))
	}

	return map[string]interface{}{
		"provider":  "all",
		"scope":     scope,
		"providers": providers,
		"warnings":  warnings,
	}, nil
}

// resolveProjectPath resolves the effective project path for provider-aware
// discovery: an explicit working_dir argument, absolutized, or the server's
// current working directory when none was supplied.
//
// It also resolves symlinks, because the Codex discovery path does NOT funnel
// this value through locator.PathToHash: rawfiles.SelectCodexFiles matches
// sessions with a RAW cwd comparison (providerrecords.FilterSessionsForScope).
// A symlinked alias working_dir would therefore filter every Codex session out
// and surface "no codex sessions found for project <alias>" while the physical
// path returns the corpus. Resolving to the physical form makes the two forms
// equivalent; on resolution failure the Abs'd path is kept, so a genuinely
// nonexistent path stays the existing loud, named miss.
func resolveProjectPath(workingDir string) (string, error) {
	projectPath := workingDir
	if projectPath == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("failed to determine working directory: %w", err)
		}
		projectPath = cwd
	}
	if abs, err := filepath.Abs(projectPath); err == nil {
		projectPath = abs
	}
	if resolved, err := filepath.EvalSymlinks(projectPath); err == nil {
		return resolved, nil
	}
	return projectPath, nil
}

// commonDirectory returns the shared parent directory of paths when every
// path lives in the same directory, or nil when they diverge (Codex rollout
// files may be scattered across multiple directories, e.g. one per day).
func commonDirectory(paths []string) interface{} {
	if len(paths) == 0 {
		return nil
	}
	dir := filepath.Dir(paths[0])
	for _, p := range paths[1:] {
		if filepath.Dir(p) != dir {
			return nil
		}
	}
	return dir
}

// GetDirectoryForScope returns the Claude session directory path for the
// given scope. workingDir overrides the server's current working directory
// when non-empty.
func GetDirectoryForScope(scope, workingDir string) (string, error) {
	projectPath := workingDir
	if projectPath == "" {
		cwd, err := os.Getwd()
		if err != nil {
			cwd = "."
		}
		projectPath = cwd
	}

	loc := locator.NewSessionLocator()

	if scope == "session" {
		sessionFile, err := loc.FromProjectPath(projectPath)
		if err != nil {
			return "", fmt.Errorf("failed to locate current session: %w", err)
		}
		return filepath.Dir(sessionFile), nil
	}

	sessionFiles, err := loc.AllSessionsFromProject(projectPath)
	if err != nil {
		return "", fmt.Errorf("failed to locate project sessions: %w", err)
	}

	if len(sessionFiles) == 0 {
		return "", fmt.Errorf("no sessions found for project")
	}

	return filepath.Dir(sessionFiles[0]), nil
}

// CollectDirectoryMetadata scans a directory and collects metadata about .jsonl files
func CollectDirectoryMetadata(directory string) (*DirectoryMetadata, error) {
	metadata := &DirectoryMetadata{}

	pattern := filepath.Join(directory, "*.jsonl")
	files, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("failed to scan directory: %w", err)
	}

	var oldestTime, newestTime time.Time

	for _, file := range files {
		info, err := os.Stat(file)
		if err != nil {
			continue
		}

		metadata.FileCount++
		metadata.TotalSize += info.Size()

		modTime := info.ModTime()
		if oldestTime.IsZero() || modTime.Before(oldestTime) {
			oldestTime = modTime
		}
		if newestTime.IsZero() || modTime.After(newestTime) {
			newestTime = modTime
		}
	}

	if !oldestTime.IsZero() {
		metadata.OldestFile = oldestTime.Format(time.RFC3339)
	}
	if !newestTime.IsZero() {
		metadata.NewestFile = newestTime.Format(time.RFC3339)
	}

	return metadata, nil
}

// BuildMetadataResult dispatches get_session_metadata's provider-specific
// shaping. An invalid provider name is rejected with the exact message callers
// have always received.
func BuildMetadataResult(ctx context.Context, providerName, scope, workingDir string) (map[string]interface{}, error) {
	switch providerName {
	case "claude":
		return buildClaudeMetadataResult(scope, workingDir)
	case "codex":
		return buildCodexMetadataResult(ctx, scope, workingDir)
	case "all":
		return buildAllMetadataResult(ctx, scope, workingDir)
	default:
		return nil, fmt.Errorf("invalid provider %q: must be \"claude\", \"codex\", or \"all\"", providerName)
	}
}

// buildClaudeMetadataResult implements the original (pre-DIR-024) Claude-only
// get_session_metadata behavior unchanged, so an explicit provider="claude"
// (and the host default when launched from Claude Code) remains backward
// compatible.
func buildClaudeMetadataResult(scope, workingDir string) (map[string]interface{}, error) {
	// Get JSONL files for the scope (include subagents by default)
	files, err := engine.GetQueryFiles(scope, workingDir, true)
	if err != nil {
		return nil, fmt.Errorf("failed to get JSONL files for scope %s: %w", scope, err)
	}
	// Derive base directory from first file for schema documentation
	baseDir := ""
	if len(files) > 0 {
		baseDir = filepath.Dir(files[0])
	}

	// Collect file metadata
	fileMetadata := make([]map[string]interface{}, 0, len(files))
	for _, file := range files {
		info, err := os.Stat(file)
		if err != nil {
			continue
		}

		recordCount, err := CountLines(file)
		if err != nil {
			recordCount = 0
		}

		fileMetadata = append(fileMetadata, map[string]interface{}{
			"path":        file,
			"size_bytes":  info.Size(),
			"modified_at": info.ModTime().Format(time.RFC3339),
			"records":     recordCount,
		})
	}

	// Load query templates
	templateMap, err := catalog.LoadTemplates()
	if err != nil {
		templateMap = make(map[string]catalog.QueryTemplate)
	}

	queryTemplates := make(map[string]interface{})
	for name, template := range templateMap {
		examples := make([]string, len(template.Examples))
		for i, example := range template.Examples {
			examples[i] = example.Command
		}

		queryTemplates[name] = map[string]interface{}{
			"description": template.Description,
			"filter":      template.Filter,
			"category":    template.Category,
			"examples":    examples,
			"parameters":  template.Parameters,
		}
	}

	if len(queryTemplates) == 0 {
		queryTemplates = defaultClaudeQueryTemplates()
	}

	return map[string]interface{}{
		"provider":        string(conversation.ProviderClaude),
		"scope":           scope,
		"base_dir":        baseDir,
		"file_count":      len(fileMetadata),
		"files":           fileMetadata,
		"jsonl_schema":    claudeJSONLSchema(),
		"query_templates": queryTemplates,
		"timestamp":       time.Now().Format(time.RFC3339),
	}, nil
}

// buildCodexMetadataResult resolves raw Codex rollout files for the given
// scope/project and describes them using Codex's own raw event schema.
// Codex rollout files use a fundamentally different shape than Claude's
// JSONL (session_meta/turn_context/event_msg/response_item for the legacy
// schema, or thread.started/turn.started/item.* for the new schema), so the
// schema hints and query templates returned here are Codex-specific rather
// than a lossy projection onto Claude's schema.
func buildCodexMetadataResult(ctx context.Context, scope, workingDir string) (map[string]interface{}, error) {
	projectPath, err := resolveProjectPath(workingDir)
	if err != nil {
		return nil, err
	}

	registry := rawfiles.NewRegistry(projectPath)
	files, err := rawfiles.SelectCodexFiles(ctx, registry, scope, projectPath)
	if err != nil {
		return nil, err
	}

	fileMetadata := make([]map[string]interface{}, 0, len(files))
	for _, f := range files {
		info, statErr := os.Stat(f.Path)
		if statErr != nil {
			continue
		}

		recordCount, countErr := CountLines(f.Path)
		if countErr != nil {
			recordCount = 0
		}

		fileMetadata = append(fileMetadata, map[string]interface{}{
			"path":        f.Path,
			"session_id":  f.SessionID,
			"size_bytes":  info.Size(),
			"modified_at": info.ModTime().Format(time.RFC3339),
			"records":     recordCount,
		})
	}

	return map[string]interface{}{
		"provider":        string(conversation.ProviderCodex),
		"scope":           scope,
		"file_count":      len(fileMetadata),
		"files":           fileMetadata,
		"jsonl_schema":    codexJSONLSchema(),
		"query_templates": codexQueryTemplates(),
		"timestamp":       time.Now().Format(time.RFC3339),
	}, nil
}

// buildAllMetadataResult returns an explicit per-provider breakdown of file
// metadata and schema hints. It never merges Claude and Codex file lists or
// schemas — see rawfiles package docs for why that would be misleading.
func buildAllMetadataResult(ctx context.Context, scope, workingDir string) (map[string]interface{}, error) {
	providers := map[string]interface{}{}
	var warnings []string

	if claudeResult, err := buildClaudeMetadataResult(scope, workingDir); err != nil {
		warnings = append(warnings, fmt.Sprintf("claude: %v", err))
	} else {
		providers["claude"] = claudeResult
	}

	if codexResult, err := buildCodexMetadataResult(ctx, scope, workingDir); err != nil {
		warnings = append(warnings, fmt.Sprintf("codex: %v", err))
	} else {
		providers["codex"] = codexResult
	}

	if len(providers) == 0 {
		return nil, fmt.Errorf("no session data available for any provider: %s", strings.Join(warnings, "; "))
	}

	return map[string]interface{}{
		"provider":  "all",
		"scope":     scope,
		"providers": providers,
		"warnings":  warnings,
		"timestamp": time.Now().Format(time.RFC3339),
	}, nil
}

// claudeJSONLSchema documents the Claude Code session JSONL record shape.
func claudeJSONLSchema() map[string]interface{} {
	return map[string]interface{}{
		"common_fields": []map[string]string{
			{"name": "type", "description": "Record type (user, assistant, system, summary, etc.)"},
			{"name": "timestamp", "description": "ISO8601 timestamp of the record"},
			{"name": "message", "description": "Message content with structured data"},
			{"name": "cwd", "description": "Current working directory"},
			{"name": "gitBranch", "description": "Git branch at time of record"},
		},
		"user_message_fields": []map[string]string{
			{"name": "message.content", "description": "User message content (string or array of content blocks)"},
			{"name": "message.role", "description": "Always 'user' for user messages"},
		},
		"assistant_message_fields": []map[string]string{
			{"name": "message.content", "description": "Assistant response content (array of content blocks)"},
			{"name": "message.role", "description": "Always 'assistant' for assistant messages"},
			{"name": "message.usage", "description": "Token usage statistics"},
		},
		"tool_fields": []map[string]string{
			{"name": "message.content[].type", "description": "Content block type (text, tool_use, tool_result)"},
			{"name": "message.content[].name", "description": "Tool name (for tool_use blocks)"},
			{"name": "message.content[].input", "description": "Tool input parameters (for tool_use blocks)"},
			{"name": "message.content[].is_error", "description": "Error flag (for tool_result blocks)"},
		},
	}
}

// defaultClaudeQueryTemplates is the fallback template set used when
// catalog.LoadTemplates() finds nothing on disk.
func defaultClaudeQueryTemplates() map[string]interface{} {
	return map[string]interface{}{
		"user_messages": map[string]interface{}{
			"description": "Filter for user messages",
			"filter":      "select(.type == \"user\")",
			"category":    "message_type",
		},
		"assistant_messages": map[string]interface{}{
			"description": "Filter for assistant messages",
			"filter":      "select(.type == \"assistant\")",
			"category":    "message_type",
		},
		"tool_errors": map[string]interface{}{
			"description": "Filter for tool errors",
			"filter":      "select(.type == \"user\" and (.message.content | type == \"array\")) | select(.message.content[] | select(.type == \"tool_result\" and .is_error == true))",
			"category":    "error_analysis",
		},
		"time_range": map[string]interface{}{
			"description": "Filter by time range (example: last 24 hours)",
			"filter":      "select(.timestamp >= \"2025-10-29T00:00:00Z\")",
			"category":    "time_filtering",
		},
		"smart_file_filter": map[string]interface{}{
			"description": "Smart file filtering based on metadata",
			"filter":      "# Use file metadata to construct efficient file selection",
			"category":    "file_filtering",
		},
	}
}

// codexJSONLSchema documents the raw Codex rollout record shape. Codex has
// shipped two on-disk schema versions; both are documented here since a
// single rollout file only ever uses one, detected from its first line.
func codexJSONLSchema() map[string]interface{} {
	return map[string]interface{}{
		"common_fields": []map[string]string{
			{"name": "timestamp", "description": "ISO8601 timestamp of the record"},
			{"name": "type", "description": "Record type. Legacy schema: session_meta, turn_context, event_msg, response_item. New schema: thread.started, turn.started, item.message, item.tool_call, item.tool_result, turn.completed"},
			{"name": "payload", "description": "Event-specific payload; shape depends on type (see legacy_response_item_fields / new_schema_fields)"},
		},
		"legacy_response_item_fields": []map[string]string{
			{"name": "payload.type", "description": "message | function_call | function_call_output | custom_tool_call | custom_tool_call_output | reasoning (for type == response_item)"},
			{"name": "payload.role", "description": "user | assistant | developer | system (for payload.type == message)"},
			{"name": "payload.content", "description": "Array of content blocks with .type and .text (for payload.type == message)"},
			{"name": "payload.name", "description": "Tool name (for payload.type == function_call / custom_tool_call)"},
			{"name": "payload.output", "description": "Tool output (for payload.type == function_call_output / custom_tool_call_output)"},
			{"name": "payload.is_error", "description": "Error flag (for payload.type == function_call_output / custom_tool_call_output)"},
		},
		"legacy_event_msg_fields": []map[string]string{
			{"name": "payload.type", "description": "user_message | agent_message | token_count | task_started (for type == event_msg)"},
			{"name": "payload.message", "description": "Message text (for payload.type == user_message / agent_message)"},
		},
		"new_schema_fields": []map[string]string{
			{"name": "payload.role", "description": "user | assistant (for type == item.message)"},
			{"name": "payload.content", "description": "Message text (for type == item.message)"},
			{"name": "payload.name", "description": "Tool name (for type == item.tool_call)"},
			{"name": "payload.input", "description": "Tool input (for type == item.tool_call)"},
			{"name": "payload.output", "description": "Tool output (for type == item.tool_result)"},
			{"name": "payload.is_error", "description": "Error flag (for type == item.tool_result)"},
		},
	}
}

// codexQueryTemplates provides jq starting points against Codex's raw
// (non-normalized) rollout schema.
func codexQueryTemplates() map[string]interface{} {
	return map[string]interface{}{
		"user_messages": map[string]interface{}{
			"description": "Filter for user messages (legacy + new schema)",
			"filter":      `select((.type == "response_item" and .payload.type == "message" and .payload.role == "user") or (.type == "event_msg" and .payload.type == "user_message") or (.type == "item.message" and .payload.role == "user"))`,
			"category":    "message_type",
		},
		"assistant_messages": map[string]interface{}{
			"description": "Filter for assistant messages (legacy + new schema)",
			"filter":      `select((.type == "response_item" and .payload.type == "message" and .payload.role == "assistant") or (.type == "event_msg" and .payload.type == "agent_message") or (.type == "item.message" and .payload.role == "assistant"))`,
			"category":    "message_type",
		},
		"tool_errors": map[string]interface{}{
			"description": "Filter for failed tool calls (legacy + new schema)",
			"filter":      `select((.type == "response_item" and (.payload.type == "function_call_output" or .payload.type == "custom_tool_call_output") and .payload.is_error == true) or (.type == "item.tool_result" and .payload.is_error == true))`,
			"category":    "error_analysis",
		},
		"time_range": map[string]interface{}{
			"description": "Filter by time range (example: last 24 hours)",
			"filter":      "select(.timestamp >= \"2025-10-29T00:00:00Z\")",
			"category":    "time_filtering",
		},
	}
}

// CountLines counts the number of lines in a file (approximate record count).
//
// NOTE(DIR-038): this hand-rolled bufio.NewReader + ReadBytes('\n') loop
// predates and duplicates the shape now crystallized in
// parser.ReadLineBounded (internal/parser/bounded_reader.go). Migrating it
// is tracked as optional/best-effort follow-up, not done here, to keep this
// task's diff scoped to closing the check-no-scanner violation in
// internal/provider/codex/appserver/client.go.
func CountLines(filename string) (int, error) {
	f, err := os.Open(filename)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	r := bufio.NewReader(f)
	count := 0
	for {
		line, err := r.ReadBytes('\n')
		if len(line) > 0 {
			count++
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return count, err
		}
	}
	return count, nil
}
