// Package discovery owns the Stage-1 discovery tools' directory-oriented
// data shaping: Claude's session-directory metadata, Codex's raw rollout files,
// and the per-provider breakdowns returned by get_session_directory. The
// responsibilities the package used to conflate now each live in their own
// sibling package:
//
//   - discovery/paths: provider-aware path and scope resolution
//   - discovery/metadata: get_session_metadata's per-file metadata enumeration
//   - discovery/schema: JSONL record-shape documentation
//   - discovery/templates: jq query-template catalogs
//
// The MCP argument parsing for these tools lives in the sibling stage package;
// the jq engine they read the corpus through lives in the sibling engine
// package. The exported surface here is the directory-result dispatch plus thin
// re-exports kept so existing callers (facade, stage) do not change.
package discovery

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/mcp/query/discovery/metadata"
	"github.com/yaleh/meta-cc/internal/mcp/query/discovery/paths"
	"github.com/yaleh/meta-cc/internal/mcp/query/engine"
	providerpkg "github.com/yaleh/meta-cc/internal/provider"
	"github.com/yaleh/meta-cc/internal/provider/rawfiles"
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
	directory, err := paths.GetDirectoryForScope(scope, workingDir)
	if err != nil {
		return nil, err
	}

	dirMeta, err := CollectDirectoryMetadata(directory)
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
		"total_size_bytes":    dirMeta.TotalSize,
		"oldest_file":         dirMeta.OldestFile,
		"newest_file":         dirMeta.NewestFile,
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
	projectPath, err := paths.ResolveProjectPath(workingDir)
	if err != nil {
		return nil, err
	}

	registry := rawfiles.NewRegistry(projectPath)
	files, err := rawfiles.SelectCodexFiles(ctx, registry, scope, projectPath)
	if err != nil {
		return nil, err
	}

	filePaths := make([]string, 0, len(files))
	var totalSize int64
	var oldest, newest time.Time
	for _, f := range files {
		info, statErr := os.Stat(f.Path)
		if statErr != nil {
			continue
		}
		filePaths = append(filePaths, f.Path)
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
		"files":            filePaths,
		"file_count":       len(filePaths),
		"total_size_bytes": totalSize,
		"directory":        paths.CommonDirectory(filePaths),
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

// The following re-exports keep the pre-split exported surface (consumed by the
// query facade and stage packages) stable while the implementations live in
// their focused sibling packages.

// GetDirectoryForScope returns the Claude session directory path for the
// given scope. workingDir overrides the server's current working directory
// when non-empty.
var GetDirectoryForScope = paths.GetDirectoryForScope

// BuildMetadataResult dispatches get_session_metadata's provider-specific
// shaping.
var BuildMetadataResult = metadata.BuildMetadataResult

// CountLines counts the number of lines in a file (approximate record count).
var CountLines = metadata.CountLines
