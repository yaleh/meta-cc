package analysis_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yaleh/meta-cc/internal/analyzer/errs"
	"github.com/yaleh/meta-cc/internal/analyzer/timeline"
	"github.com/yaleh/meta-cc/internal/query/stats"
	"github.com/yaleh/meta-cc/internal/types"
)

const (
	// earliestTimestamp uses the RFC3339 fractional-second (Nano) form that
	// separates the two pre-refactor format lists: analysis/timeline and
	// analyzer/timeline listed time.RFC3339Nano explicitly, while
	// errs/errors_analysis and query/stats listed only the fixed-millisecond
	// layout plus time.RFC3339.
	earliestTimestamp = "2026-01-01T00:30:00.123456789Z"
	latestTimestamp   = "2026-01-02T01:00:00.000Z"

	wantWindowFrom = "2026-01-01T00:30:00Z"
	wantWindowTo   = "2026-01-02T01:00:00Z"
)

// TestTimestampParityAcrossAnalyzers is the cross-analyzer half of this task's
// AC: one corpus, three analyzers (timeline, errors, session stats), one time
// window.
//
// Audit finding recorded here so the test does not overclaim: at the time of
// the fix the divergence lived in the *lists*, not yet in behaviour. Go's
// time.Parse accepts a fractional-second field immediately after the seconds
// even when the layout does not spell one out, so time.RFC3339 already parses
// every input the explicit time.RFC3339Nano entry would, and the
// fixed-millisecond layout is a strict subset of RFC3339. Verified with a
// standalone probe before consolidation. The duplication was therefore a
// latent hazard -- any future layout added to only one of the two lists would
// have split the tool paths -- not an already-observable parse/drop split.
// This test pins the parity contract all three paths now share through
// types.ParseTimestamp.
func TestTimestampParityAcrossAnalyzers(t *testing.T) {
	entries := []types.SessionEntry{
		{Type: "user", UUID: "earliest", Timestamp: earliestTimestamp},
		{Type: "assistant", UUID: "latest", Timestamp: latestTimestamp},
	}

	timelineStats := timeline.GetTimelineStats(entries)
	require.NotNil(t, timelineStats.TimeRange, "timeline must see a time range")
	assert.Equal(t, wantWindowFrom, timelineStats.TimeRange.From, "timeline from")
	assert.Equal(t, wantWindowTo, timelineStats.TimeRange.To, "timeline to")

	errorStats, err := errs.AnalyzeErrorsStats(entries, nil)
	require.NoError(t, err)
	assert.Equal(t, wantWindowFrom, errorStats.TimeRange.Start, "error analysis start")
	assert.Equal(t, wantWindowTo, errorStats.TimeRange.End, "error analysis end")

	sessionStats, ok := generateSessionStats(t, entries)
	require.True(t, ok, "session stats must produce a summary line")
	assert.Equal(t, wantWindowFrom, sessionStats.From, "session stats from")
	assert.Equal(t, wantWindowTo, sessionStats.To, "session stats to")
}

// TestTimestampParityDropsUnparseableEverywhere is the negative arm: a corpus
// with no parseable timestamp must be treated identically by all three paths
// (empty window), not parsed by one and silently dropped by another.
func TestTimestampParityDropsUnparseableEverywhere(t *testing.T) {
	entries := []types.SessionEntry{
		{Type: "user", UUID: "bad", Timestamp: "not-a-time"},
	}

	timelineStats := timeline.GetTimelineStats(entries)
	assert.Nil(t, timelineStats.TimeRange, "timeline must report no window")

	errorStats, err := errs.AnalyzeErrorsStats(entries, nil)
	require.NoError(t, err)
	assert.Empty(t, errorStats.TimeRange.Start, "error analysis start")
	assert.Empty(t, errorStats.TimeRange.End, "error analysis end")

	// GenerateSessionStats reports an empty result when every timestamp is
	// rejected, which is the same "no window" answer the analyzers give.
	_, ok := generateSessionStats(t, entries)
	assert.False(t, ok, "session stats must report no window")
}

type sessionWindow struct {
	From string
	To   string
}

// generateSessionStats feeds the entries to the JSONL session-statistics path
// and extracts the overall time window from its summary line. ok is false when
// the path dropped every entry and produced no summary at all.
func generateSessionStats(t *testing.T, entries []types.SessionEntry) (sessionWindow, bool) {
	t.Helper()

	var b strings.Builder
	for _, e := range entries {
		line, err := json.Marshal(map[string]interface{}{
			"sessionId": "s1",
			"timestamp": e.Timestamp,
		})
		require.NoError(t, err)
		b.Write(line)
		b.WriteString("\n")
	}

	out, err := stats.GenerateSessionStats(b.String())
	require.NoError(t, err)
	if out == "" {
		return sessionWindow{}, false
	}

	var summary struct {
		TimeRange struct {
			From string `json:"from"`
			To   string `json:"to"`
		} `json:"time_range"`
	}
	require.NoError(t, json.Unmarshal([]byte(strings.SplitN(out, "\n", 2)[0]), &summary))
	return sessionWindow{From: summary.TimeRange.From, To: summary.TimeRange.To}, true
}
