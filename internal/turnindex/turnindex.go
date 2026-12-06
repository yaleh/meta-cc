// Package turnindex provides shared helpers for building turn indices from
// session entries. It is a neutral top-level package so that both
// internal/analyzer and internal/query can import it without creating an
// import cycle between those subsystems.
package turnindex

import (
	"time"

	"github.com/yaleh/meta-cc/internal/types"
)

// BuildTurnIndex creates a map of UUID to turn number.
// Only entries that represent messages (IsMessage() == true) are indexed.
func BuildTurnIndex(entries []types.SessionEntry) map[string]int {
	index := make(map[string]int)
	turn := 0
	for _, entry := range entries {
		if entry.IsMessage() {
			index[entry.UUID] = turn
			turn++
		}
	}
	return index
}

// GetToolCallTimestamp finds the Unix timestamp for a tool call identified by uuid.
// Returns 0 if the UUID is not found or if the timestamp cannot be parsed.
func GetToolCallTimestamp(entries []types.SessionEntry, uuid string) int64 {
	for _, entry := range entries {
		if entry.UUID == uuid {
			return ParseTimestamp(entry.Timestamp)
		}
	}
	return 0
}

// ParseTimestamp parses an RFC3339Nano timestamp string to Unix seconds.
// Returns 0 if the timestamp cannot be parsed.
func ParseTimestamp(ts string) int64 {
	t, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return 0
	}
	return t.Unix()
}

// ParseTimestampTime parses an RFC3339Nano timestamp string and reports
// whether it was parseable. Callers that must distinguish "no timestamp"
// from "the Unix epoch" use this instead of ParseTimestamp, whose 0 return
// conflates the two.
func ParseTimestampTime(ts string) (time.Time, bool) {
	if ts == "" {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return time.Time{}, false
	}
	return t.UTC(), true
}

// ToolResultTimestamps indexes each tool_use id by the timestamp of the entry
// carrying its tool_result. A tool_use block lives in an assistant entry, so
// its result entry is the first observation of when the tool actually
// finished; callers that need the execution end of a tool call read it here
// rather than re-deriving the call/result join.
//
// Ids whose result entry has no parseable timestamp are omitted (the caller
// reports that field as unavailable rather than treating it as time zero).
func ToolResultTimestamps(entries []types.SessionEntry) map[string]time.Time {
	index := make(map[string]time.Time)
	for i := range entries {
		if entries[i].Type != "user" || entries[i].Message == nil {
			continue
		}
		for _, block := range entries[i].Message.Content {
			if block.Type != "tool_result" || block.ToolResult == nil {
				continue
			}
			ts, ok := ParseTimestampTime(entries[i].Timestamp)
			if !ok {
				continue
			}
			index[block.ToolResult.ToolUseID] = ts
		}
	}
	return index
}
