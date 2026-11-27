package bugs

import (
	"sort"

	"github.com/yaleh/meta-cc/internal/analyzer/errs"
	"github.com/yaleh/meta-cc/internal/analyzer/provenance"
	"github.com/yaleh/meta-cc/internal/types"
)

// BugPattern represents a recurring error+fix pattern
type BugPattern struct {
	ErrorSignature string   `json:"error_signature"` // from errs.CalculateErrorSignature()
	FixCount       int      `json:"fix_count"`
	Recurrences    int      `json:"recurrences"`
	UnfixedErrors  int      `json:"unfixed_errors"`
	Examples       []string `json:"examples"`
}

// BugAnalysisResult holds the result of bug pattern analysis. Provenance follows
// ADR-007: error and success calls are observed, but treating a same-tool
// success within three positions as the error's fix is a causal heuristic.
type BugAnalysisResult struct {
	Patterns        []BugPattern          `json:"patterns"`
	TotalPairs      int                   `json:"total_pairs"`
	TotalErrors     int                   `json:"total_errors"`
	UnfixedErrors   int                   `json:"unfixed_errors"`
	DataSource      provenance.DataSource `json:"data_source"`
	EstimatedFields []string              `json:"estimated_fields,omitempty"`
	// Warnings names any session files skipped during load (DIR-018).
	Warnings []string `json:"warnings,omitempty"`
}

// bugPatternData is the per-error-signature accumulator shared by both the
// full and the stats-only bug analyses. Examples stays empty in stats mode.
type bugPatternData struct {
	fixCount    int
	recurrences int
	examples    []string
}

// bugScanResult is the common output of scanBugFixPairs. Both AnalyzeBugs and
// AnalyzeBugsStats project their own result shape from it, so the
// error→success fix-pair algorithm lives in exactly one place.
type bugScanResult struct {
	patterns    map[string]*bugPatternData
	totalPairs  int
	totalErrors int
}

// scanBugFixPairs walks toolCalls once, groups errors by their signature, and
// pairs each error with the first unconsumed same-tool success within the next
// three positions. collectExample, when non-nil, is invoked once per error
// occurrence with the pattern just accumulated (the caller decides whether to
// retain the text); a nil collector runs the scan without ever copying error
// strings into the accumulator.
func scanBugFixPairs(toolCalls []types.ToolCall, collectExample func(pd *bugPatternData, errText string)) *bugScanResult {
	result := &bugScanResult{patterns: make(map[string]*bugPatternData)}
	consumed := make(map[int]bool) // success positions already claimed as fixes

	for i := 0; i < len(toolCalls); i++ {
		tc := toolCalls[i]
		if tc.Status != "error" {
			continue
		}

		result.totalErrors++
		sig := errs.CalculateErrorSignature(tc.ToolName, tc.Error)
		pd, ok := result.patterns[sig]
		if !ok {
			pd = &bugPatternData{}
			result.patterns[sig] = pd
		}
		pd.recurrences++
		if collectExample != nil {
			collectExample(pd, tc.Error)
		}

		// Look ahead up to 3 positions for a matching unconsumed success
		for j := i + 1; j <= i+3 && j < len(toolCalls); j++ {
			candidate := toolCalls[j]
			if candidate.ToolName == tc.ToolName && candidate.Status == "success" && !consumed[j] {
				consumed[j] = true
				pd.fixCount++
				result.totalPairs++
				break
			}
		}
	}

	return result
}

// AnalyzeBugs scans toolCalls for error→success fix pairs, groups them by
// error signature, and returns results sorted by recurrence descending.
// limit controls the max number of example strings stored per pattern (0 = unlimited).
func AnalyzeBugs(entries []types.SessionEntry, toolCalls []types.ToolCall, limit int) (*BugAnalysisResult, error) {
	scan := scanBugFixPairs(toolCalls, func(pd *bugPatternData, errText string) {
		if limit <= 0 || len(pd.examples) < limit {
			pd.examples = append(pd.examples, errText)
		}
	})

	// Build result slice
	patterns := make([]BugPattern, 0, len(scan.patterns))
	for sig, pd := range scan.patterns {
		patterns = append(patterns, BugPattern{
			ErrorSignature: sig,
			FixCount:       pd.fixCount,
			Recurrences:    pd.recurrences,
			UnfixedErrors:  pd.recurrences - pd.fixCount,
			Examples:       pd.examples,
		})
	}

	// Sort by Recurrences descending
	sort.Slice(patterns, func(i, j int) bool {
		return patterns[i].Recurrences > patterns[j].Recurrences
	})

	return &BugAnalysisResult{
		Patterns:        patterns,
		TotalPairs:      scan.totalPairs,
		TotalErrors:     scan.totalErrors,
		UnfixedErrors:   scan.totalErrors - scan.totalPairs,
		DataSource:      provenance.DataSourceMeasured,
		EstimatedFields: []string{"patterns", "total_pairs", "unfixed_errors"},
	}, nil
}

// BugPatternStat is a per-pattern count summary with no per-item example text.
type BugPatternStat struct {
	ErrorSignature string `json:"error_signature"`
	FixCount       int    `json:"fix_count"`
	Recurrences    int    `json:"recurrences"`
	UnfixedErrors  int    `json:"unfixed_errors"`
}

// BugAnalysisStats holds aggregate-only bug analysis output: pattern counts
// with no Examples text, mirroring GetTimelineStats's role for GetTimeline
// (DIR-042).
type BugAnalysisStats struct {
	TotalPairs      int                   `json:"total_pairs"`
	TotalErrors     int                   `json:"total_errors"`
	UnfixedErrors   int                   `json:"unfixed_errors"`
	TotalPatterns   int                   `json:"total_patterns"`
	Patterns        []BugPatternStat      `json:"patterns"`
	DataSource      provenance.DataSource `json:"data_source"`
	EstimatedFields []string              `json:"estimated_fields,omitempty"`
	// Warnings names any session files skipped during load (DIR-018).
	Warnings []string `json:"warnings,omitempty"`
}

// AnalyzeBugsStats computes the same error->success fix-pair analysis as
// AnalyzeBugs but never accumulates per-pattern example text, so the result
// stays small regardless of how many/how long the underlying error messages
// are.
func AnalyzeBugsStats(entries []types.SessionEntry, toolCalls []types.ToolCall) (*BugAnalysisStats, error) {
	// A nil example collector keeps the shared scan from retaining error text.
	scan := scanBugFixPairs(toolCalls, nil)

	patterns := make([]BugPatternStat, 0, len(scan.patterns))
	for sig, pd := range scan.patterns {
		patterns = append(patterns, BugPatternStat{
			ErrorSignature: sig,
			FixCount:       pd.fixCount,
			Recurrences:    pd.recurrences,
			UnfixedErrors:  pd.recurrences - pd.fixCount,
		})
	}
	sort.Slice(patterns, func(i, j int) bool {
		return patterns[i].Recurrences > patterns[j].Recurrences
	})

	return &BugAnalysisStats{
		TotalPairs:      scan.totalPairs,
		TotalErrors:     scan.totalErrors,
		UnfixedErrors:   scan.totalErrors - scan.totalPairs,
		TotalPatterns:   len(patterns),
		Patterns:        patterns,
		DataSource:      provenance.DataSourceMeasured,
		EstimatedFields: []string{"total_pairs", "total_patterns", "patterns", "unfixed_errors"},
	}, nil
}
