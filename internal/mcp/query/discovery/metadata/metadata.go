// Package metadata owns get_session_metadata's data shaping: per-file metadata
// enumeration (size, modified-at, record counts), the per-provider breakdowns,
// and the JSONL schema / query-template documentation attached to the response.
// It composes the pure-data schema and templates packages with the path/scope
// resolution owned by the paths package; the directory-oriented
// get_session_directory shaping lives in the parent discovery package.
package metadata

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
	"github.com/yaleh/meta-cc/internal/mcp/query/discovery/paths"
	"github.com/yaleh/meta-cc/internal/mcp/query/discovery/schema"
	"github.com/yaleh/meta-cc/internal/mcp/query/discovery/templates"
	"github.com/yaleh/meta-cc/internal/mcp/query/engine"
	"github.com/yaleh/meta-cc/internal/provider/rawfiles"
	"github.com/yaleh/meta-cc/internal/query/catalog"
)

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
		queryTemplates = templates.DefaultClaudeQueryTemplates()
	}

	return map[string]interface{}{
		"provider":        string(conversation.ProviderClaude),
		"scope":           scope,
		"base_dir":        baseDir,
		"file_count":      len(fileMetadata),
		"files":           fileMetadata,
		"jsonl_schema":    schema.ClaudeJSONLSchema(),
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
	projectPath, err := paths.ResolveProjectPath(workingDir)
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
		"jsonl_schema":    schema.CodexJSONLSchema(),
		"query_templates": templates.CodexQueryTemplates(),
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
