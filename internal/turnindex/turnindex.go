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
