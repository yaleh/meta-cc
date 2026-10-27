package executor

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/yaleh/meta-cc/internal/analysis"
	"github.com/yaleh/meta-cc/internal/config"
	"github.com/yaleh/meta-cc/internal/mcp/executor/dispatch"
)

// ToolExecutor executes MCP tools for session history analysis.
type ToolExecutor struct {
	AnalysisSvc analysis.AnalysisService
}

// NewToolExecutor creates a new ToolExecutor.
func NewToolExecutor() *ToolExecutor {
	return &ToolExecutor{
		AnalysisSvc: dispatch.NewDefaultAnalysisService(),
	}
}

// NewToolPipelineConfig creates a PipelineConfig from args map.
func NewToolPipelineConfig(toolName string, args map[string]interface{}) dispatch.PipelineConfig {
	return dispatch.NewToolPipelineConfig(toolName, args)
}

// DetermineScope returns the scope for a tool call.
func DetermineScope(toolName string, args map[string]interface{}) string {
	return dispatch.DetermineScope(toolName, args)
}

// RecordToolSuccess records a successful tool execution.
func RecordToolSuccess(toolName, scope string, start time.Time) {
	dispatch.RecordToolSuccess(toolName, scope, start)
}

// RecordToolFailure records a failed tool execution.
func RecordToolFailure(toolName, scope string, start time.Time, errorType string) {
	dispatch.RecordToolFailure(toolName, scope, start, errorType)
}

// ExecuteSpecialTool handles special tools that don't go through the standard pipeline.
func (e *ToolExecutor) ExecuteSpecialTool(cfg *config.Config, toolName, scope string, args map[string]interface{}, start time.Time) (string, bool, error) {
	handler, ok := specialToolRegistry[toolName]
	if !ok {
		return "", false, nil
	}
	output, err := handler(context.Background(), e, args)
	if err != nil {
		errorType := dispatch.ClassifyError(err)
		dispatch.RecordToolFailure(toolName, scope, start, errorType)
		return "", true, err
	}
	dispatch.RecordToolSuccess(toolName, scope, start)
	return output, true, nil
}

// ExecuteToolQuery runs a convenience (query) tool and returns the raw QueryResult.
// Intended for testing and callers that need structured data before serialization.
func (e *ToolExecutor) ExecuteToolQuery(toolName, scope string, args map[string]interface{}) (dispatch.QueryResult, error) {
	handler, ok := queryHandlerRegistry[toolName]
	if !ok {
		return dispatch.QueryResult{}, fmt.Errorf("unknown tool: %s", toolName)
	}
	return handler(e, scope, args)
}

// ExecuteTool executes a meta-cc command and returns the formatted output.
func (e *ToolExecutor) ExecuteTool(cfg *config.Config, toolName string, args map[string]interface{}) (string, error) {
	scope := dispatch.DetermineScope(toolName, args)
	start := time.Now()

	if err := dispatch.ValidateToolArgs(toolName, args); err != nil {
		dispatch.RecordToolFailure(toolName, scope, start, "validation_error")
		if strings.Contains(err.Error(), "unknown tool") {
			return "", fmt.Errorf("unknown tool %s in executor: %w", toolName, dispatch.ErrUnknownTool)
		}
		return "", err
	}

	if scope != "project" && scope != "session" {
		dispatch.RecordToolFailure(toolName, scope, start, "validation_error")
		return "", fmt.Errorf("invalid scope %q: must be \"project\" or \"session\"", scope)
	}

	if output, handled, err := e.ExecuteSpecialTool(cfg, toolName, scope, args, start); handled {
		return output, err
	}

	handler, ok := queryHandlerRegistry[toolName]
	if !ok {
		dispatch.RecordToolFailure(toolName, scope, start, "validation_error")
		return "", fmt.Errorf("unknown tool %s in executor: %w", toolName, dispatch.ErrUnknownTool)
	}

	queryResult, err := handler(e, scope, args)
	if err != nil {
		errorType := dispatch.ClassifyError(err)
		slog.Error("tool execution failed",
			"tool_name", toolName,
			"error", err.Error(),
			"error_type", errorType,
		)
		dispatch.RecordToolFailure(toolName, scope, start, errorType)
		return "", err
	}

	pipelineConfig := dispatch.NewToolPipelineConfig(toolName, args)
	output, err := dispatch.BuildResponse(cfg, queryResult, args, toolName, pipelineConfig)
	if err != nil {
		return "", err
	}

	slog.Debug("tool execution pipeline completed successfully",
		"tool_name", toolName,
		"output_length", len(output),
	)

	dispatch.RecordToolSuccess(toolName, scope, start)
	return output, nil
}

// AnalysisService implements dispatch.Dispatcher: the analysis tool family
// reads the executor's analysis service through this method.
func (e *ToolExecutor) AnalysisService() analysis.AnalysisService {
	return e.AnalysisSvc
}
