package executor

import (
	"context"

	"github.com/yaleh/meta-cc/internal/mcp/executor/sessiontools"
)

// query_handlers.go keeps the executor's SpecialToolHandler registrations for
// the session-directory / two-stage-query family; the implementations live in
// sessiontools.

func init() {
	registerHandler("cleanup_temp_files", func(ctx context.Context, e *ToolExecutor, params map[string]interface{}) (string, error) {
		return sessiontools.HandleCleanupTempFiles(ctx, e, params)
	})
	registerHandler("get_session_directory", func(ctx context.Context, e *ToolExecutor, params map[string]interface{}) (string, error) {
		return sessiontools.HandleGetSessionDirectory(ctx, e, params)
	})
	registerHandler("inspect_session_files", func(ctx context.Context, e *ToolExecutor, params map[string]interface{}) (string, error) {
		return sessiontools.HandleInspectSessionFiles(ctx, e, params)
	})
	registerHandler("execute_stage2_query", func(ctx context.Context, e *ToolExecutor, params map[string]interface{}) (string, error) {
		return sessiontools.HandleExecuteStage2Query(ctx, e, params)
	})
	registerHandler("get_session_metadata", func(ctx context.Context, e *ToolExecutor, params map[string]interface{}) (string, error) {
		return sessiontools.HandleGetSessionMetadata(ctx, e, params)
	})
}
