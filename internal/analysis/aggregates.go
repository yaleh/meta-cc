package analysis

import (
	"fmt"

	"github.com/yaleh/meta-cc/internal/analyzer"
	"github.com/yaleh/meta-cc/internal/mcp/params"
	"github.com/yaleh/meta-cc/internal/types"
)

// AnalyzeErrors implements the analyze_errors MCP tool.
// When stats_only is set, short-circuits to an aggregate-only per-tool/
// per-type count summary (analyzer.AnalyzeErrorsStats) with no examples
// text, mirroring GetTimeline's own stats_only short-circuit (DIR-042).
func (s *Service) AnalyzeErrors(args map[string]interface{}) (string, error) {
	entries, toolCalls, warnings, err := s.loader.Load(args)
	if err != nil {
		return "", fmt.Errorf("failed to load session data: %w", err)
	}
	entries, toolCalls, err = applyTimeWindow(entries, toolCalls, args)
	if err != nil {
		return "", err
	}
	if params.GetBoolParam(args, "stats_only", false) {
		stats, err := analyzer.AnalyzeErrorsStats(entries, toolCalls)
		if err != nil {
			return "", fmt.Errorf("failed to analyze errors: %w", err)
		}
		stats.Warnings = warnings
		return marshalResult(stats)
	}
	result, err := s.analyzers.ErrorAnalyzer.AnalyzeErrors(entries, toolCalls, params.GetIntParam(args, "limit", 0))
	if err != nil {
		return "", fmt.Errorf("failed to analyze errors: %w", err)
	}
	result.Warnings = warnings
	return marshalResult(result)
}

// runAggregate collapses the pipeline shared by the aggregate-only tools:
// load session data → clip to the requested time window → dispatch to either
// the stats_only aggregation or the full analyzer → attach load warnings →
// marshal the result. T is the tool's result type; each tool's Stats type
// aliases its full result type, so statsOnly and full agree on T.
func runAggregate[T any](
	s *Service,
	args map[string]interface{},
	statsOnly func([]types.SessionEntry, []types.ToolCall) (T, error),
	full func([]types.SessionEntry, []types.ToolCall) (T, error),
	setWarnings func(T, []string),
	label string,
) (string, error) {
	entries, toolCalls, warnings, err := s.loader.Load(args)
	if err != nil {
		return "", fmt.Errorf("failed to load session data: %w", err)
	}
	entries, toolCalls, err = applyTimeWindow(entries, toolCalls, args)
	if err != nil {
		return "", err
	}
	var result T
	if params.GetBoolParam(args, "stats_only", false) {
		result, err = statsOnly(entries, toolCalls)
	} else {
		result, err = full(entries, toolCalls)
	}
	if err != nil {
		return "", fmt.Errorf("%s failed: %w", label, err)
	}
	setWarnings(result, warnings)
	return marshalResult(result)
}

// setQualityScanWarnings and setWorkPatternsWarnings attach load warnings to
// their tool's aggregate result. The two result structs are distinct types, so
// the field assignment cannot be shared.
func setQualityScanWarnings(result *analyzer.QualityScanResult, warnings []string) {
	result.Warnings = warnings
}

func setWorkPatternsWarnings(result *analyzer.WorkPatternsResult, warnings []string) {
	result.Warnings = warnings
}

// QualityScan implements the quality_scan MCP tool.
// QualityScan's result is already aggregate-only (four scored dimensions,
// no per-item example text); the stats_only short-circuit
// (analyzer.QualityScanStatsOnly) exists so this method still honors the
// documented stats_only contract explicitly rather than silently ignoring it
// (DIR-042).
func (s *Service) QualityScan(args map[string]interface{}) (string, error) {
	return runAggregate(s, args, analyzer.QualityScanStatsOnly,
		s.analyzers.QualityScanner.QualityScan, setQualityScanWarnings, "quality scan")
}

// GetWorkPatterns implements the get_work_patterns MCP tool.
// GetWorkPatterns's result is already aggregate-only (tool counts, a fixed
// 24-slot hourly histogram, and two scalar counters, no per-item example
// text); the stats_only short-circuit (analyzer.GetWorkPatternsStatsOnly)
// exists so this method still honors the documented stats_only contract
// explicitly rather than silently ignoring it (DIR-042).
func (s *Service) GetWorkPatterns(args map[string]interface{}) (string, error) {
	return runAggregate(s, args, analyzer.GetWorkPatternsStatsOnly,
		s.analyzers.WorkPatterns.GetWorkPatterns, setWorkPatternsWarnings, "get work patterns")
}
