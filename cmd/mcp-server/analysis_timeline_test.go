package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/yaleh/meta-cc/internal/analysis"
)

// TestGetTimelineToolRegistered verifies get_timeline appears in getToolDefinitions()
func TestGetTimelineToolRegistered(t *testing.T) {
	tools := getToolDefinitions()
	for _, tool := range tools {
		if tool.Name == "get_timeline" {
			return
		}
	}
	t.Fatal("get_timeline not found in tool definitions")
}

// TestGetTimelineStatsOnly verifies stats_only mode returns aggregate statistics instead of events.
func TestGetTimelineStatsOnly(t *testing.T) {
	result := runAnalysisTool(t, map[string]interface{}{"stats_only": true}, func(args map[string]interface{}) (string, error) {
		return analysis.New().GetTimeline(args)
	})

	_, hasTotalEntries := result["total_entries"]
	assert.True(t, hasTotalEntries, "stats_only result should have total_entries field")

	_, hasEventTypeCounts := result["event_type_counts"]
	assert.True(t, hasEventTypeCounts, "stats_only result should have event_type_counts field")

	assert.Equal(t, "measured", result["data_source"])

	_, hasEvents := result["events"]
	assert.False(t, hasEvents, "stats_only result should not have events field")
}

// TestGetTimelineToolExecution loads test.jsonl and verifies output has events and total_span fields
func TestGetTimelineToolExecution(t *testing.T) {
	result := runAnalysisTool(t, nil, func(args map[string]interface{}) (string, error) {
		return analysis.New().GetTimeline(args)
	})

	_, hasEvents := result["events"]
	assert.True(t, hasEvents, "result should have events field")

	_, hasTotalSpan := result["total_span"]
	assert.True(t, hasTotalSpan, "result should have total_span field")
}
