package analysis

import (
	"fmt"
	"sort"
	"unicode/utf8"

	"github.com/yaleh/meta-cc/internal/analyzer"
	"github.com/yaleh/meta-cc/internal/mcp/params"
	"github.com/yaleh/meta-cc/internal/types"
)

// Bug-analysis output shaping (DIR-096).
//
// analyze_bugs used to emit every pattern it found, each carrying up to
// `limit` raw (untruncated) error strings. On this project's 5-day corpus a
// no-argument call returned 56 patterns / 70,248 bytes -- past the 32KB inline
// threshold, so it always spilled to file_ref mode -- and each example was a
// bare string with no session or timestamp to attribute it to (a consumer
// parsing them as objects hit AttributeError).
//
// The shaping below bounds the response structurally rather than by hoping the
// corpus stays small: at most defaultBugMaxPatterns patterns, at most
// defaultBugExamplesPerPattern examples per pattern, each free-text field
// clipped to bugExampleTextLimit bytes, and the examples section as a whole
// clipped to bugExamplesByteBudget.
const (
	// defaultBugMaxPatterns caps the pattern list when max_patterns is absent.
	// An explicit max_patterns of 0 means unlimited.
	defaultBugMaxPatterns = 20

	// defaultBugExamplesPerPattern caps examples per pattern when `limit` is
	// absent. An explicit `limit` wins, and 0 there still means unlimited.
	defaultBugExamplesPerPattern = 3

	// bugExampleTextLimit clips error_text and fix_text. The longest error
	// message observed on the live corpus was 10,148 characters, so one
	// uncapped example could outweigh every other pattern combined.
	bugExampleTextLimit = 500

	// bugExamplesByteBudget bounds the examples section as a whole, so the
	// response stays inline even for a corpus whose per-field texts all sit
	// just under bugExampleTextLimit: the examples can never grow past this
	// budget, which leaves ample headroom under the 32KB inline threshold for
	// the per-pattern metadata.
	bugExamplesByteBudget = 16 * 1024
)

// bugExample is one observed occurrence of a bug pattern, attributed to the
// session and turn it happened in. Before DIR-096 an example was the bare error
// string, which carried no way to find the occurrence again.
type bugExample struct {
	SessionID string `json:"session_id"`
	Timestamp string `json:"timestamp"`
	ErrorText string `json:"error_text"`
	// FixText is the paired same-tool success output (the heuristic fix
	// described by ADR-007), omitted when no pair was found.
	FixText string `json:"fix_text,omitempty"`
	// Signature is the example's own error signature, so an example stays
	// interpretable when detached from its pattern.
	Signature string `json:"signature"`
}

// bugPatternView is analyzer.BugPattern with structured, bounded examples.
type bugPatternView struct {
	ErrorSignature string       `json:"error_signature"`
	FixCount       int          `json:"fix_count"`
	Recurrences    int          `json:"recurrences"`
	UnfixedErrors  int          `json:"unfixed_errors"`
	Examples       []bugExample `json:"examples"`
}

// bugAnalysisView is analyze_bugs' response shape.
type bugAnalysisView struct {
	Patterns      []bugPatternView `json:"patterns"`
	TotalPairs    int              `json:"total_pairs"`
	TotalErrors   int              `json:"total_errors"`
	UnfixedErrors int              `json:"unfixed_errors"`
	// TotalPatterns counts every pattern found, before max_patterns clipped the
	// list; TruncatedPatterns reports how many were dropped.
	TotalPatterns     int                 `json:"total_patterns"`
	TruncatedPatterns int                 `json:"truncated_patterns,omitempty"`
	DataSource        analyzer.DataSource `json:"data_source"`
	EstimatedFields   []string            `json:"estimated_fields,omitempty"`
	// Warnings names any session files skipped during load (DIR-018).
	Warnings []string `json:"warnings,omitempty"`
}

