package errs

import (
	"sort"
	"time"

	"github.com/yaleh/meta-cc/internal/analyzer/provenance"
	"github.com/yaleh/meta-cc/internal/types"
)

// ToolErrorGroup groups errors by tool name
type ToolErrorGroup struct {
	ToolName string   `json:"tool_name"`
	Count    int      `json:"count"`
	Examples []string `json:"examples"`
}

// ErrorTypeGroup groups errors by human-readable label.
// Signature is retained as a secondary key for backward compatibility.
type ErrorTypeGroup struct {
	Signature string   `json:"signature"`
	Label     string   `json:"label"`
	Count     int      `json:"count"`
	Examples  []string `json:"examples"`
}

// ErrorAnalysisResult holds the full error analysis output. Provenance follows
// ADR-007: counts and examples are observed, while ByType uses normalized
// signatures and human-readable classification heuristics.
type ErrorAnalysisResult struct {
	TimeRange       types.TimeRange       `json:"time_range"`
	TotalErrors     int                   `json:"total_errors"`
	ByTool          []ToolErrorGroup      `json:"by_tool"`
	ByType          []ErrorTypeGroup      `json:"by_type"`
	DataSource      provenance.DataSource `json:"data_source"`
	EstimatedFields []string              `json:"estimated_fields,omitempty"`
	// Warnings names any session files skipped during load (DIR-018).
	Warnings []string `json:"warnings,omitempty"`
}

// entryTimeRange computes the RFC3339 start/end of the entries' timestamps.
// Both the millisecond-precision layout used in session files and standard
// RFC3339 are accepted; unparseable timestamps are skipped. A zero-value
// TimeRange is returned when no entry has a parseable timestamp.
func entryTimeRange(entries []types.SessionEntry) types.TimeRange {
	var minTime, maxTime time.Time
	for _, e := range entries {
		t, err := time.Parse("2006-01-02T15:04:05.000Z", e.Timestamp)
		if err != nil {
			// Try standard RFC3339
			t, err = time.Parse(time.RFC3339, e.Timestamp)
			if err != nil {
				continue
			}
		}
		if minTime.IsZero() || t.Before(minTime) {
			minTime = t
		}
		if maxTime.IsZero() || t.After(maxTime) {
			maxTime = t
		}
	}
	var tr types.TimeRange
	if !minTime.IsZero() {
		tr.Start = minTime.Format(time.RFC3339)
		tr.End = maxTime.Format(time.RFC3339)
	}
	return tr
}

// errorGroupScan is the shared one-pass aggregation behind AnalyzeErrors and
// AnalyzeErrorsStats: error records are counted per tool and classified into
// human-readable type groups, with each group's signature taken from the first
// record that created it.
type errorGroupScan struct {
	TotalErrors int
	ToolCounts  map[string]int
	TypeGroups  map[string]*ErrorTypeCount
}

// scanErrors walks toolCalls once, keeping only error records, and groups them
// by tool and by error type. onError, when non-nil, is invoked for every kept
// record so callers can accumulate their own per-group example text without a
// second pass; the classification (label/signature) is computed here exactly
// once.
func scanErrors(toolCalls []types.ToolCall, onError func(tc types.ToolCall, label string)) errorGroupScan {
	scan := errorGroupScan{
		ToolCounts: make(map[string]int),
		TypeGroups: make(map[string]*ErrorTypeCount),
	}
	for _, tc := range toolCalls {
		if tc.Status != "error" && tc.Error == "" {
			continue
		}
		scan.TotalErrors++
		scan.ToolCounts[tc.ToolName]++

		label := ClassifyErrorType(tc.ToolName, tc.Error)
		sig := CalculateErrorSignature(tc.ToolName, tc.Error)
		eg, ok := scan.TypeGroups[label]
		if !ok {
			eg = &ErrorTypeCount{Label: label, Signature: sig}
			scan.TypeGroups[label] = eg
		}
		eg.Count++

		if onError != nil {
			onError(tc, label)
		}
	}
	return scan
}

