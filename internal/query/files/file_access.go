package files

import (
	"fmt"
	"sort"
	"strings"

	mcerrors "github.com/yaleh/meta-cc/internal/errors"
	"github.com/yaleh/meta-cc/internal/query/turnindex"
	"github.com/yaleh/meta-cc/internal/types"
)

// SecondsPerMinute is the conversion factor from seconds to minutes.
const SecondsPerMinute = 60

// FileAccessQuery represents file access history query results
type FileAccessQuery struct {
	File          string            `json:"file"`
	TotalAccesses int               `json:"total_accesses"`
	Operations    map[string]int    `json:"operations"`
	Timeline      []FileAccessEvent `json:"timeline"`
	TimeSpanMin   int               `json:"time_span_minutes"`
}

// FileAccessEvent represents a single file access event
type FileAccessEvent struct {
	Turn      int    `json:"turn"`
	Action    string `json:"action"` // Read/Edit/Write
	Timestamp int64  `json:"timestamp"`
}

// BuildFileAccessQuery builds a file access history query
func BuildFileAccessQuery(entries []types.SessionEntry, filePath string) (*FileAccessQuery, error) {
	if filePath == "" {
		return nil, fmt.Errorf("file path required for query_file_access: %w", mcerrors.ErrMissingParameter)
	}

	// Build turn index
	turnIndex := turnindex.BuildTurnIndex(entries)

	// Extract all tool calls
	toolCalls := types.ExtractToolCalls(entries)

	// Collect file access events
	var timeline []FileAccessEvent
	operations := make(map[string]int)

	for _, tc := range toolCalls {
		// Check if this tool call accesses the file
		accessedFile := tc.FilePath()
		if accessedFile == "" || !matchesFile(accessedFile, filePath) {
			continue
		}

		// Determine action type
		action := types.FileActionType(tc.ToolName)
		if action == "" {
			continue
		}

		// Get turn number
		turn, ok := turnIndex[tc.UUID]
		if !ok {
			continue
		}

		// Get timestamp
		timestamp := turnindex.GetToolCallTimestamp(entries, tc.UUID)

		// Record event
		event := FileAccessEvent{
			Turn:      turn,
			Action:    action,
			Timestamp: timestamp,
		}
		timeline = append(timeline, event)
		operations[action]++
	}

	// Sort timeline by turn
	sort.Slice(timeline, func(i, j int) bool {
		return timeline[i].Turn < timeline[j].Turn
	})

	// Calculate time span
	timeSpan := calculateTimeSpan(timeline)

	return &FileAccessQuery{
		File:          filePath,
		TotalAccesses: len(timeline),
		Operations:    operations,
		Timeline:      timeline,
		TimeSpanMin:   timeSpan,
	}, nil
}

// matchesFile checks if a file path matches the query
func matchesFile(accessedFile, queryFile string) bool {
	// Exact match
	if accessedFile == queryFile {
		return true
	}

	// If query is just a basename (no slashes), match against accessed basename
	if !strings.Contains(queryFile, "/") {
		accessedBase := strings.TrimPrefix(accessedFile, lastSlash(accessedFile))
		return accessedBase == queryFile
	}

	// Both have paths but differ - no match
	return false
}

// lastSlash returns everything up to and including the last slash
func lastSlash(path string) string {
	idx := strings.LastIndex(path, "/")
	if idx < 0 {
		return ""
	}
	return path[:idx+1]
}

// calculateTimeSpan calculates time span in minutes
func calculateTimeSpan(timeline []FileAccessEvent) int {
	if len(timeline) < 2 {
		return 0
	}

	first := timeline[0].Timestamp
	last := timeline[len(timeline)-1].Timestamp

	return int((last - first) / SecondsPerMinute)
}