// AnalyzeBugs implements the analyze_bugs MCP tool.
// When stats_only is set, short-circuits to an aggregate-only pattern-count
// summary (analyzer.AnalyzeBugsStats) with no per-pattern Examples text,
// mirroring GetTimeline's own stats_only short-circuit (DIR-042) -- no example
// collection runs on that path at all (DIR-096).
func (s *Service) AnalyzeBugs(args map[string]interface{}) (string, error) {
	entries, toolCalls, warnings, err := s.loader.Load(args)
	if err != nil {
		return "", fmt.Errorf("failed to load session data: %w", err)
	}
	entries, toolCalls, err = applyTimeWindow(entries, toolCalls, args)
	if err != nil {
		return "", err
	}
	if params.GetBoolParam(args, "stats_only", false) {
		stats, err := analyzer.AnalyzeBugsStats(entries, toolCalls)
		if err != nil {
			return "", fmt.Errorf("analyze bugs failed: %w", err)
		}
		stats.Warnings = warnings
		return marshalResult(stats)
	}
	// The effective per-pattern example limit is the response's, so the
	// injected analyzer is asked for exactly what will be emitted.
	perPattern := params.GetIntParam(args, "limit", defaultBugExamplesPerPattern)
	result, err := s.analyzers.BugAnalyzer.AnalyzeBugs(entries, toolCalls, perPattern)
	if err != nil {
		return "", fmt.Errorf("analyze bugs failed: %w", err)
	}
	result.Warnings = warnings
	return marshalResult(shapeBugAnalysis(result, entries, toolCalls, perPattern, params.GetIntParam(args, "max_patterns", defaultBugMaxPatterns)))
}

// shapeBugAnalysis converts the analyzer's raw result into the bounded,
// structured response documented on the shaping constants above. maxPatterns
// and perPattern are already resolved (0 = unlimited for either).
func shapeBugAnalysis(result *analyzer.BugAnalysisResult, entries []types.SessionEntry, toolCalls []types.ToolCall, perPattern, maxPatterns int) bugAnalysisView {
	// Copy before sorting: the analyzer's own slice is sorted by recurrences
	// only, so equal-recurrence patterns keep whatever order the map range that
	// built them produced. Ranking by (recurrences, fix_count, signature) makes
	// the cap below select the same patterns run-to-run.
	patterns := make([]analyzer.BugPattern, len(result.Patterns))
	copy(patterns, result.Patterns)
	sort.SliceStable(patterns, func(i, j int) bool {
		if patterns[i].Recurrences != patterns[j].Recurrences {
			return patterns[i].Recurrences > patterns[j].Recurrences
		}
		if patterns[i].FixCount != patterns[j].FixCount {
			return patterns[i].FixCount > patterns[j].FixCount
		}
		return patterns[i].ErrorSignature < patterns[j].ErrorSignature
	})

	kept := patterns
	if maxPatterns > 0 && len(kept) > maxPatterns {
		kept = kept[:maxPatterns]
	}

	examples := collectBugExamples(entries, toolCalls, perPattern)

	view := bugAnalysisView{
		Patterns:        make([]bugPatternView, 0, len(kept)),
		TotalPairs:      result.TotalPairs,
		TotalErrors:     result.TotalErrors,
		UnfixedErrors:   result.UnfixedErrors,
		TotalPatterns:   len(patterns),
		DataSource:      result.DataSource,
		EstimatedFields: result.EstimatedFields,
		Warnings:        result.Warnings,
	}
	if dropped := len(patterns) - len(kept); dropped > 0 {
		view.TruncatedPatterns = dropped
	}

	budgetUsed := 0
	for _, p := range kept {
		pv := bugPatternView{
			ErrorSignature: p.ErrorSignature,
			FixCount:       p.FixCount,
			Recurrences:    p.Recurrences,
			UnfixedErrors:  p.UnfixedErrors,
			Examples:       []bugExample{},
		}
		for _, ex := range examples[p.ErrorSignature] {
			size := bugExampleSize(ex)
			if budgetUsed+size > bugExamplesByteBudget {
				break
			}
			budgetUsed += size
			pv.Examples = append(pv.Examples, ex)
		}
		view.Patterns = append(view.Patterns, pv)
	}
	return view
}

