package analyzer

import (
	"github.com/yaleh/meta-cc/internal/analyzer/bugs"
	"github.com/yaleh/meta-cc/internal/analyzer/errs"
	"github.com/yaleh/meta-cc/internal/analyzer/quality"
	"github.com/yaleh/meta-cc/internal/analyzer/techdebt"
	"github.com/yaleh/meta-cc/internal/analyzer/timeline"
	"github.com/yaleh/meta-cc/internal/analyzer/workpatterns"
	"github.com/yaleh/meta-cc/internal/types"
)

// BugAnalyzer analyzes session entries for bugs.
type BugAnalyzer interface {
	AnalyzeBugs(entries []types.SessionEntry, toolCalls []types.ToolCall, limit int) (*BugAnalysisResult, error)
}

// ErrorAnalyzer analyzes session entries for errors.
type ErrorAnalyzer interface {
	AnalyzeErrors(entries []types.SessionEntry, toolCalls []types.ToolCall, limit int) (*ErrorAnalysisResult, error)
}

// QualityScanner performs quality scan on session entries.
type QualityScanner interface {
	QualityScan(entries []types.SessionEntry, toolCalls []types.ToolCall) (*QualityScanResult, error)
}

// WorkPatternsAnalyzer analyzes work patterns from session entries.
type WorkPatternsAnalyzer interface {
	GetWorkPatterns(entries []types.SessionEntry, toolCalls []types.ToolCall) (*WorkPatternsResult, error)
}

// TimelineAnalyzer builds a timeline from session entries.
type TimelineAnalyzer interface {
	GetTimeline(entries []types.SessionEntry, limit int) (*TimelineResult, error)
}

// TechDebtAnalyzer analyzes technical debt in session entries.
type TechDebtAnalyzer interface {
	GetTechDebt(entries []types.SessionEntry, toolCalls []types.ToolCall) (*TechDebtResult, error)
	ScanSourceDir(sourceDir string) (*TechDebtResult, error)
}

// DefaultAnalyzer implements all analyzer interfaces by delegating to the
// domain subpackages.
type DefaultAnalyzer struct{}

// Compile-time assertions that DefaultAnalyzer implements all interfaces.
var _ BugAnalyzer = (*DefaultAnalyzer)(nil)
var _ ErrorAnalyzer = (*DefaultAnalyzer)(nil)
var _ QualityScanner = (*DefaultAnalyzer)(nil)
var _ WorkPatternsAnalyzer = (*DefaultAnalyzer)(nil)
var _ TimelineAnalyzer = (*DefaultAnalyzer)(nil)
var _ TechDebtAnalyzer = (*DefaultAnalyzer)(nil)

// AnalyzeBugs delegates to the bugs subpackage.
func (d *DefaultAnalyzer) AnalyzeBugs(entries []types.SessionEntry, toolCalls []types.ToolCall, limit int) (*BugAnalysisResult, error) {
	return bugs.AnalyzeBugs(entries, toolCalls, limit)
}

// AnalyzeErrors delegates to the errs subpackage.
func (d *DefaultAnalyzer) AnalyzeErrors(entries []types.SessionEntry, toolCalls []types.ToolCall, limit int) (*ErrorAnalysisResult, error) {
	return errs.AnalyzeErrors(entries, toolCalls, limit)
}

// QualityScan delegates to the quality subpackage.
func (d *DefaultAnalyzer) QualityScan(entries []types.SessionEntry, toolCalls []types.ToolCall) (*QualityScanResult, error) {
	return quality.QualityScan(entries, toolCalls)
}

// GetWorkPatterns delegates to the workpatterns subpackage.
func (d *DefaultAnalyzer) GetWorkPatterns(entries []types.SessionEntry, toolCalls []types.ToolCall) (*WorkPatternsResult, error) {
	return workpatterns.GetWorkPatterns(entries, toolCalls)
}

// GetTimeline delegates to the timeline subpackage.
func (d *DefaultAnalyzer) GetTimeline(entries []types.SessionEntry, limit int) (*TimelineResult, error) {
	return timeline.GetTimeline(entries, limit)
}

// GetTechDebt delegates to the techdebt subpackage.
func (d *DefaultAnalyzer) GetTechDebt(entries []types.SessionEntry, toolCalls []types.ToolCall) (*TechDebtResult, error) {
	return techdebt.GetTechDebt(entries, toolCalls)
}

// ScanSourceDir delegates to the techdebt subpackage.
func (d *DefaultAnalyzer) ScanSourceDir(sourceDir string) (*TechDebtResult, error) {
	return techdebt.ScanSourceDir(sourceDir)
}
