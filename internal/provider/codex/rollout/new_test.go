package rollout

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/yaleh/meta-cc/internal/conversation"
	providerrecords "github.com/yaleh/meta-cc/internal/provider/records"
)

// TestLoadTurnsFromRolloutDotSchemaPreservesMultipleAssistantMessages is a
// DIR-028 regression test for a real gap in the pre-existing dot-schema
// (item.message) handling: it used to directly overwrite
// Turn.AssistantText on every item.message event, so a turn with more than
// one assistant message silently lost every message but the last. Items
// must now preserve all of them, in order, and the legacy projection must
// join them (matching the legacy-schema join behavior) instead of losing
// data.
func TestLoadTurnsFromRolloutDotSchemaPreservesMultipleAssistantMessages(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dot-schema-multi.jsonl")
	content := `{"timestamp":"2026-07-27T09:00:00Z","type":"thread.started","payload":{"id":"sess-multi"}}
{"timestamp":"2026-07-27T09:00:01Z","type":"turn.started","payload":{"id":"turn-multi"}}
{"timestamp":"2026-07-27T09:00:02Z","type":"item.message","payload":{"role":"user","content":"do the thing"}}
{"timestamp":"2026-07-27T09:00:03Z","type":"item.message","payload":{"role":"assistant","content":"first commentary"}}
{"timestamp":"2026-07-27T09:00:04Z","type":"item.message","payload":{"role":"assistant","content":"second and final"}}
{"timestamp":"2026-07-27T09:00:05Z","type":"turn.completed","payload":{"id":"turn-multi"}}
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	turns, _, err := ParseFile(path, 100)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("expected 1 turn, got %d", len(turns))
	}
	turn := turns[0]
	if turn.Status != conversation.TurnStatusCompleted {
		t.Fatalf("expected completed status, got %q", turn.Status)
	}
	if turn.AssistantText != "first commentary\nsecond and final" {
		t.Fatalf("expected both assistant messages preserved in order, got %q", turn.AssistantText)
	}

	var assistantItems int
	for _, item := range turn.Items {
		if item.Kind == conversation.ItemKindAgentMessage {
			assistantItems++
		}
	}
	if assistantItems != 2 {
		t.Fatalf("expected 2 distinct assistant message items, got %d: %#v", assistantItems, turn.Items)
	}
}

// TestLoadTurnsFromRolloutLifecycleOnlySessionEnd is the DIR-050 regression
// test: a turn opened by task_started whose ONLY content before EOF is a
// bare session_end event (no user/assistant message, no tool call, no token
// usage) must still be retained as a Turn carrying the typed
// ItemKindSessionEnd item -- flush()'s retention condition must not discard
// a turn just because none of UserText/AssistantText/ToolCalls/TokenUsage/
// Extensions ended up populated, when the turn's Items stream is non-empty.
func TestLoadTurnsFromRolloutLifecycleOnlySessionEnd(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session-end-only.jsonl")
	content := `{"timestamp":"2026-06-14T06:00:00Z","type":"event_msg","payload":{"type":"task_started","turn_id":"t1"}}
{"timestamp":"2026-06-14T06:00:05Z","type":"session_end","payload":{"reason":"completed"}}
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	turns, _, err := ParseFile(path, 100)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("expected 1 turn (not discarded), got %d: %#v", len(turns), turns)
	}
	turn := turns[0]

	var sessionEnds []conversation.Item
	for _, item := range turn.Items {
		if item.Kind == conversation.ItemKindSessionEnd {
			sessionEnds = append(sessionEnds, item)
		}
	}
	if len(sessionEnds) != 1 || sessionEnds[0].Text != "completed" {
		t.Fatalf("expected 1 typed session_end item with reason %q, got %#v", "completed", sessionEnds)
	}
}

