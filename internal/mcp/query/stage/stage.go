// Package stage owns the MCP-facing argument parsing and response shaping for
// the Stage-1 discovery tools (get_session_directory, inspect_session_files,
// get_session_metadata) and the Stage-2 execute_stage2_query tool. The data
// shaping it delegates to lives in the sibling discovery package; the jq engine
// lives in engine; the two-stage execution engine is internal/query/engine.
package stage

import (
	"context"
	"fmt"
	"os"

	"github.com/yaleh/meta-cc/internal/config"
	"github.com/yaleh/meta-cc/internal/mcp/query/discovery"
	"github.com/yaleh/meta-cc/internal/query/engine"
	queryfiles "github.com/yaleh/meta-cc/internal/query/files"
)

// stageProviderArg resolves the stage-1 `provider` argument (DIR-073): an
// explicit claude/codex/all passes through unchanged; an omitted/empty value
// resolves to the host that launched this MCP process via
// config.OmittedProviderDefault — the same single source of truth the
// executor handlers, pipeline, raw-file selection, and analysis dispatch use.
func stageProviderArg(args map[string]interface{}) string {
	if providerName, ok := args["provider"].(string); ok && providerName != "" {
		return providerName
	}
	return config.OmittedProviderDefault()
}

// HandleGetSessionDirectory implements get_session_directory tool
func HandleGetSessionDirectory(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	scope, ok := args["scope"].(string)
	if !ok || scope == "" {
		return nil, fmt.Errorf("scope parameter is required")
	}

	if scope != "session" && scope != "project" {
		return nil, fmt.Errorf("invalid scope: %s (must be 'session' or 'project')", scope)
	}

	providerName := stageProviderArg(args)
	workingDir, _ := args["working_dir"].(string)

	return discovery.BuildDirectoryResult(ctx, providerName, scope, workingDir)
}

// HandleInspectSessionFiles implements inspect_session_files tool
func HandleInspectSessionFiles(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	filesRaw, ok := args["files"]
	if !ok {
		return nil, fmt.Errorf("files parameter is required")
	}

	filesInterface, ok := filesRaw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("files must be an array")
	}

	files := make([]string, 0, len(filesInterface))
	for i, fileRaw := range filesInterface {
		file, ok := fileRaw.(string)
		if !ok {
			return nil, fmt.Errorf("file at index %d is not a string", i)
		}
		files = append(files, file)
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("files array cannot be empty")
	}

	// DIR-079 / ADR-009: get_session_directory naturally returns a directory
	// (provider=claude) or a files list (provider=codex/all), so callers often
	// hand the directory straight back. Reject a directory entry with a
	// structured correction naming the exact supported workflow, rather than
	// letting it fail deep in the reader with a low-level "is a directory"
	// error. Path sandboxing is preserved: the directory is never expanded.
	for i, file := range files {
		info, err := os.Stat(file)
		if err != nil {
			continue // unreadable here; InspectFiles reports it with context
		}
		if info.IsDir() {
			return nil, fmt.Errorf(
				"inspect_session_files entry %d is a directory (%s), but this tool expects session file paths.\n"+
					"To inspect a session directory, resolve its files first:\n"+
					"  1. call get_session_directory(scope=\"project\"|\"session\") and use its \"files\" list (provider=\"codex\"/\"all\"),\n"+
					"     or glob the returned \"directory\" for *.jsonl (provider=\"claude\");\n"+
					"  2. pass those file paths: inspect_session_files(files=[\"<dir>/session.jsonl\", ...]).",
				i, file)
		}
	}

	includeSamples := false
	if samplesRaw, ok := args["include_samples"]; ok {
		includeSamples, ok = samplesRaw.(bool)
		if !ok {
			return nil, fmt.Errorf("include_samples must be a boolean")
		}
	}

	// DIR-098: InspectFiles cannot fail per-file — a bad file is reported as
	// structured data on that file (and in malformed_files) rather than
	// aborting the batch, so one corrupt entry no longer erases the rest.
	return queryfiles.InspectFiles(files, includeSamples), nil
}

// HandleExecuteStage2Query implements execute_stage2_query tool
func HandleExecuteStage2Query(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	filesRaw, ok := args["files"]
	if !ok {
		return nil, fmt.Errorf("files parameter is required")
	}

	filesInterface, ok := filesRaw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("files must be an array")
	}

	files := make([]string, 0, len(filesInterface))
	for i, fileRaw := range filesInterface {
		file, ok := fileRaw.(string)
		if !ok {
			return nil, fmt.Errorf("file at index %d is not a string", i)
		}
		files = append(files, file)
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("files array cannot be empty")
	}

	filter, ok := args["filter"].(string)
	if !ok || filter == "" {
		return nil, fmt.Errorf("filter parameter is required")
	}

	sort := ""
	if sortRaw, ok := args["sort"]; ok {
		sort, _ = sortRaw.(string)
	}

	transform := ""
	if transformRaw, ok := args["transform"]; ok {
		transform, _ = transformRaw.(string)
	}

	limit := 0
	if limitRaw, ok := args["limit"]; ok {
		switch v := limitRaw.(type) {
		case float64:
			limit = int(v)
		case int:
			limit = v
		}
	}

	stage2Query := &engine.Stage2Query{
		Files:     files,
		Filter:    filter,
		Sort:      sort,
		Transform: transform,
		Limit:     limit,
	}

	result, err := engine.ExecuteStage2Query(stage2Query)
	if err != nil {
		return nil, fmt.Errorf("failed to execute stage 2 query: %w", err)
	}

	warnings := result.Warnings
	if warnings == nil {
		warnings = []string{}
	}

	d := result.Diagnostics
	skipWarnings := d.SkipWarnings
	if skipWarnings == nil {
		skipWarnings = []string{}
	}

	return map[string]interface{}{
		"results": result.Results,
		"metadata": map[string]interface{}{
			"execution_time_ms":     result.Metadata.ExecutionTimeMs,
			"files_processed":       result.Metadata.FilesProcessed,
			"total_records_scanned": result.Metadata.TotalRecordsScanned,
			"results_returned":      result.Metadata.ResultsReturned,
			"truncated":             result.Metadata.Truncated,
		},
		// DIR-079 / ADR-009: uniform, bounded query-accounting envelope so
		// callers can distinguish an empty result from an incomplete or
		// degraded search without source inspection.
		"diagnostics": map[string]interface{}{
			"backend":            d.Backend,
			"provider":           d.Provider,
			"provider_effective": d.ProviderEffective,
			"files_considered":   d.FilesConsidered,
			"files_loaded":       d.FilesLoaded,
			"files_skipped":      d.FilesSkipped,
			"records_scanned":    d.RecordsScanned,
			"matches_returned":   d.MatchesReturned,
			"truncated":          d.Truncated,
			"degraded":           d.Degraded,
			"skip_warnings":      skipWarnings,
		},
		"warnings": warnings,
	}, nil
}

// HandleGetSessionMetadata implements get_session_metadata tool
func HandleGetSessionMetadata(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	// Parse scope parameter (defaults to "project")
	scope := "project"
	if scopeRaw, ok := args["scope"].(string); ok && scopeRaw != "" {
		scope = scopeRaw
	}

	// Validate scope
	if scope != "session" && scope != "project" {
		return nil, fmt.Errorf("invalid scope: %s (must be 'session' or 'project')", scope)
	}

	providerName := stageProviderArg(args)
	workingDir, _ := args["working_dir"].(string)

	return discovery.BuildMetadataResult(ctx, providerName, scope, workingDir)
}
