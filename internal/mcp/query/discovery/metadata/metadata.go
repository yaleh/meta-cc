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
	"time"

	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/mcp/query/discovery/paths"
	"github.com/yaleh/meta-cc/internal/mcp/query/discovery/providerdispatch"
	"github.com/yaleh/meta-cc/internal/mcp/query/discovery/schema"
	"github.com/yaleh/meta-cc/internal/mcp/query/discovery/templates"
	"github.com/yaleh/meta-cc/internal/provider/rawfiles"
	"github.com/yaleh/meta-cc/internal/query/catalog"
	"github.com/yaleh/meta-cc/internal/query/corpus"
)

// BuildMetadataResult dispatches get_session_metadata's provider-specific
// shaping. The provider switch and the all-provider fan-out live in
// discovery/providerdispatch, shared with get_session_directory's dispatch, so a
// provider-dispatch change lands once. An invalid provider name is rejected
// with the exact message callers have always received.
func BuildMetadataResult(ctx context.Context, providerName, scope, workingDir string) (map[string]interface{}, error) {
	return providerdispatch.Dispatch(ctx, providerName, scope, []providerdispatch.Provider{
		{Name: "claude", Build: func(context.Context) (map[string]interface{}, error) {
			return buildClaudeMetadataResult(scope, workingDir)
		}},
		{Name: "codex", Build: func(ctx context.Context) (map[string]interface{}, error) {
			return buildCodexMetadataResult(ctx, scope, workingDir)
		}},
		{Name: "agy", Build: func(ctx context.Context) (map[string]interface{}, error) {
			return buildAgyMetadataResult(ctx, scope, workingDir)
		}},
		{Name: "codebuddy", Build: func(ctx context.Context) (map[string]interface{}, error) {
			return buildCodebuddyMetadataResult(ctx, scope, workingDir)
		}},
	}, map[string]interface{}{
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// buildClaudeMetadataResult implements the original (pre-DIR-024) Claude-only
// get_session_metadata behavior unchanged, so an explicit provider="claude"
// (and the host default when launched from Claude Code) remains backward
// compatible.
func buildClaudeMetadataResult(scope, workingDir string) (map[string]interface{}, error) {
	// Get JSONL files for the scope (include subagents by default)
	files, err := corpus.GetQueryFiles(scope, workingDir, true)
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

// buildAgyMetadataResult resolves raw agy transcript files for the given
// scope/project and describes them using agy's own transcript schema. The
// schema hints are derived only from the fields the verified contract
// documents (tests/fixtures/agy/README.md); agy transcripts are not a lossy
// projection of Claude's or Codex's record shape.
func buildAgyMetadataResult(ctx context.Context, scope, workingDir string) (map[string]interface{}, error) {
	projectPath, err := paths.ResolveProjectPath(workingDir)
	if err != nil {
		return nil, err
	}

	registry := rawfiles.NewRegistry(projectPath)
	files, err := rawfiles.SelectAgyFiles(ctx, registry, scope, projectPath)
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
		"provider":        string(conversation.ProviderAgy),
		"scope":           scope,
		"file_count":      len(fileMetadata),
		"files":           fileMetadata,
		"jsonl_schema":    agyJSONLSchema(),
		"query_templates": map[string]interface{}{},
		"timestamp":       time.Now().Format(time.RFC3339),
	}, nil
}

// buildCodebuddyMetadataResult resolves raw CodeBuddy transcript files for the
// given scope/project and describes them using CodeBuddy's own transcript
// schema. CodeBuddy has no metadata database, so each file is addressed through
// the projects/<encoded-cwd>/<sessionId>.jsonl store verified in CODEBUDDY-001;
// the schema hints are derived only from the fields the contract documents
// (tests/fixtures/codebuddy/conversation-schema.json), not a lossy projection
// onto another provider's record shape.
func buildCodebuddyMetadataResult(ctx context.Context, scope, workingDir string) (map[string]interface{}, error) {
	projectPath, err := paths.ResolveProjectPath(workingDir)
	if err != nil {
		return nil, err
	}

	registry := rawfiles.NewRegistry(projectPath)
	files, err := rawfiles.SelectCodebuddyFiles(ctx, registry, scope, projectPath)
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
		"provider":        string(conversation.ProviderCodebuddy),
		"scope":           scope,
		"file_count":      len(fileMetadata),
		"files":           fileMetadata,
		"jsonl_schema":    codebuddyJSONLSchema(),
		"query_templates": map[string]interface{}{},
		"timestamp":       time.Now().Format(time.RFC3339),
	}, nil
}

// codebuddyJSONLSchema documents the contract-verified CodeBuddy transcript
// fields so a caller can write a stage-2 jq query without assuming a
// Claude/Codex/agy shape.
func codebuddyJSONLSchema() map[string]interface{} {
	return map[string]interface{}{
		"format": "codebuddy-transcript-jsonl",
		"fields": map[string]interface{}{
			"type": map[string]interface{}{
				"type": "string",
				"note": "session-meta / message / reasoning / function_call / function_call_result / ai-title / file-history-snapshot / context-usage / model-usage / turn-metrics; unmodelled types are preserved as unknown",
			},
			"id":        map[string]interface{}{"type": "string", "note": "record id; function_call/result pairing is by callId, never adjacency"},
			"timestamp": map[string]interface{}{"type": "number", "note": "epoch milliseconds"},
			"role":      map[string]interface{}{"type": "string", "note": "user / assistant on message records"},
			"content": map[string]interface{}{
				"type": "array", "note": "message content parts; input_text for the user, output_text for the assistant",
			},
			"rawContent": map[string]interface{}{"type": "array", "note": "reasoning_text parts on reasoning records"},
			"callId":     map[string]interface{}{"type": "string", "note": "pairs function_call with its function_call_result"},
			"name":       map[string]interface{}{"type": "string", "note": "tool name on function_call"},
			"arguments":  map[string]interface{}{"type": "string", "note": "JSON-encoded tool arguments on function_call"},
			"aiTitle":    map[string]interface{}{"type": "string", "note": "session title on ai-title records"},
			"providerData": map[string]interface{}{
				"type": "object", "note": "model/messageId/stepSeq/rawUsage; token usage is normalized onto message.usage",
			},
			"cwd":       map[string]interface{}{"type": "string", "note": "recorded working directory; the project boundary is an exact physical-path match"},
			"sessionId": map[string]interface{}{"type": "string", "note": "the transcript's own session id"},
		},
	}
}

// agyJSONLSchema documents the contract-verified agy transcript fields so a
// caller can write a stage-2 jq query without assuming a Claude/Codex shape.
func agyJSONLSchema() map[string]interface{} {
	return map[string]interface{}{
		"format": "agy-transcript-jsonl",
		"fields": map[string]interface{}{
			"step_index": map[string]interface{}{"type": "number", "note": "0-based step position"},
			"source":     map[string]interface{}{"type": "string", "note": "USER_EXPLICIT / USER_IMPLICIT"},
			"type": map[string]interface{}{
				"type": "string",
				"note": "USER_INPUT / PLANNER_RESPONSE / SYSTEM_MESSAGE / GENERIC / ERROR_MESSAGE",
			},
			"status":     map[string]interface{}{"type": "string", "note": "DONE / RUNNING / ERROR / CLEARED"},
			"created_at": map[string]interface{}{"type": "string", "note": "RFC3339 UTC"},
			"content":    map[string]interface{}{"type": "string", "note": "message text; tool output on GENERIC steps"},
			"thinking":   map[string]interface{}{"type": "string", "note": "planner thinking text"},
			"tool_calls": map[string]interface{}{"type": "array", "note": "PLANNER_RESPONSE: [{name, args}]"},
			"error":      map[string]interface{}{"type": "string", "note": "error text of a failed step"},
			"truncated_fields": map[string]interface{}{
				"type": "array", "note": "when present, read the same step from transcript_full.jsonl",
			},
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