// TestLoadTurnsFromRolloutLifecycleOnlyTurnAborted is the DIR-050 regression
// test for the turn_aborted analog: a turn opened by task_started then
// immediately aborted (e.g. the user hits Ctrl-C right after the model
// starts thinking), with no message/tool activity at all, must still be
// retained as a Turn with Status == TurnStatusAborted rather than silently
// discarded.
func TestLoadTurnsFromRolloutLifecycleOnlyTurnAborted(t *testing.T) {
	path := filepath.Join(t.TempDir(), "turn-aborted-only.jsonl")
	content := `{"timestamp":"2026-06-14T06:00:00Z","type":"event_msg","payload":{"type":"task_started","turn_id":"t1"}}
{"timestamp":"2026-06-14T06:00:02Z","type":"turn_aborted","payload":{"turn_id":"t1"}}
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	turns, _, err := ParseFile(path, 100)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("expected 1 turn (not discarded), got %d: %#v", len(turns), turns)
	}
	if turns[0].Status != conversation.TurnStatusAborted {
		t.Fatalf("expected TurnStatusAborted, got %q", turns[0].Status)
	}
}

// TestLoadTurnsFromRolloutLifecycleOnlyCompaction is the DIR-050 regression
// test for the compaction analog: a turn whose only content is a
// compacted/context_compacted event (no other message/tool/usage content in
// that turn) must still be retained as a Turn carrying the typed
// ItemKindCompaction item with its CompactionBoundary, not discarded.
func TestLoadTurnsFromRolloutLifecycleOnlyCompaction(t *testing.T) {
	path := filepath.Join(t.TempDir(), "compaction-only.jsonl")
	content := `{"timestamp":"2026-06-14T06:00:00Z","type":"event_msg","payload":{"type":"task_started","turn_id":"t1"}}
{"timestamp":"2026-06-14T06:00:03Z","type":"compacted","payload":{"turn_id":"t1","reason":"context_window"}}
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	turns, _, err := ParseFile(path, 100)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("expected 1 turn (not discarded), got %d: %#v", len(turns), turns)
	}
	turn := turns[0]

	var compactions []conversation.Item
	for _, item := range turn.Items {
		if item.Kind == conversation.ItemKindCompaction {
			compactions = append(compactions, item)
		}
	}
	if len(compactions) != 1 || compactions[0].Compaction == nil || compactions[0].Compaction.Reason != "context_window" {
		t.Fatalf("expected 1 typed compaction item with Reason %q, got %#v", "context_window", compactions)
	}
}

// TestLoadTurnsFromRolloutDotSchemaToolResultFirstLine is the DIR-061
// regression test for a dot-schema rollout whose FIRST record is an
// item.tool_result event (head-truncated/rotated rollout file). No
// turn.started precedes it, so b.current is nil when the item.tool_result
// case runs; the parser must ensureTurn rather than nil-deref panic, and
// must yield a turn containing that tool-result item.
func TestLoadTurnsFromRolloutDotSchemaToolResultFirstLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dot-schema-tool-result-first.jsonl")
	content := `{"timestamp":"2026-07-27T10:00:00Z","type":"item.tool_result","payload":{"id":"call-1","output":"late result","is_error":false}}
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	turns, _, err := ParseFile(path, 100)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("expected 1 turn (not discarded, no panic), got %d: %#v", len(turns), turns)
	}

	var results []conversation.Item
	for _, item := range turns[0].Items {
		if item.Kind == conversation.ItemKindToolResult {
			results = append(results, item)
		}
	}
	if len(results) != 1 {
		t.Fatalf("expected exactly 1 tool-result item, got %d: %#v", len(results), turns[0].Items)
	}
	if results[0].ToolCallID != "call-1" || results[0].Output != "late result" || results[0].IsError {
		t.Fatalf("unexpected tool-result item: %#v", results[0])
	}
}

// TestLoadTurnsFromRolloutDotSchemaToolResultAfterTurnCompleted is the
// DIR-061 regression test for a stray item.tool_result that arrives AFTER a
// turn.completed (which flushes -> b.current = nil), e.g. a late/duplicate
// notification line or a resumed stream. The parser must not panic; the
// stray result is folded into a fresh turn rather than crashing the request.
func TestLoadTurnsFromRolloutDotSchemaToolResultAfterTurnCompleted(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dot-schema-tool-result-after-completed.jsonl")
	content := `{"timestamp":"2026-07-27T10:00:00Z","type":"thread.started","payload":{"id":"sess-stray"}}
{"timestamp":"2026-07-27T10:00:01Z","type":"turn.started","payload":{"id":"turn-1"}}
{"timestamp":"2026-07-27T10:00:02Z","type":"item.message","payload":{"role":"user","content":"do the thing"}}
{"timestamp":"2026-07-27T10:00:03Z","type":"turn.completed","payload":{"id":"turn-1"}}
{"timestamp":"2026-07-27T10:00:04Z","type":"item.tool_result","payload":{"id":"call-9","output":"stray result","is_error":true}}
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	turns, _, err := ParseFile(path, 100)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(turns) != 2 {
		t.Fatalf("expected 2 turns (completed turn + stray-result turn), got %d: %#v", len(turns), turns)
	}
	if turns[0].Status != conversation.TurnStatusCompleted {
		t.Fatalf("expected first turn completed, got %q", turns[0].Status)
	}

	var results []conversation.Item
	for _, item := range turns[1].Items {
		if item.Kind == conversation.ItemKindToolResult {
			results = append(results, item)
		}
	}
	if len(results) != 1 {
		t.Fatalf("expected exactly 1 tool-result item in the stray turn, got %d: %#v", len(results), turns[1].Items)
	}
	if results[0].ToolCallID != "call-9" || results[0].Output != "stray result" || !results[0].IsError {
		t.Fatalf("unexpected stray tool-result item: %#v", results[0])
	}
}

