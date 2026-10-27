package analyzer

// This file is the facade for the analyzer domain subpackages. It re-exports
// the domain result types and delegates the package-level functions so the
// historical analyzer.* API keeps working. Business logic lives exclusively in
// internal/analyzer/<domain>.

import (
	"github.com/yaleh/meta-cc/internal/analyzer/bugs"
	"github.com/yaleh/meta-cc/internal/analyzer/editseq"
	"github.com/yaleh/meta-cc/internal/analyzer/errs"
	"github.com/yaleh/meta-cc/internal/analyzer/quality"
	"github.com/yaleh/meta-cc/internal/analyzer/session"
	"github.com/yaleh/meta-cc/internal/analyzer/techdebt"
	"github.com/yaleh/meta-cc/internal/analyzer/timeline"
	"github.com/yaleh/meta-cc/internal/analyzer/workpatterns"
	"github.com/yaleh/meta-cc/internal/types"
)

// ─── Bugs ────────────────────────────────────────────────────────────────────

type (
	// BugPattern is a recurring error+fix pattern.
	BugPattern = bugs.BugPattern
	// BugAnalysisResult is the output of AnalyzeBugs.
	BugAnalysisResult = bugs.BugAnalysisResult
	// BugPatternStat is the per-pattern aggregate in BugAnalysisStats.
	BugPatternStat = bugs.BugPatternStat
	// BugAnalysisStats is the aggregate-only view of bug analysis.
	BugAnalysisStats = bugs.BugAnalysisStats
)

// AnalyzeBugs analyzes session entries for bugs.
func AnalyzeBugs(entries []types.SessionEntry, toolCalls []types.ToolCall, limit int) (*BugAnalysisResult, error) {
	return bugs.AnalyzeBugs(entries, toolCalls, limit)
}

// AnalyzeBugsStats returns bugs analysis without per-pattern examples.
func AnalyzeBugsStats(entries []types.SessionEntry, toolCalls []types.ToolCall) (*BugAnalysisStats, error) {
	return bugs.AnalyzeBugsStats(entries, toolCalls)
}

// ─── Edit sequences ──────────────────────────────────────────────────────────

type (
	// EditContent is the optional content hint carried by an edit event.
	EditContent = editseq.EditContent
	// EditEvent is one observed file access event.
	EditEvent = editseq.EditEvent
	// CoAccessedDoc is a documentation file co-accessed with a source file.
	CoAccessedDoc = editseq.CoAccessedDoc
	// FileEditSequence is the per-file event sequence.
	FileEditSequence = editseq.FileEditSequence
	// EditSequenceSummary aggregates all file sequences.
	EditSequenceSummary = editseq.EditSequenceSummary
	// FileResolution is the outcome of resolving a queried path.
	FileResolution = editseq.FileResolution
	// EditSequencesResult is the output of BuildEditSequences.
	EditSequencesResult = editseq.EditSequencesResult
)

const (
	// ResolutionUnresolved means the queried path could not be read on this host.
	ResolutionUnresolved = editseq.ResolutionUnresolved
	// ResolutionNoEvents means the queried path was readable but had no events.
	ResolutionNoEvents = editseq.ResolutionNoEvents
	// ResolutionWithEvents means the queried path was readable and had events.
	ResolutionWithEvents = editseq.ResolutionWithEvents
)

// BuildEditSequences builds per-file edit sequences from session entries.
func BuildEditSequences(entries []types.SessionEntry, files []string, includeContent bool, limitPerFile int) EditSequencesResult {
	return editseq.BuildEditSequences(entries, files, includeContent, limitPerFile)
}

// ─── Errors ──────────────────────────────────────────────────────────────────

type (
	// ToolErrorGroup groups errors by tool.
	ToolErrorGroup = errs.ToolErrorGroup
	// ErrorTypeGroup groups errors by classified type.
	ErrorTypeGroup = errs.ErrorTypeGroup
	// ErrorAnalysisResult is the output of AnalyzeErrors.
	ErrorAnalysisResult = errs.ErrorAnalysisResult
	// ToolErrorCount is the per-tool count in ErrorAnalysisStats.
	ToolErrorCount = errs.ToolErrorCount
	// ErrorTypeCount is the per-type count in ErrorAnalysisStats.
	ErrorTypeCount = errs.ErrorTypeCount
	// ErrorAnalysisStats is the aggregate-only view of error analysis.
	ErrorAnalysisStats = errs.ErrorAnalysisStats
)

