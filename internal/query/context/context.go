package context

import (
	"fmt"
	"strings"

	"github.com/yaleh/meta-cc/internal/analyzer"
	mcerrors "github.com/yaleh/meta-cc/internal/errors"
	"github.com/yaleh/meta-cc/internal/query/turnindex"
	"github.com/yaleh/meta-cc/internal/types"
)

const (
	// TurnPreviewMaxLength is the maximum length for turn preview text
	TurnPreviewMaxLength = 100
)

// ContextQuery represents context query results
type ContextQuery struct {
	ErrorSignature string              `json:"error_signature,omitempty"`
	Occurrences    []ContextOccurrence `json:"occurrences"`
}

// ContextOccurrence represents a single occurrence with context
type ContextOccurrence struct {
	Turn          int           `json:"turn"`
	ContextBefore []TurnPreview `json:"context_before"`
	ErrorTurn     ErrorDetail   `json:"error_turn"`
	ContextAfter  []TurnPreview `json:"context_after"`
}

// TurnPreview represents a brief summary of a turn
type TurnPreview struct {
	Turn      int      `json:"turn"`
	Role      string   `json:"role"`
	Preview   string   `json:"preview,omitempty"`
	Tools     []string `json:"tools,omitempty"`
	Timestamp int64    `json:"timestamp"`
}

// ErrorDetail represents detailed error information
type ErrorDetail struct {
	Turn      int    `json:"turn"`
	Tool      string `json:"tool"`
	Command   string `json:"command,omitempty"`
	Error     string `json:"error"`
	File      string `json:"file,omitempty"`
	Timestamp int64  `json:"timestamp"`
}

// BuildContextQuery builds a context query for a specific error signature
func BuildContextQuery(entries []types.SessionEntry, errorSignature string, window int) (*ContextQuery, error) {
	if window < 0 {
		return nil, fmt.Errorf("window size must be non-negative for query_context (got: %d): %w", window, mcerrors.ErrInvalidInput)
	}

	// Build turn index map
	turnIndex := turnindex.BuildTurnIndex(entries)

	// Find all error occurrences
	occurrences := findErrorOccurrences(entries, errorSignature, window, turnIndex)

	return &ContextQuery{
		ErrorSignature: errorSignature,
		Occurrences:    occurrences,
	}, nil
}

// findErrorOccurrences finds all occurrences of the error signature
func findErrorOccurrences(entries []types.SessionEntry, errorSig string, window int, turnIndex map[string]int) []ContextOccurrence {
	var occurrences []ContextOccurrence

	toolCalls := types.ExtractToolCalls(entries)

	for _, tc := range toolCalls {
		// Check if this tool call has an error
		if tc.Status != "error" || tc.Error == "" {
			continue
		}

		// Calculate error signature
		sig := analyzer.CalculateErrorSignature(tc.ToolName, tc.Error)
		if sig != errorSig {
			continue
		}

		// Find the turn number for this tool call
		turn, ok := turnIndex[tc.UUID]
		if !ok {
			continue
		}

		// Build context
		occurrence := ContextOccurrence{
			Turn:          turn,
			ContextBefore: buildContextBefore(entries, turn, window, turnIndex),
			ErrorTurn:     buildErrorDetail(tc, turn, entries),
			ContextAfter:  buildContextAfter(entries, turn, window, turnIndex),
		}

		occurrences = append(occurrences, occurrence)
	}

	return occurrences
}

// buildContextWindow builds context in specified direction from error turn
func buildContextWindow(entries []types.SessionEntry, errorTurn, window int, turnIndex map[string]int, direction string) []TurnPreview {
	var previews []TurnPreview

	for _, entry := range entries {
		if !entry.IsMessage() {
			continue
		}

		turn := turnIndex[entry.UUID]

		// Direction-specific filtering
		var skip bool
		if direction == "before" {
			skip = turn >= errorTurn || turn < errorTurn-window
		} else { // "after"
			skip = turn <= errorTurn || turn > errorTurn+window
		}

		if skip {
			continue
		}

		previews = append(previews, buildTurnPreview(entry, turn))
	}

	return previews
}

// buildContextBefore builds context before the error turn
func buildContextBefore(entries []types.SessionEntry, errorTurn, window int, turnIndex map[string]int) []TurnPreview {
	return buildContextWindow(entries, errorTurn, window, turnIndex, "before")
}

// buildContextAfter builds context after the error turn
func buildContextAfter(entries []types.SessionEntry, errorTurn, window int, turnIndex map[string]int) []TurnPreview {
	return buildContextWindow(entries, errorTurn, window, turnIndex, "after")
}

// buildTurnPreview builds a preview of a turn
func buildTurnPreview(entry types.SessionEntry, turn int) TurnPreview {
	preview := TurnPreview{
		Turn:      turn,
		Role:      "",
		Preview:   "",
		Tools:     []string{},
		Timestamp: turnindex.ParseTimestamp(entry.Timestamp),
	}

	if entry.Message == nil {
		return preview
	}

	preview.Role = entry.Message.Role

	// Extract preview text and tools
	for _, block := range entry.Message.Content {
		switch block.Type {
		case "text":
			if preview.Preview == "" && block.Text != "" {
				// Use first 100 chars as preview
				preview.Preview = truncateText(block.Text, TurnPreviewMaxLength)
			}
		case "tool_use":
			if block.ToolUse != nil {
				preview.Tools = append(preview.Tools, block.ToolUse.Name)
			}
		}
	}

	return preview
}

// buildErrorDetail builds error detail from a tool call
func buildErrorDetail(tc types.ToolCall, turn int, entries []types.SessionEntry) ErrorDetail {
	detail := ErrorDetail{
		Turn:      turn,
		Tool:      tc.ToolName,
		Error:     tc.Error,
		Timestamp: 0,
	}

	// Extract command from tool input
	if cmd, ok := tc.Input["command"].(string); ok {
		detail.Command = cmd
	}

	// Extract file path
	if filePath, ok := tc.Input["file_path"].(string); ok {
		detail.File = filePath
	}

	// Find timestamp
	for _, entry := range entries {
		if entry.UUID == tc.UUID {
			detail.Timestamp = turnindex.ParseTimestamp(entry.Timestamp)
			break
		}
	}

	return detail
}

// truncateText truncates text to maxLen characters
func truncateText(text string, maxLen int) string {
	text = strings.TrimSpace(text)
	if len(text) <= maxLen {
		return text
	}
	return text[:maxLen] + "..."
}
