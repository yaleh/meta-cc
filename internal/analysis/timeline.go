package analysis

import (
	"fmt"
	"time"

	"github.com/yaleh/meta-cc/internal/analyzer"
	mcerrors "github.com/yaleh/meta-cc/internal/errors"
	"github.com/yaleh/meta-cc/internal/params"
	"github.com/yaleh/meta-cc/internal/types"
)

// timelineAutoStatsThreshold is the entry count above which get_timeline switches to
// stats summary mode automatically when no since/until clipping is provided.
// This prevents context truncation in large projects (e.g., baime with 126 sessions).
const timelineAutoStatsThreshold = 1000

// GetTimeline implements the get_timeline MCP tool.
// Supports optional since/until ISO 8601 time-clipping params.
// When no since/until is set and entry count exceeds timelineAutoStatsThreshold,
// defaults to stats summary mode to prevent context overflow.
func (s *Service) GetTimeline(args map[string]interface{}) (string, error) {
	// GetTimeline ignored the toolCalls load returned even before DIR-095, so
	// the re-derived slice loadWindowed hands back is discarded here as it
	// always was.
	entries, _, warnings, err := s.loadWindowed(args)
	if err != nil {
		return "", err
	}

	since := params.GetStringParam(args, "since", "")
	until := params.GetStringParam(args, "until", "")

	if params.GetBoolParam(args, "stats_only", false) {
		stats := analyzer.GetTimelineStats(entries)
		stats.Warnings = warnings
		return marshalResult(stats)
	}

	// When no time clipping and entry count exceeds threshold, default to stats mode
	// to prevent the 737K+ character context truncation observed in large projects.
	if since == "" && until == "" && len(entries) > timelineAutoStatsThreshold {
		stats := analyzer.GetTimelineStats(entries)
		stats.Warnings = warnings
		return marshalResult(stats)
	}

	limit := params.GetIntParam(args, "limit", 0)
	// Auto-limit large project-scope queries to prevent context overflow.
	if limit == 0 && params.GetStringParam(args, "scope", "") != "session" && len(entries) > 2000 {
		limit = 500
	}

	result, err := s.analyzers.Timeline.GetTimeline(entries, limit)
	if err != nil {
		return "", fmt.Errorf("get timeline failed: %w", err)
	}
	result.Warnings = warnings
	return marshalResult(result)
}

// loadSessionData is the package's one entry into sessionLoader: every tool
// loads its corpus through it, so the provider/session loading stage and its
// "failed to load session data" wrapping exist once rather than being re-inlined
// per tool (gap-routine-architecture-analysis-dup-analysis-runaggregate-not-adopted).
func (s *Service) loadSessionData(args map[string]interface{}) ([]types.SessionEntry, []types.ToolCall, []string, error) {
	entries, toolCalls, warnings, err := s.loader.Load(args)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to load session data: %w", err)
	}
	return entries, toolCalls, warnings, nil
}

// loadWindowed is the shared prologue of every tool that aggregates over a
// time-clippable corpus: load the session data once, then narrow it to the
// optional since/until window. It is the only caller of applyTimeWindow, so the
// load→window order and the load error wrapping are fixed in one place instead
// of re-inlined at each tool (gap-routine-architecture-analysis-dup-analysis-runaggregate-not-adopted).
func (s *Service) loadWindowed(args map[string]interface{}) ([]types.SessionEntry, []types.ToolCall, []string, error) {
	entries, toolCalls, warnings, err := s.loadSessionData(args)
	if err != nil {
		return nil, nil, nil, err
	}
	entries, toolCalls, err = applyTimeWindow(entries, toolCalls, args)
	if err != nil {
		return nil, nil, nil, err
	}
	return entries, toolCalls, warnings, nil
}

// applyTimeWindow narrows a freshly loaded corpus to the optional RFC3339
// since/until window BEFORE any aggregation runs, so every downstream output
// -- the full result and the aggregate-only stats_only result alike --
// describes the window rather than the whole corpus (DIR-095). Semantics match
// the pre-existing since/until on get_timeline, query_session_content, and
// query_session_signals: since is inclusive, until is exclusive.
//
// A call with neither parameter set returns its input untouched, so the
// unwindowed path is exactly the pre-DIR-095 behavior.
func applyTimeWindow(entries []types.SessionEntry, toolCalls []types.ToolCall, args map[string]interface{}) ([]types.SessionEntry, []types.ToolCall, error) {
	since := params.GetStringParam(args, "since", "")
	until := params.GetStringParam(args, "until", "")
	if since == "" && until == "" {
		return entries, toolCalls, nil
	}

	filtered, err := filterEntriesByTimeRange(entries, since, until)
	if err != nil {
		return nil, nil, err
	}
	// toolCalls are re-derived from the filtered entries rather than filtered
	// independently. A ToolCall's Timestamp is its own tool_use entry's, and
	// ExtractToolCalls pairs tool_use with tool_result by ID across the slice
	// it is given, so re-deriving is precisely "extract from a corpus that
	// contained only the in-window entries". That is what makes a windowed run
	// over the full corpus equal an unwindowed run over the in-window subset,
	// and it cannot leave an out-of-window tool call behind.
	//
	// The corollary is deliberate: a tool_use inside the window whose
	// tool_result falls outside it comes back with no observed output/status,
	// exactly as it would from the subset corpus -- the completion evidence
	// lies outside the window being asked about.
	return filtered, types.ExtractToolCalls(filtered), nil
}

// filterEntriesByTimeRange filters session entries to those within the since/until range.
// Both since and until are optional ISO 8601 strings. Since is inclusive, until is exclusive.
// An unparseable bound is reported as mcerrors.ErrInvalidInput (DIR-095) so callers
// can distinguish a bad parameter from a failure to read the corpus.
func filterEntriesByTimeRange(entries []types.SessionEntry, since, until string) ([]types.SessionEntry, error) {
	var sinceTime, untilTime time.Time
	var hasSince, hasUntil bool

	if since != "" {
		t, err := time.Parse(time.RFC3339, since)
		if err != nil {
			return nil, fmt.Errorf("invalid since value %q: must be ISO 8601 / RFC3339 (e.g. 2026-01-01T00:00:00Z): %w", since, mcerrors.ErrInvalidInput)
		}
		sinceTime = t
		hasSince = true
	}
	if until != "" {
		t, err := time.Parse(time.RFC3339, until)
		if err != nil {
			return nil, fmt.Errorf("invalid until value %q: must be ISO 8601 / RFC3339 (e.g. 2026-06-01T00:00:00Z): %w", until, mcerrors.ErrInvalidInput)
		}
		untilTime = t
		hasUntil = true
	}

	filtered := make([]types.SessionEntry, 0, len(entries))
	for _, e := range entries {
		if e.Timestamp == "" {
			filtered = append(filtered, e)
			continue
		}
		// Parse through the one shared format list so time clipping agrees
		// with every other analyzer's reading of the same timestamp.
		ts, err := types.ParseTimestamp(e.Timestamp)
		if err != nil {
			// Keep entries with unparseable timestamps
			filtered = append(filtered, e)
			continue
		}
		if hasSince && ts.Before(sinceTime) {
			continue
		}
		if hasUntil && !ts.Before(untilTime) {
			continue
		}
		filtered = append(filtered, e)
	}
	return filtered, nil
}
