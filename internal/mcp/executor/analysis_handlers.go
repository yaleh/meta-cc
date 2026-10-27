package executor

import (
	"context"

	"github.com/yaleh/meta-cc/internal/mcp/executor/analysistools"
)

// analysis_handlers.go keeps the executor's SpecialToolHandler registrations
// for the analysis family; the implementations live in analysistools.

func init() {
	registerHandler("analyze_bugs", func(ctx context.Context, e *ToolExecutor, params map[string]interface{}) (string, error) {
		return analysistools.HandleAnalyzeBugs(ctx, e, params)
	})
	registerHandler("analyze_errors", func(ctx context.Context, e *ToolExecutor, params map[string]interface{}) (string, error) {
		return analysistools.HandleAnalyzeErrors(ctx, e, params)
	})
	registerHandler("quality_scan", func(ctx context.Context, e *ToolExecutor, params map[string]interface{}) (string, error) {
		return analysistools.HandleQualityScan(ctx, e, params)
	})
	registerHandler("get_work_patterns", func(ctx context.Context, e *ToolExecutor, params map[string]interface{}) (string, error) {
		return analysistools.HandleGetWorkPatterns(ctx, e, params)
	})
	registerHandler("get_timeline", func(ctx context.Context, e *ToolExecutor, params map[string]interface{}) (string, error) {
		return analysistools.HandleGetTimeline(ctx, e, params)
	})
	registerHandler("get_tech_debt", func(ctx context.Context, e *ToolExecutor, params map[string]interface{}) (string, error) {
		return analysistools.HandleGetTechDebt(ctx, e, params)
	})
}

// validateTimeWindow is the fail-fast guard shared by the six analysis
// handlers (DIR-095); kept here for this package's tests.
func validateTimeWindow(params map[string]interface{}) error {
	return analysistools.ValidateTimeWindow(params)
}