// collectBugExamples walks toolCalls the way analyzer.AnalyzeBugs walks them
// (same signature rule, same 3-position error->success pairing, same
// consumed-success bookkeeping) and returns up to perPattern attributable
// examples per error signature. perPattern <= 0 means unlimited.
//
// The walk is repeated here rather than threaded out of the analyzer because
// analyzer.BugPattern.Examples is []string: it carries no session, timestamp or
// fix text, so attribution has to come from entries/toolCalls, which this
// package holds. Counts (fix_count, recurrences, unfixed_errors) still come
// from the analyzer -- this pass only attributes occurrences for the patterns
// the analyzer already ranked, and must not be read as a second source of
// truth for them.
func collectBugExamples(entries []types.SessionEntry, toolCalls []types.ToolCall, perPattern int) map[string][]bugExample {
	sessions := toolCallSessions(entries, toolCalls)

	out := make(map[string][]bugExample)
	consumed := make(map[int]bool)
	for i := 0; i < len(toolCalls); i++ {
		tc := toolCalls[i]
		if tc.Status != "error" {
			continue
		}
		sig := analyzer.CalculateErrorSignature(tc.ToolName, tc.Error)
		ex := bugExample{
			SessionID: sessions[i],
			Timestamp: tc.Timestamp,
			ErrorText: clipBugText(tc.Error),
			Signature: sig,
		}

		// Claim the paired success even when this occurrence will not be
		// recorded: the bookkeeping has to match the analyzer's, or a later
		// occurrence would claim a fix the analyzer credited to this one.
		for j := i + 1; j <= i+3 && j < len(toolCalls); j++ {
			candidate := toolCalls[j]
			if candidate.ToolName == tc.ToolName && candidate.Status == "success" && !consumed[j] {
				consumed[j] = true
				ex.FixText = clipBugText(candidate.Output)
				break
			}
		}

		if perPattern <= 0 || len(out[sig]) < perPattern {
			out[sig] = append(out[sig], ex)
		}
	}
	return out
}

// toolCallSessions returns, for tool call i, the session id of the entry that
// produced it. types.ExtractToolCalls emits one ToolCall per tool_use block in
// entry order, first-occurrence-wins on duplicate tool_use ids (DIR-058), so
// mirroring that walk attributes every call positionally.
//
// Positional rather than keyed on ToolCall.UUID on purpose: the provider
// normalization path (internal/provider/records) emits records carrying
// sessionId but no uuid, and those entries reach AnalyzeBugs through exactly
// the same load/ExtractToolCalls pipeline -- a UUID-keyed lookup would
// silently attribute nothing for every codex/all corpus.
func toolCallSessions(entries []types.SessionEntry, toolCalls []types.ToolCall) []string {
	sessions := make([]string, 0, len(toolCalls))
	emitted := make(map[string]struct{})
	for i := range entries {
		entry := entries[i]
		if entry.Message == nil {
			continue
		}
		for _, block := range entry.Message.Content {
			if block.Type != "tool_use" || block.ToolUse == nil {
				continue
			}
			if _, dup := emitted[block.ToolUse.ID]; dup {
				continue
			}
			emitted[block.ToolUse.ID] = struct{}{}
			sessions = append(sessions, entry.SessionID)
		}
	}
	if len(sessions) != len(toolCalls) {
		// The mirror walk and types.ExtractToolCalls disagree (it changed, or
		// the caller supplied a toolCalls slice built elsewhere). Attribute
		// nothing rather than attribute wrongly.
		return make([]string, len(toolCalls))
	}
	return sessions
}

// bugExampleSize estimates one example's serialized footprint, for the
// examples-section budget.
func bugExampleSize(ex bugExample) int {
	// 80 approximates the surrounding JSON scaffolding (keys, quotes, commas).
	return len(ex.SessionID) + len(ex.Timestamp) + len(ex.ErrorText) + len(ex.FixText) + len(ex.Signature) + 80
}

// clipBugText bounds one free-text example field, cutting on a rune boundary
// and marking the cut so a clipped field is never mistaken for the whole
// message.
func clipBugText(s string) string {
	if len(s) <= bugExampleTextLimit {
		return s
	}
	cut := bugExampleTextLimit
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}
