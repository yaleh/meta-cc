// Package analysis provides a service facade that encapsulates the full
// pipeline of: locate session files → parse → run analyzer functions.
// cmd/mcp-server uses this package instead of importing internal/parser
// and internal/analyzer directly.
//
// The pipeline is split one file per concern so no single file is a god
// object: loader.go owns provider/session loading, and each analysis family
// (bugs, aggregates, timeline, tech debt, sequences) has its own handler
// file. This file holds only the facade: the injected analyzers, the Service
// constructor, and the result-marshaling helper. MCP argument coercion is
// shared with the other MCP layers through the leaf package internal/params,
// which sits outside the MCP transport subtree (notably params.GetIntParam
// preserves the absent-vs-explicit-zero distinction).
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
