package stats

import (
	"fmt"

	"github.com/yaleh/meta-cc/internal/analyzer"
	"github.com/yaleh/meta-cc/internal/filter"
	"github.com/yaleh/meta-cc/internal/query/resources"
	"github.com/yaleh/meta-cc/internal/stats"
	"github.com/yaleh/meta-cc/internal/types"
)

// BuildSessionStats returns aggregated session statistics using analyzer package.
func BuildSessionStats(entries []types.SessionEntry, toolCalls []types.ToolCall) analyzer.SessionStats {
	return analyzer.CalculateStats(entries, toolCalls)
}

// AnalyzeTimeSeries applies optional expression filtering and returns time series points.
func AnalyzeTimeSeries(toolCalls []types.ToolCall, metric, interval, filterExpr string) ([]stats.TimeSeriesPoint, error) {
	filtered := toolCalls

	if filterExpr != "" {
		expr, err := filter.ParseExpression(filterExpr)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", resources.ErrFilterInvalid, err)
		}

		var evalCalls []types.ToolCall
		for _, tc := range toolCalls {
			record := map[string]interface{}{
				"tool":   tc.ToolName,
				"status": tc.Status,
				"uuid":   tc.UUID,
				"error":  tc.Error,
			}

			match, evalErr := expr.Evaluate(record)
			if evalErr != nil {
				return nil, fmt.Errorf("%w: %v", resources.ErrFilterInvalid, evalErr)
			}

			if match {
				evalCalls = append(evalCalls, tc)
			}
		}

		filtered = evalCalls
	}

	cfg := stats.TimeSeriesConfig{Metric: metric, Interval: interval}
	return stats.AnalyzeTimeSeries(filtered, cfg)
}
