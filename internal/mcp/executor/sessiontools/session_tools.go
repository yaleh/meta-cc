// Package sessiontools owns the session-directory / two-stage-query tool
// family (cleanup_temp_files, get_session_directory, inspect_session_files,
// execute_stage2_query, get_session_metadata). They are direct delegates to
// the mcp/query and mcp/response layers and need no executor state.
package sessiontools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/yaleh/meta-cc/internal/mcp/executor/dispatch"
	mcquery "github.com/yaleh/meta-cc/internal/mcp/query"
	responsepkg "github.com/yaleh/meta-cc/internal/mcp/response"
)

// HandleCleanupTempFiles implements cleanup_temp_files.
func HandleCleanupTempFiles(_ context.Context, _ dispatch.Dispatcher, params map[string]interface{}) (string, error) {
	return responsepkg.ExecuteCleanupTool(params)
}

// HandleGetSessionDirectory implements get_session_directory.
func HandleGetSessionDirectory(ctx context.Context, _ dispatch.Dispatcher, params map[string]interface{}) (string, error) {
	result, err := mcquery.HandleGetSessionDirectory(ctx, params)
	if err != nil {
		return "", err
	}
	jsonData, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("failed to marshal result: %w", err)
	}
	return string(jsonData), nil
}

// HandleInspectSessionFiles implements inspect_session_files.
func HandleInspectSessionFiles(ctx context.Context, _ dispatch.Dispatcher, params map[string]interface{}) (string, error) {
	result, err := mcquery.HandleInspectSessionFiles(ctx, params)
	if err != nil {
		return "", err
	}
	jsonData, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("failed to marshal result: %w", err)
	}
	return string(jsonData), nil
}

// HandleExecuteStage2Query implements execute_stage2_query.
func HandleExecuteStage2Query(ctx context.Context, _ dispatch.Dispatcher, params map[string]interface{}) (string, error) {
	result, err := mcquery.HandleExecuteStage2Query(ctx, params)
	if err != nil {
		return "", err
	}
	jsonData, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("failed to marshal result: %w", err)
	}
	return string(jsonData), nil
}

// HandleGetSessionMetadata implements get_session_metadata.
func HandleGetSessionMetadata(ctx context.Context, _ dispatch.Dispatcher, params map[string]interface{}) (string, error) {
	result, err := mcquery.HandleGetSessionMetadata(ctx, params)
	if err != nil {
		return "", err
	}
	jsonData, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("failed to marshal result: %w", err)
	}
	return string(jsonData), nil
}
