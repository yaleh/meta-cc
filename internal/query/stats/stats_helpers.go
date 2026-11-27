package stats

import (
	"github.com/yaleh/meta-cc/internal/analyzer"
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
	filtered, err := resources.FilterToolCalls(toolCalls, filterExpr)
	if err != nil {
		return nil, err
	}

	cfg := stats.TimeSeriesConfig{Metric: metric, Interval: interval}
	return stats.AnalyzeTimeSeries(filtered, cfg)
}