// AnalyzeErrors analyzes tool call errors and groups them by tool and error type.
// limit controls the maximum number of example messages per group (0 = no limit).
func AnalyzeErrors(entries []types.SessionEntry, toolCalls []types.ToolCall, limit int) (*ErrorAnalysisResult, error) {
	result := &ErrorAnalysisResult{
		DataSource:      provenance.DataSourceMeasured,
		EstimatedFields: []string{"by_type"},
	}

	result.TimeRange = entryTimeRange(entries)

	// Filter and classify each error once, then attach bounded example text.
	toolExamples := make(map[string][]string)
	typeExamples := make(map[string][]string)
	scan := scanErrors(toolCalls, func(tc types.ToolCall, label string) {
		if limit <= 0 || len(toolExamples[tc.ToolName]) < limit {
			toolExamples[tc.ToolName] = append(toolExamples[tc.ToolName], tc.Error)
		}
		if limit <= 0 || len(typeExamples[label]) < limit {
			typeExamples[label] = append(typeExamples[label], tc.Error)
		}
	})
	result.TotalErrors = scan.TotalErrors

	// Convert the scan's aggregates to sorted slices.
	for name, count := range scan.ToolCounts {
		result.ByTool = append(result.ByTool, ToolErrorGroup{
			ToolName: name,
			Count:    count,
			Examples: toolExamples[name],
		})
	}
	sort.Slice(result.ByTool, func(i, j int) bool {
		if result.ByTool[i].Count == result.ByTool[j].Count {
			return result.ByTool[i].ToolName < result.ByTool[j].ToolName
		}
		return result.ByTool[i].Count > result.ByTool[j].Count
	})

	for _, eg := range scan.TypeGroups {
		result.ByType = append(result.ByType, ErrorTypeGroup{
			Signature: eg.Signature,
			Label:     eg.Label,
			Count:     eg.Count,
			Examples:  typeExamples[eg.Label],
		})
	}
	sort.Slice(result.ByType, func(i, j int) bool {
		if result.ByType[i].Count == result.ByType[j].Count {
			return result.ByType[i].Label < result.ByType[j].Label
		}
		return result.ByType[i].Count > result.ByType[j].Count
	})

	return result, nil
}

// ToolErrorCount is a per-tool error count with no per-item example text.
type ToolErrorCount struct {
	ToolName string `json:"tool_name"`
	Count    int    `json:"count"`
}

// ErrorTypeCount is a per-type error count with no per-item example text.
type ErrorTypeCount struct {
	Signature string `json:"signature"`
	Label     string `json:"label"`
	Count     int    `json:"count"`
}

// ErrorAnalysisStats holds aggregate-only error analysis output: total error
// count plus per-tool/per-type counts, omitting the by_tool[].examples and
// by_type[].examples full-text arrays that make AnalyzeErrors's own output
// unbounded (DIR-042).
type ErrorAnalysisStats struct {
	TimeRange       types.TimeRange       `json:"time_range"`
	TotalErrors     int                   `json:"total_errors"`
	ByTool          []ToolErrorCount      `json:"by_tool"`
	ByType          []ErrorTypeCount      `json:"by_type"`
	DataSource      provenance.DataSource `json:"data_source"`
	EstimatedFields []string              `json:"estimated_fields,omitempty"`
	// Warnings names any session files skipped during load (DIR-018).
	Warnings []string `json:"warnings,omitempty"`
}

// AnalyzeErrorsStats computes the same tool/type error groupings as
// AnalyzeErrors but never accumulates per-group example text, so the result
// stays small regardless of how many/how long the underlying error messages
// are.
func AnalyzeErrorsStats(entries []types.SessionEntry, toolCalls []types.ToolCall) (*ErrorAnalysisStats, error) {
	result := &ErrorAnalysisStats{
		DataSource:      provenance.DataSourceMeasured,
		EstimatedFields: []string{"by_type"},
	}

	result.TimeRange = entryTimeRange(entries)

	scan := scanErrors(toolCalls, nil)
	result.TotalErrors = scan.TotalErrors

	for name, count := range scan.ToolCounts {
		result.ByTool = append(result.ByTool, ToolErrorCount{ToolName: name, Count: count})
	}
	sort.Slice(result.ByTool, func(i, j int) bool {
		if result.ByTool[i].Count == result.ByTool[j].Count {
			return result.ByTool[i].ToolName < result.ByTool[j].ToolName
		}
		return result.ByTool[i].Count > result.ByTool[j].Count
	})

	for _, eg := range scan.TypeGroups {
		result.ByType = append(result.ByType, *eg)
	}
	sort.Slice(result.ByType, func(i, j int) bool {
		if result.ByType[i].Count == result.ByType[j].Count {
			return result.ByType[i].Label < result.ByType[j].Label
		}
		return result.ByType[i].Count > result.ByType[j].Count
	})

	return result, nil
}
