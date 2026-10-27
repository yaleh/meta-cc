package dispatch

import (
	"time"

	mcerrors "github.com/yaleh/meta-cc/internal/errors"
	"github.com/yaleh/meta-cc/internal/mcp/metrics"
	obspkg "github.com/yaleh/meta-cc/internal/mcp/observability"
)

// ErrUnknownTool is the sentinel the executor wraps for an unknown tool name.
var ErrUnknownTool = mcerrors.ErrUnknownTool

// ClassifyError classifies a tool error for metrics/observability.
func ClassifyError(err error) string {
	return obspkg.ClassifyError(err)
}

// RecordToolSuccess records a successful tool execution.
func RecordToolSuccess(toolName, scope string, start time.Time) {
	elapsed := time.Since(start)
	metrics.RecordToolCall(toolName, scope, "success")
	metrics.RecordToolExecutionDuration(toolName, scope, elapsed)
}

// RecordToolFailure records a failed tool execution.
func RecordToolFailure(toolName, scope string, start time.Time, errorType string) {
	elapsed := time.Since(start)
	metrics.RecordToolCall(toolName, scope, "error")
	metrics.RecordToolExecutionDuration(toolName, scope, elapsed)
	metrics.RecordError(toolName, errorType, metrics.GetErrorSeverity(errorType))
}