// AnalyzeErrors analyzes session entries for errors.
func AnalyzeErrors(entries []types.SessionEntry, toolCalls []types.ToolCall, limit int) (*ErrorAnalysisResult, error) {
	return errs.AnalyzeErrors(entries, toolCalls, limit)
}

// AnalyzeErrorsStats returns error analysis without per-group examples.
func AnalyzeErrorsStats(entries []types.SessionEntry, toolCalls []types.ToolCall) (*ErrorAnalysisStats, error) {
	return errs.AnalyzeErrorsStats(entries, toolCalls)
}

// CalculateErrorSignature computes a stable signature for a tool error.
func CalculateErrorSignature(toolName, errorText string) string {
	return errs.CalculateErrorSignature(toolName, errorText)
}

// ClassifyErrorType classifies a tool error into a coarse label.
func ClassifyErrorType(toolName, errorText string) string {
	return errs.ClassifyErrorType(toolName, errorText)
}

// ─── Quality ─────────────────────────────────────────────────────────────────

type (
	// QualityDimension is one scored quality dimension.
	QualityDimension = quality.QualityDimension
	// QualityScanResult is the output of QualityScan.
	QualityScanResult = quality.QualityScanResult
	// QualityScanStats is the aggregate-only view of QualityScan.
	QualityScanStats = quality.QualityScanStats
)

// QualityScan performs a quality scan on session entries.
func QualityScan(entries []types.SessionEntry, toolCalls []types.ToolCall) (*QualityScanResult, error) {
	return quality.QualityScan(entries, toolCalls)
}

// QualityScanStatsOnly returns the aggregate-only quality view.
func QualityScanStatsOnly(entries []types.SessionEntry, toolCalls []types.ToolCall) (*QualityScanStats, error) {
	return quality.QualityScanStatsOnly(entries, toolCalls)
}

// ─── Timeline ────────────────────────────────────────────────────────────────

type (
	// TimelineEvent is one event in the timeline.
	TimelineEvent = timeline.TimelineEvent
	// TimelineResult is the output of GetTimeline.
	TimelineResult = timeline.TimelineResult
	// TimelineStats is the aggregate-only view of the timeline.
	TimelineStats = timeline.TimelineStats
	// TimeRange is a [Start, End] span in a timeline event.
	TimeRange = timeline.TimeRange
)

// GetTimeline builds a timeline from session entries.
func GetTimeline(entries []types.SessionEntry, limit int) (*TimelineResult, error) {
	return timeline.GetTimeline(entries, limit)
}

// GetTimelineStats returns aggregate timeline statistics.
func GetTimelineStats(entries []types.SessionEntry) *TimelineStats {
	return timeline.GetTimelineStats(entries)
}

// ─── Work patterns ───────────────────────────────────────────────────────────

type (
	// ToolCount is a tool frequency entry.
	ToolCount = workpatterns.ToolCount
	// WorkPatternsResult is the output of GetWorkPatterns.
	WorkPatternsResult = workpatterns.WorkPatternsResult
	// WorkPatternsStats is the aggregate-only view of GetWorkPatterns.
	WorkPatternsStats = workpatterns.WorkPatternsStats
)

// GetWorkPatterns analyzes work patterns from session entries.
func GetWorkPatterns(entries []types.SessionEntry, toolCalls []types.ToolCall) (*WorkPatternsResult, error) {
	return workpatterns.GetWorkPatterns(entries, toolCalls)
}

// GetWorkPatternsStatsOnly returns the aggregate-only work-pattern view.
func GetWorkPatternsStatsOnly(entries []types.SessionEntry, toolCalls []types.ToolCall) (*WorkPatternsStats, error) {
	return workpatterns.GetWorkPatternsStatsOnly(entries, toolCalls)
}

// ─── Session-level analysis ──────────────────────────────────────────────────

