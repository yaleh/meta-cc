package session

import (
	"fmt"
	"sort"
	"strings"

	mcerrors "github.com/yaleh/meta-cc/internal/errors"
	"github.com/yaleh/meta-cc/internal/query/turnindex"
	"github.com/yaleh/meta-cc/internal/types"
)

// BuiltinTools is the set of Claude Code's built-in tools.
// These are the native capabilities shipped with Claude Code.
// Tools prefixed with "mcp__*" are user/server-provided (not built-in).
var BuiltinTools = map[string]bool{
	"Bash":         true,
	"Read":         true,
	"Edit":         true,
	"Write":        true,
	"Glob":         true,
	"Grep":         true,
	"TodoWrite":    true,
	"Task":         true,
	"WebFetch":     true,
	"WebSearch":    true,
	"SlashCommand": true,
	"BashOutput":   true,
	"NotebookEdit": true,
	"ExitPlanMode": true,
}

const (
	// SecondsPerMinute is the conversion factor from seconds to minutes.
	SecondsPerMinute = 60
	// MinSequenceLength is the default minimum length of a tool sequence pattern.
	MinSequenceLength = 2
	// MaxSequenceLength is the maximum length of a tool sequence pattern.
	MaxSequenceLength = 5
)

// ToolSequenceOptions configures DetectToolSequencesQuery.
type ToolSequenceOptions struct {
	// MinLength is the shortest pattern length to report (defaults to
	// MinSequenceLength in the compatibility wrapper).
	MinLength int
	// MinOccurrences is the fewest occurrences a pattern needs to be reported.
	MinOccurrences int
	// Pattern optionally narrows the result to one pattern, in the form
	// "Tool1 → Tool2" (ASCII "->" is also accepted). Empty means all patterns.
	Pattern string
	// IncludeBuiltin keeps Claude Code's built-in tools in patterns. When
	// false, only server/user-provided (e.g. "mcp__*") tools are considered.
	IncludeBuiltin bool
}

// DetectToolSequences detects repeated tool-call sequences using the default
// options (built-in tools included, no pattern filter). It is the
// compatibility entry point for callers that only need the two thresholds.
func DetectToolSequences(entries []types.SessionEntry, minLength, minOccurrences int) SequenceAnalysis {
	if minLength < 1 {
		minLength = MinSequenceLength
	}
	result, _ := DetectToolSequencesQuery(entries, ToolSequenceOptions{
		MinLength:      minLength,
		MinOccurrences: minOccurrences,
		IncludeBuiltin: true,
	})
	return result
}

// DetectToolSequencesQuery is the single tool-sequence engine. It extracts
// tool calls with their session turn numbers, optionally drops built-in
// tools and/or narrows the result to one pattern, and reports every repeated
// pattern with its occurrences and time span.
//
// This is the only sequence implementation in meta-cc; the former duplicate
// under internal/query/sequences was deleted rather than kept in sync.
func DetectToolSequencesQuery(entries []types.SessionEntry, opts ToolSequenceOptions) (SequenceAnalysis, error) {
	if opts.MinOccurrences < 1 {
		return SequenceAnalysis{}, fmt.Errorf("minOccurrences must be at least 1 for query_tool_sequences (got: %d): %w", opts.MinOccurrences, mcerrors.ErrInvalidInput)
	}
	if opts.MinLength < 1 {
		return SequenceAnalysis{}, fmt.Errorf("minLength must be at least 1 for query_tool_sequences (got: %d): %w", opts.MinLength, mcerrors.ErrInvalidInput)
	}

	// Build turn index
	turnIdx := turnindex.BuildTurnIndex(entries)

	// Extract tool calls with turn numbers (with optional built-in tool filtering)
	toolCalls := extractToolCallsWithTurns(entries, turnIdx, opts.IncludeBuiltin)

	// Sort by turn. Stable so tool calls that share a turn (several tool_use
	// blocks in one message) keep their extraction order.
	sort.SliceStable(toolCalls, func(i, j int) bool {
		return toolCalls[i].turn < toolCalls[j].turn
	})

	if opts.Pattern != "" {
		seq := findSpecificPattern(toolCalls, opts.Pattern, opts.MinOccurrences)
		if seq.Count == 0 {
			return SequenceAnalysis{}, nil
		}
		return SequenceAnalysis{Sequences: []types.SequencePattern{seq}}, nil
	}

	return SequenceAnalysis{Sequences: findAllSequences(toolCalls, opts.MinLength, opts.MinOccurrences)}, nil
}

