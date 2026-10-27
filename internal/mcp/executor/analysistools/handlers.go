// Package analysistools owns the analysis tool family: the six analysis
// handlers plus query_edit_sequences. They are thin validated wrappers over
// the AnalysisService exposed by the dispatch seam.
package analysistools

import (
	"context"
	"fmt"

	mcerrors "github.com/yaleh/meta-cc/internal/errors"
	"github.com/yaleh/meta-cc/internal/mcp/executor/dispatch"
)

// ValidateTimeWindow is the fail-fast guard shared by the six analysis
// handlers (DIR-095). since/until are validated here, BEFORE the corpus is
// located and parsed, so an unparseable value fails immediately with
// mcerrors.ErrInvalidInput instead of first reading every session file in the
// project and only then failing.
//
// It reuses ParseTimeRangeFromArgs — the same RFC3339 parser already backing
// query_session_content and query_session_signals (DIR-021) — so the analysis
// tools accept exactly the vocabulary those tools accept, and the wrapped
// sentinel is what makes the rejection programmatically checkable rather than
// just an opaque string. internal/analysis re-checks the same bounds in
// applyTimeWindow, so the sentinel contract also holds for callers that reach
// *analysis.Service directly instead of through this executor.
func ValidateTimeWindow(params map[string]interface{}) error {
	if _, err := dispatch.ParseTimeRangeFromArgs(params); err != nil {
		return fmt.Errorf("%w: %w", mcerrors.ErrInvalidInput, err)
	}
	return nil
}

// HandleAnalyzeBugs implements analyze_bugs.
func HandleAnalyzeBugs(_ context.Context, e dispatch.Dispatcher, params map[string]interface{}) (string, error) {
	if err := ValidateTimeWindow(params); err != nil {
		return "", err
	}
	return e.AnalysisService().AnalyzeBugs(params)
}

// HandleAnalyzeErrors implements analyze_errors.
func HandleAnalyzeErrors(_ context.Context, e dispatch.Dispatcher, params map[string]interface{}) (string, error) {
	if err := ValidateTimeWindow(params); err != nil {
		return "", err
	}
	return e.AnalysisService().AnalyzeErrors(params)
}

// HandleQualityScan implements quality_scan.
func HandleQualityScan(_ context.Context, e dispatch.Dispatcher, params map[string]interface{}) (string, error) {
	if err := ValidateTimeWindow(params); err != nil {
		return "", err
	}
	return e.AnalysisService().QualityScan(params)
}

// HandleGetWorkPatterns implements get_work_patterns.
func HandleGetWorkPatterns(_ context.Context, e dispatch.Dispatcher, params map[string]interface{}) (string, error) {
	if err := ValidateTimeWindow(params); err != nil {
		return "", err
	}
	return e.AnalysisService().GetWorkPatterns(params)
}

// HandleGetTimeline implements get_timeline.
func HandleGetTimeline(_ context.Context, e dispatch.Dispatcher, params map[string]interface{}) (string, error) {
	if err := ValidateTimeWindow(params); err != nil {
		return "", err
	}
	return e.AnalysisService().GetTimeline(params)
}

// HandleGetTechDebt implements get_tech_debt.
func HandleGetTechDebt(_ context.Context, e dispatch.Dispatcher, params map[string]interface{}) (string, error) {
	if err := ValidateTimeWindow(params); err != nil {
		return "", err
	}
	return e.AnalysisService().GetTechDebt(params)
}

// HandleQueryEditSequences implements query_edit_sequences.
func HandleQueryEditSequences(_ context.Context, e dispatch.Dispatcher, params map[string]interface{}) (string, error) {
	// Validate required 'files' parameter
	var files []interface{}
	if raw, ok := params["files"]; ok {
		if arr, ok := raw.([]interface{}); ok {
			files = arr
		}
	}
	if len(files) == 0 {
		return "", fmt.Errorf("query_edit_sequences: 'files' parameter is required and must be a non-empty array of file paths")
	}

	return e.AnalysisService().QueryEditSequences(params)
}