type (
	// SequenceAnalysis is the output of DetectToolSequences.
	SequenceAnalysis = session.SequenceAnalysis
	// ToolSequenceOptions configures DetectToolSequencesQuery.
	ToolSequenceOptions = session.ToolSequenceOptions
	// FileChurnAnalysis is the output of DetectFileChurn.
	FileChurnAnalysis = session.FileChurnAnalysis
	// FileChurnDetail is one file's churn statistics.
	FileChurnDetail = session.FileChurnDetail
	// IdlePeriodAnalysis is the output of DetectIdlePeriods.
	IdlePeriodAnalysis = session.IdlePeriodAnalysis
	// IdlePeriod is one detected idle period.
	IdlePeriod = session.IdlePeriod
	// TurnContext is the context around an event.
	TurnContext = session.TurnContext
	// SessionStats is the output of CalculateStats.
	SessionStats = session.SessionStats
	// ToolFreq is a tool frequency entry in SessionStats.
	ToolFreq = session.ToolFreq
	// ErrorPattern is a detected recurring error pattern.
	ErrorPattern = session.ErrorPattern
	// PatternContext is the context attached to an ErrorPattern.
	PatternContext = session.PatternContext
)

// DetectToolSequences detects repeated tool-call sequences.
func DetectToolSequences(entries []types.SessionEntry, minLength, minOccurrences int) SequenceAnalysis {
	return session.DetectToolSequences(entries, minLength, minOccurrences)
}

// DetectToolSequencesQuery detects repeated tool-call sequences with optional
// pattern narrowing and built-in-tool filtering. It backs the
// query_tool_sequences MCP tool and is the single sequence implementation
// reachable from the MCP surface.
func DetectToolSequencesQuery(entries []types.SessionEntry, opts ToolSequenceOptions) (SequenceAnalysis, error) {
	return session.DetectToolSequencesQuery(entries, opts)
}

// DetectFileChurn detects files with frequent access.
func DetectFileChurn(entries []types.SessionEntry, threshold int) FileChurnAnalysis {
	return session.DetectFileChurn(entries, threshold)
}

// DetectIdlePeriods detects idle periods in the session.
func DetectIdlePeriods(entries []types.SessionEntry, thresholdMin int) IdlePeriodAnalysis {
	return session.DetectIdlePeriods(entries, thresholdMin)
}

// CalculateStats computes session-level aggregate statistics.
func CalculateStats(entries []types.SessionEntry, toolCalls []types.ToolCall) SessionStats {
	return session.CalculateStats(entries, toolCalls)
}

// DetectErrorPatterns detects recurring error patterns.
func DetectErrorPatterns(entries []types.SessionEntry, toolCalls []types.ToolCall) []ErrorPattern {
	return session.DetectErrorPatterns(entries, toolCalls)
}

// ─── Tech debt ───────────────────────────────────────────────────────────────

type (
	// MarkerCount is the count for a single debt-marker label.
	MarkerCount = techdebt.MarkerCount
	// Provenance identifies which scan bucket a FileDebt entry came from.
	Provenance = techdebt.Provenance
	// FileDebt is a per-file marker count.
	FileDebt = techdebt.FileDebt
	// TechDebtResult is the output of GetTechDebt / ScanSourceDir.
	TechDebtResult = techdebt.TechDebtResult
	// TechDebtStats is the aggregate-only view of TechDebtResult.
	TechDebtStats = techdebt.TechDebtStats
)

const (
	// ProvenanceSession marks entries counted from session tool output.
	ProvenanceSession = techdebt.ProvenanceSession
	// ProvenanceSource marks entries counted from a source-dir walk.
	ProvenanceSource = techdebt.ProvenanceSource
	// ProvenanceBoth marks entries whose path appeared in both buckets.
	ProvenanceBoth = techdebt.ProvenanceBoth
)

// GetTechDebt scans tool calls for debt markers and open issues.
func GetTechDebt(entries []types.SessionEntry, toolCalls []types.ToolCall) (*TechDebtResult, error) {
	return techdebt.GetTechDebt(entries, toolCalls)
}

// ScanSourceDir walks sourceDir and scans known code files for debt markers.
func ScanSourceDir(sourceDir string) (*TechDebtResult, error) {
	return techdebt.ScanSourceDir(sourceDir)
}

// MergeTechDebtResults merges two TechDebtResults into one.
func MergeTechDebtResults(a, b *TechDebtResult, combinedSource DataSource) *TechDebtResult {
	return techdebt.MergeTechDebtResults(a, b, combinedSource)
}

// TechDebtResultStats converts a TechDebtResult into an aggregate-only view.
func TechDebtResultStats(result *TechDebtResult) *TechDebtStats {
	return techdebt.TechDebtResultStats(result)
}