// toolCallWithTurn represents a tool call with its turn number and the
// timestamp of the message entry that carried it.
type toolCallWithTurn struct {
	toolName  string
	turn      int
	timestamp int64
	uuid      string
	filePath  string
	command   string
}

// extractToolCallsWithTurns extracts tool calls with turn numbers.
// If includeBuiltin is false, built-in tools (Bash, Read, Edit, etc.) are filtered out.
func extractToolCallsWithTurns(entries []types.SessionEntry, turnIdx map[string]int, includeBuiltin bool) []toolCallWithTurn {
	var result []toolCallWithTurn

	toolCalls := types.ExtractToolCalls(entries)
	for _, tc := range toolCalls {
		// Skip built-in tools unless explicitly included
		if !includeBuiltin && BuiltinTools[tc.ToolName] {
			continue
		}

		if turn, ok := turnIdx[tc.UUID]; ok {
			result = append(result, toolCallWithTurn{
				toolName:  tc.ToolName,
				turn:      turn,
				timestamp: turnindex.ParseTimestamp(tc.Timestamp),
				uuid:      tc.UUID,
				filePath:  tc.FilePath(),
				command:   extractCommandFromToolCall(tc),
			})
		}
	}

	return result
}

// sequenceAccumulator collects the occurrences of one pattern and the
// timestamp span they cover.
type sequenceAccumulator struct {
	occurrences []types.SequenceOccurrence
	minTs       int64
	maxTs       int64
}

func (a *sequenceAccumulator) add(occ types.SequenceOccurrence, startTs, endTs int64) {
	a.occurrences = append(a.occurrences, occ)
	a.minTs, a.maxTs = extendSpan(a.minTs, a.maxTs, startTs, endTs)
}

func (a *sequenceAccumulator) spanMinutes() int {
	return spanMinutes(a.minTs, a.maxTs)
}

// buildOccurrence records the turn range and per-tool detail of one match.
func buildOccurrence(calls []toolCallWithTurn, startTurn, endTurn int) types.SequenceOccurrence {
	tools := make([]types.ToolInSequence, 0, len(calls))
	for _, tc := range calls {
		tools = append(tools, types.ToolInSequence{
			Turn:    tc.turn,
			Tool:    tc.toolName,
			File:    tc.filePath,
			Command: tc.command,
		})
	}
	return types.SequenceOccurrence{StartTurn: startTurn, EndTurn: endTurn, Tools: tools}
}

// findSpecificPattern finds occurrences of a specific pattern. A pattern whose
// occurrence count is below minOccurrences returns a zero Count.
func findSpecificPattern(toolCalls []toolCallWithTurn, pattern string, minOccurrences int) types.SequencePattern {
	// Parse pattern (format: "Tool1 → Tool2 → Tool3")
	tools := parsePattern(pattern)
	if len(tools) == 0 {
		return types.SequencePattern{Pattern: pattern, Count: 0}
	}

	var acc sequenceAccumulator
	for i := 0; i <= len(toolCalls)-len(tools); i++ {
		if !matchesSequence(toolCalls, i, tools) {
			continue
		}
		start := toolCalls[i]
		end := toolCalls[i+len(tools)-1]
		acc.add(buildOccurrence(toolCalls[i:i+len(tools)], start.turn, end.turn), start.timestamp, end.timestamp)
	}

	if len(acc.occurrences) < minOccurrences {
		return types.SequencePattern{Pattern: pattern, Count: 0}
	}

	return types.SequencePattern{
		Pattern:     pattern,
		Length:      len(tools),
		Count:       len(acc.occurrences),
		Occurrences: acc.occurrences,
		TimeSpanMin: acc.spanMinutes(),
	}
}

