// Package analysis provides a service facade that encapsulates the full
// pipeline of: locate session files → parse → run analyzer functions.
// cmd/mcp-server uses this package instead of importing internal/parser
// and internal/analyzer directly.
//
// The pipeline is split one file per concern so no single file is a god
// object: loader.go owns provider/session loading, and each analysis family
// (bugs, aggregates, timeline, tech debt, sequences) has its own handler
// file. This file holds only the facade: the injected analyzers, the Service
// constructor, and the shared argument/marshaling helpers.
package analysis

import (
	"encoding/json"
	"fmt"

	"github.com/yaleh/meta-cc/internal/analyzer"
)

// Analyzers holds the injected analyzer interfaces used by Service.
// Zero-value fields are replaced with DefaultAnalyzer instances at construction time.
//
// Contract: the injected implementations serve full (non-stats_only) analysis
// calls only. When args carry stats_only:true, five of the seven Service
// methods (AnalyzeBugs, AnalyzeErrors, QualityScan, GetWorkPatterns,
// GetTimeline) short-circuit to package-level analyzer.*Stats* aggregations
// and never invoke the injected analyzer (DIR-042, enforced by
// service_stats_only_test.go). GetTechDebt differs deliberately: it always
// calls the injected TechDebt analyzer first (the full result is required for
// the optional source_dir merge) and stats-converts that result afterwards.
// QueryEditSequences has no stats_only parameter and always runs directly.
type Analyzers struct {
	BugAnalyzer    analyzer.BugAnalyzer
	ErrorAnalyzer  analyzer.ErrorAnalyzer
	QualityScanner analyzer.QualityScanner
	WorkPatterns   analyzer.WorkPatternsAnalyzer
	Timeline       analyzer.TimelineAnalyzer
	TechDebt       analyzer.TechDebtAnalyzer
}

// Service encapsulates the analysis pipeline for MCP tool handlers.
type Service struct {
	analyzers Analyzers
	// loader is the stateless provider/session loader shared by every tool.
	loader sessionLoader
}

// New creates a new Service backed by the default (real) analyzer implementations.
func New() *Service {
	return NewWithAnalyzers(Analyzers{})
}

// NewWithAnalyzers creates a new Service with the provided analyzer interfaces.
// Any nil field is replaced with the corresponding DefaultAnalyzer method.
// Note the stats_only contract documented on Analyzers: injected
// implementations are bypassed on stats_only calls (except GetTechDebt,
// which stats-converts the injected analyzer's result).
func NewWithAnalyzers(a Analyzers) *Service {
	d := &analyzer.DefaultAnalyzer{}
	if a.BugAnalyzer == nil {
		a.BugAnalyzer = d
	}
	if a.ErrorAnalyzer == nil {
		a.ErrorAnalyzer = d
	}
	if a.QualityScanner == nil {
		a.QualityScanner = d
	}
	if a.WorkPatterns == nil {
		a.WorkPatterns = d
	}
	if a.Timeline == nil {
		a.Timeline = d
	}
	if a.TechDebt == nil {
		a.TechDebt = d
	}
	return &Service{analyzers: a}
}

func stringArg(args map[string]interface{}, key string) string {
	if v, ok := args[key].(string); ok {
		return v
	}
	return ""
}

func intArg(args map[string]interface{}, key string) int {
	if v, ok := args[key].(float64); ok {
		return int(v)
	}
	return 0
}

// intArgDefault returns args[key] when the caller supplied it as a number, and
// def otherwise. Unlike intArg it can tell "absent" from an explicit 0, which
// is what max_patterns/limit need: 0 is their documented "unlimited" sentinel,
// so it must never be silently reinterpreted as "use the default".
func intArgDefault(args map[string]interface{}, key string, def int) int {
	if v, ok := args[key]; ok && v != nil {
		if f, ok := v.(float64); ok {
			return int(f)
		}
	}
	return def
}

func boolArg(args map[string]interface{}, key string) bool {
	if v, ok := args[key].(bool); ok {
		return v
	}
	return false
}

func marshalResult(v interface{}) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("failed to marshal result: %w", err)
	}
	return string(data), nil
}

// AnalysisService is the interface implemented by *Service.
// It allows cmd/mcp-server to use a mock in tests.
type AnalysisService interface {
	AnalyzeBugs(args map[string]interface{}) (string, error)
	AnalyzeErrors(args map[string]interface{}) (string, error)
	QualityScan(args map[string]interface{}) (string, error)
	GetWorkPatterns(args map[string]interface{}) (string, error)
	GetTimeline(args map[string]interface{}) (string, error)
	GetTechDebt(args map[string]interface{}) (string, error)
	QueryEditSequences(args map[string]interface{}) (string, error)
	QueryToolSequences(args map[string]interface{}) (string, error)
}