// TestLoadTurnsFromRolloutUnknownFirstEventUsesEventTimestamp is the DIR-064
// regression test. When a rollout's FIRST event is an unrecognized dot-schema
// event (the exact schema-drift case appendUnknown exists to tolerate), the
// turn it opens must be stamped with the EVENT's own timestamp, not the
// query-time wall clock. Before the fix, appendUnknown called
// ensureTurn("", time.Now()...) so a 2025 session queried in any later year
// carried today's date; because ensureTurn is a no-op once a turn is open,
// every subsequent event in that turn inherited the bogus now(), and
// Normalize emitted it verbatim as the record timestamp — skewing since/until
// filtering and recency sorting.
//
// The assertion is run-time-independent: it pins the year to 2025 (the event's
// year) rather than comparing against time.Now(), so it fails on the old code
// regardless of when the suite runs and stays green after the fix.
func TestLoadTurnsFromRolloutUnknownFirstEventUsesEventTimestamp(t *testing.T) {
	const eventTS = "2025-03-01T00:00:00Z"
	path := filepath.Join(t.TempDir(), "unknown-first-event.jsonl")
	// First line is an unrecognized dot-schema event (contains "." so
	// detectSchemaVersion routes to the new-schema dispatcher, whose default
	// case calls appendUnknown). It carries a 2025 timestamp. The following
	// item.message opens no new turn (ensureTurn is a no-op once one exists),
	// so the whole turn is governed by the timestamp appendUnknown set.
	content := `{"timestamp":"` + eventTS + `","type":"mystery.unknown_event","payload":{"note":"schema drift"}}
{"timestamp":"2025-03-01T00:00:01Z","type":"item.message","payload":{"role":"user","content":"hello"}}
{"timestamp":"2025-03-01T00:00:02Z","type":"turn.completed","payload":{"id":"t-unknown"}}
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	turns, _, err := ParseFile(path, 100)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("expected 1 turn, got %d: %#v", len(turns), turns)
	}
	turn := turns[0]

	// AC: the turn timestamp must be the event's 2025 timestamp, not the
	// current date. Run-time-independent: pin the year to 2025.
	wantTS := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	if !turn.Timestamp.Equal(wantTS) {
		t.Fatalf("turn timestamp = %v (year %d), want event timestamp %v (year 2025); appendUnknown likely used time.Now()",
			turn.Timestamp, turn.Timestamp.Year(), wantTS)
	}
	if turn.Timestamp.Year() != 2025 {
		t.Fatalf("turn timestamp year = %d, want 2025 (run-time-independent)", turn.Timestamp.Year())
	}

	// AC: the unknown Item and its enclosing Turn carry the same event-derived
	// timestamp when the event has one.
	var unknownItems []conversation.Item
	for _, item := range turn.Items {
		if item.Kind == conversation.ItemKindUnknown {
			unknownItems = append(unknownItems, item)
		}
	}
	if len(unknownItems) != 1 {
		t.Fatalf("expected exactly 1 unknown item, got %d: %#v", len(unknownItems), turn.Items)
	}
	if !unknownItems[0].Timestamp.Equal(turn.Timestamp) {
		t.Fatalf("unknown item timestamp = %v, want equal to turn timestamp %v",
			unknownItems[0].Timestamp, turn.Timestamp)
	}

	// AC: the emitted record timestamp equals the event timestamp. Normalize
	// copies turn.Timestamp verbatim into each record's "timestamp" field,
	// which is what since/until filtering and recency sorts consume.
	records := providerrecords.Normalize(conversation.Session{ID: "sess-unknown", Provider: conversation.ProviderCodex}, turns)
	if len(records) == 0 {
		t.Fatalf("expected Normalize to emit at least one record for the turn")
	}
	for _, rec := range records {
		if got, _ := rec["timestamp"].(string); got != eventTS {
			t.Fatalf("record timestamp = %q, want event timestamp %q (run-time-independent)", got, eventTS)
		}
	}
}