// findAllSequences finds all repeated sequences of length minLength-MaxSequenceLength.
func findAllSequences(toolCalls []toolCallWithTurn, minLength, minOccurrences int) []types.SequencePattern {
	sequenceMap := make(map[string]*sequenceAccumulator)

	maxLen := MaxSequenceLength
	if maxLen > len(toolCalls) {
		maxLen = len(toolCalls)
	}

	for seqLen := minLength; seqLen <= maxLen; seqLen++ {
		for i := 0; i <= len(toolCalls)-seqLen; i++ {
			// Extract sequence
			tools := make([]string, seqLen)
			for j := 0; j < seqLen; j++ {
				tools[j] = toolCalls[i+j].toolName
			}

			// Create pattern string
			pattern := strings.Join(tools, " → ")

			acc := sequenceMap[pattern]
			if acc == nil {
				acc = &sequenceAccumulator{}
				sequenceMap[pattern] = acc
			}
			start := toolCalls[i]
			end := toolCalls[i+seqLen-1]
			acc.add(buildOccurrence(toolCalls[i:i+seqLen], start.turn, end.turn), start.timestamp, end.timestamp)
		}
	}

	// Filter by minimum occurrences and build result
	var result []types.SequencePattern
	for pattern, acc := range sequenceMap {
		if len(acc.occurrences) < minOccurrences {
			continue
		}
		result = append(result, types.SequencePattern{
			Pattern:     pattern,
			Length:      len(strings.Split(pattern, " → ")),
			Count:       len(acc.occurrences),
			Occurrences: acc.occurrences,
			TimeSpanMin: acc.spanMinutes(),
		})
	}

	// Sort by count (descending), then by length (descending), then by pattern
	// so equal-ranked patterns have a stable order (map iteration is random).
	sort.Slice(result, func(i, j int) bool {
		if result[i].Count != result[j].Count {
			return result[i].Count > result[j].Count
		}
		if result[i].Length != result[j].Length {
			return result[i].Length > result[j].Length
		}
		return result[i].Pattern < result[j].Pattern
	})

	return result
}

// parsePattern parses a pattern string into tool names.
func parsePattern(pattern string) []string {
	// Split by " → " or "->"
	pattern = strings.ReplaceAll(pattern, "→", "->")
	parts := strings.Split(pattern, "->")

	var tools []string
	for _, part := range parts {
		tool := strings.TrimSpace(part)
		if tool != "" {
			tools = append(tools, tool)
		}
	}

	return tools
}

// matchesSequence checks if a sequence matches at a given position.
func matchesSequence(toolCalls []toolCallWithTurn, start int, tools []string) bool {
	if start+len(tools) > len(toolCalls) {
		return false
	}

	for i, tool := range tools {
		if toolCalls[start+i].toolName != tool {
			return false
		}
	}

	return true
}

// extractCommandFromToolCall returns the first line of a Bash command.
func extractCommandFromToolCall(tc types.ToolCall) string {
	if tc.ToolName == "Bash" {
		if val, ok := tc.Input["command"]; ok {
			if cmd, ok := val.(string); ok {
				// Return first line only for preview
				lines := strings.Split(cmd, "\n")
				if len(lines) > 0 {
					return lines[0]
				}
			}
		}
	}
	return ""
}

// extendSpan folds a start/end timestamp pair into a running min/max. Zero
// (unparseable) timestamps are ignored.
func extendSpan(minTs, maxTs, startTs, endTs int64) (int64, int64) {
	for _, ts := range []int64{startTs, endTs} {
		if ts <= 0 {
			continue
		}
		if minTs == 0 || ts < minTs {
			minTs = ts
		}
		if ts > maxTs {
			maxTs = ts
		}
	}
	return minTs, maxTs
}

// spanMinutes converts a min/max timestamp pair to whole minutes.
func spanMinutes(minTs, maxTs int64) int {
	if minTs == 0 || maxTs == 0 {
		return 0
	}
	return int((maxTs - minTs) / SecondsPerMinute)
}
