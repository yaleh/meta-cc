package rollout

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yaleh/meta-cc/internal/conversation"
)

// TestLoadTurnsFromRollout0145EventFamilies exercises the Codex 0.145 event
// families absent from earlier fixtures: world_state, compacted,
// tool_search_call, tool_search_output, thread_settings_applied,
// context_compacted, turn_aborted, and session_end. DIR-032 promoted four of
// these (compacted, context_compacted, turn_aborted, session_end) to typed
// handling (see TestLoadTurnsFromRollout0145TypedEventFamilies below), and
// DIR-072 promoted the remaining four (world_state, tool_search_call,
// tool_search_output, thread_settings_applied — see
// TestLoadTurnsFromRollout0145TypedSearchFamilies), so the fixture now
// produces typed items for ALL eight families with no raw passthrough left.
// All eight must never crash parsing, never silently disappear, and never
// interfere with the user/assistant text or tool calls that share their
// turn.
//
// Fixture-refresh procedure: when a newer Codex CLI version changes or
// adds event families, capture a sanitized (no secrets/repo content),
// minimal rollout excerpt showing the new/changed shape, add it under
// tests/fixtures/codex/, and extend this test (or add a new one) to assert
// the parser still produces correct turns and does not drop data. See also
// docs/reference/jsonl-schema.md's "Newer Event Families (Codex 0.145+)"
// section.
func TestLoadTurnsFromRollout0145EventFamilies(t *testing.T) {
	turns, _, err := ParseFile(filepath.Join("..", "..", "..", "..", "tests", "fixtures", "codex", "rollout-legacy-0145-families-sample.jsonl"), 100)
	if err != nil {
		t.Fatalf("0145 families load: %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("expected all events to stay within the single open turn, got %d turns: %#v", len(turns), turns)
	}

	turn := turns[0]
	if turn.UserText != "search the repo for TODOs" {
		t.Fatalf("unexpected user text: %q", turn.UserText)
	}
	if turn.AssistantText != "Found 3 TODOs." {
		t.Fatalf("expected deduped assistant text even with new event families interleaved, got %q", turn.AssistantText)
	}

	// DIR-072: every 0.145 family in the fixture is now typed, so no raw
	// passthrough may remain in Extensions.codex_events (DIR-032 typed
	// compacted/context_compacted/turn_aborted/session_end; DIR-072 typed
	// world_state/tool_search_call/tool_search_output/
	// thread_settings_applied).
	if len(turn.Extensions) != 0 {
		t.Fatalf("expected no raw passthrough events to remain, got extensions: %s", turn.Extensions)
	}
}

// TestLoadTurnsFromRollout0145TypedEventFamilies is the DIR-032 "typed
// status/boundary rather than opaque unknown events" proof for the four
// event families promoted out of raw passthrough: the top-level "compacted"
// event and the event_msg "context_compacted" notification both become
// typed ItemKindCompaction items carrying CompactionBoundary metadata
// (never folded into UserText/AssistantText), "turn_aborted" sets
// TurnStatusAborted, and "session_end" becomes a typed ItemKindSessionEnd
// item.
func TestLoadTurnsFromRollout0145TypedEventFamilies(t *testing.T) {
	turns, _, err := ParseFile(filepath.Join("..", "..", "..", "..", "tests", "fixtures", "codex", "rollout-legacy-0145-families-sample.jsonl"), 100)
	if err != nil {
		t.Fatalf("0145 families load: %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("expected 1 turn, got %d", len(turns))
	}
	turn := turns[0]

	if turn.Status != conversation.TurnStatusAborted {
		t.Fatalf("expected turn_aborted to set TurnStatusAborted, got %q", turn.Status)
	}

	var compactions []conversation.Item
	var sessionEnds []conversation.Item
	for _, item := range turn.Items {
		switch item.Kind {
		case conversation.ItemKindCompaction:
			compactions = append(compactions, item)
		case conversation.ItemKindSessionEnd:
			sessionEnds = append(sessionEnds, item)
		}
	}

	if len(compactions) != 2 {
		t.Fatalf("expected 2 typed compaction items (compacted + context_compacted), got %d: %#v", len(compactions), compactions)
	}
	var sawReason, sawSummary bool
	for _, c := range compactions {
		if c.Compaction == nil {
			t.Fatalf("compaction item missing CompactionBoundary: %#v", c)
		}
		if c.Compaction.Reason == "context_window" {
			sawReason = true
		}
		if c.Compaction.Summary == "Trimmed 4 earlier turns" {
			sawSummary = true
		}
	}
	if !sawReason || !sawSummary {
		t.Fatalf("expected one compaction item with Reason and one with Summary, got %#v", compactions)
	}

	// The compaction summary must never leak into the message projection —
	// otherwise a content query would present replaced/summarized text as
	// if it were an ordinary (and potentially duplicate) assistant message.
	if strings.Contains(turn.AssistantText, "Trimmed 4 earlier turns") {
		t.Fatalf("compaction summary must not be folded into AssistantText, got %q", turn.AssistantText)
	}

	if len(sessionEnds) != 1 || sessionEnds[0].Text != "completed" {
		t.Fatalf("expected 1 typed session_end item with reason %q, got %#v", "completed", sessionEnds)
	}
}

// TestLoadTurnsFromRolloutCompactionDoesNotDuplicateContent is the DIR-032
// compaction-dedup acceptance test (Contract: "Compaction preserves visible
// replacement history and boundary metadata without duplicating superseded
// content"). The fixture has a pre-compaction user/assistant exchange, a
// compaction boundary (event_msg context_compacted + top-level compacted),
// and a post-compaction user/assistant exchange, all within the same turn.
// Both exchanges must survive intact and exactly once each in the
// UserText/AssistantText content projection (the same fields
// query_session_content ultimately reads), and the compaction boundary's
// own summary text must never appear inside that projection — proving a
// content query cannot end up presenting the replaced text and its
// boundary/replacement as if they were both live, duplicate message
// content.
func TestLoadTurnsFromRolloutCompactionDoesNotDuplicateContent(t *testing.T) {
	turns, _, err := ParseFile(filepath.Join("..", "..", "..", "..", "tests", "fixtures", "codex", "rollout-legacy-compaction-boundary-sample.jsonl"), 100)
	if err != nil {
		t.Fatalf("compaction boundary load: %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("expected 1 turn, got %d: %#v", len(turns), turns)
	}
	turn := turns[0]

	wantUser := "What does main.go do?\nNow add a flag."
	if turn.UserText != wantUser {
		t.Fatalf("UserText = %q, want %q (pre- and post-compaction text joined exactly once each)", turn.UserText, wantUser)
	}
	wantAssistant := "It parses CLI args.\nAdded --verbose flag."
	if turn.AssistantText != wantAssistant {
		t.Fatalf("AssistantText = %q, want %q", turn.AssistantText, wantAssistant)
	}

	if strings.Count(turn.UserText, "What does main.go do?") != 1 {
		t.Fatalf("pre-compaction user text duplicated: %q", turn.UserText)
	}
	if strings.Contains(turn.UserText, "Summarized 1 earlier exchange") || strings.Contains(turn.AssistantText, "Summarized 1 earlier exchange") {
		t.Fatalf("compaction summary leaked into message projection: user=%q assistant=%q", turn.UserText, turn.AssistantText)
	}

	// The Item stream itself must retain both pre- and post-compaction
	// message items (the historical record) plus exactly one compaction
	// boundary item in between — nothing collapsed, nothing duplicated.
	var kinds []conversation.ItemKind
	compactionIdx := -1
	for i, item := range turn.Items {
		kinds = append(kinds, item.Kind)
		if item.Kind == conversation.ItemKindCompaction && item.Compaction != nil && item.Compaction.Summary != "" {
			compactionIdx = i
		}
	}
	if compactionIdx == -1 {
		t.Fatalf("expected a compaction item carrying the summary boundary, got items: %#v", kinds)
	}
	var preUser, postUser int
	for i, item := range turn.Items {
		if item.Kind == conversation.ItemKindUserMessage {
			if i < compactionIdx {
				preUser++
			} else {
				postUser++
			}
		}
	}
	if preUser != 1 || postUser != 1 {
		t.Fatalf("expected exactly one pre- and one post-compaction user message item, got pre=%d post=%d (items: %#v)", preUser, postUser, kinds)
	}
}

func TestLoadTurnsFromRolloutTokenCountUsesEventTimestamp(t *testing.T) {
	path := filepath.Join(t.TempDir(), "token-first.jsonl")
	const eventTime = "2026-06-14T06:00:08Z"
	content := `{"timestamp":"` + eventTime + `","type":"event_msg","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":10,"cached_input_tokens":2,"output_tokens":3},"total_token_usage":{"input_tokens":100,"cached_input_tokens":20,"output_tokens":30}}}}` + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	turns, _, err := ParseFile(path, 100)
	if err != nil {
		t.Fatalf("load rollout: %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("expected one token usage turn, got %#v", turns)
	}
	want, _ := time.Parse(time.RFC3339, eventTime)
	if !turns[0].Timestamp.Equal(want) {
		t.Fatalf("token_count timestamp = %s, want %s", turns[0].Timestamp.Format(time.RFC3339), eventTime)
	}
}

// TestLoadTurnsFromRolloutPreservesItemOrderAndPhase is a DIR-028
// regression/acceptance test: a Codex turn with a commentary message, an
// interleaved tool call/result, and a final message must preserve the
// exact encounter order and each assistant message's phase (derived from
// the response_item "channel" field) in the canonical Items stream — not
// just a flattened, phase-less AssistantText string.
func TestLoadTurnsFromRolloutPreservesItemOrderAndPhase(t *testing.T) {
	turns, _, err := ParseFile(filepath.Join("..", "..", "..", "..", "tests", "fixtures", "codex", "rollout-legacy-phased-sample.jsonl"), 100)
	if err != nil {
		t.Fatalf("phased load: %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("expected 1 turn, got %d: %#v", len(turns), turns)
	}
	turn := turns[0]

	wantKinds := []conversation.ItemKind{
		conversation.ItemKindUserMessage,
		conversation.ItemKindAgentMessage,
		conversation.ItemKindToolCall,
		conversation.ItemKindToolResult,
		conversation.ItemKindAgentMessage,
	}
	if len(turn.Items) != len(wantKinds) {
		t.Fatalf("expected %d items in encounter order, got %d: %#v", len(wantKinds), len(turn.Items), turn.Items)
	}
	for i, kind := range wantKinds {
		if turn.Items[i].Kind != kind {
			t.Fatalf("item %d: expected kind %s, got %s (%#v)", i, kind, turn.Items[i].Kind, turn.Items[i])
		}
	}

	if turn.Items[1].Phase != conversation.PhaseCommentary || turn.Items[1].Text != "Investigating the failure..." {
		t.Fatalf("expected commentary phase item, got %#v", turn.Items[1])
	}
	if turn.Items[4].Phase != conversation.PhaseFinal || turn.Items[4].Text != "Fixed the bug." {
		t.Fatalf("expected final phase item, got %#v", turn.Items[4])
	}

	// Tool call/result retain linked identity via ToolCallID, and the turn
	// carries a stable ID.
	if turn.ID != "turn-phased" {
		t.Fatalf("expected stable turn ID, got %q", turn.ID)
	}
	if turn.Items[2].ID != "call-phase-1" || turn.Items[2].ToolCallID != "call-phase-1" {
		t.Fatalf("tool call item missing stable ID: %#v", turn.Items[2])
	}
	if turn.Items[3].ToolCallID != "call-phase-1" || turn.Items[3].Output != "found 2 matches" {
		t.Fatalf("tool result item not paired with call via ToolCallID: %#v", turn.Items[3])
	}

	// The legacy compatibility projection must still be correct: both
	// commentary and final text joined, and exactly one deduped tool call.
	if turn.AssistantText != "Investigating the failure...\nFixed the bug." {
		t.Fatalf("unexpected AssistantText projection: %q", turn.AssistantText)
	}
	if len(turn.ToolCalls) != 1 || turn.ToolCalls[0].Output != "found 2 matches" {
		t.Fatalf("unexpected ToolCalls projection: %#v", turn.ToolCalls)
	}
}

// TestLoadTurnsFromRollout0145EventFamiliesProducesTypedItems extends the
// 0145-event-families coverage (see TestLoadTurnsFromRollout0145EventFamilies
// above) to the item level: DIR-072's four promoted families must each
// produce exactly one typed canonical Item (never a generic ItemKindUnknown),
// and NO event in the fixture may remain as an unknown raw passthrough —
// the item stream classifies every 0.145 family the fixture carries.
// (Unknown items themselves remain fully supported for genuinely
// unrecognized events — see
// TestLoadTurnsFromRolloutUnknownFutureEventsRoundTripAsRaw.)
func TestLoadTurnsFromRollout0145EventFamiliesProducesTypedItems(t *testing.T) {
	turns, _, err := ParseFile(filepath.Join("..", "..", "..", "..", "tests", "fixtures", "codex", "rollout-legacy-0145-families-sample.jsonl"), 100)
	if err != nil {
		t.Fatalf("0145 families load: %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("expected 1 turn, got %d", len(turns))
	}

	kinds := map[conversation.ItemKind]int{}
	for _, item := range turns[0].Items {
		kinds[item.Kind]++
		if item.Kind == conversation.ItemKindUnknown {
			t.Fatalf("no 0145 fixture event may remain an unknown raw passthrough: %#v", item)
		}
		if len(item.Raw) != 0 {
			t.Fatalf("typed items must not embed raw provenance: %#v", item)
		}
	}
	for _, kind := range []conversation.ItemKind{
		conversation.ItemKindWorldState,
		conversation.ItemKindToolSearchCall,
		conversation.ItemKindToolSearchOutput,
		conversation.ItemKindSettingsApplied,
	} {
		if kinds[kind] != 1 {
			t.Fatalf("expected exactly one typed %s item, got %d (kinds: %#v)", kind, kinds[kind], kinds)
		}
	}
}

// TestLoadTurnsFromRollout0145TypedSearchFamilies is the DIR-072 typed-item
// proof for the four promoted families, asserting each item's stable kind,
// source, timestamp, identity, and structured fields: world_state carries
// bounded WorldState metadata; tool_search_call/output correlate via
// ToolCallID; thread_settings_applied exposes setting KEYS only (never
// values). The search pair must never leak into the legacy ToolCalls
// projection (searches are not shell/function tools), and stream order is
// preserved (call before output).
func TestLoadTurnsFromRollout0145TypedSearchFamilies(t *testing.T) {
	turns, _, err := ParseFile(filepath.Join("..", "..", "..", "..", "tests", "fixtures", "codex", "rollout-legacy-0145-families-sample.jsonl"), 100)
	if err != nil {
		t.Fatalf("0145 families load: %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("expected 1 turn, got %d", len(turns))
	}
	turn := turns[0]

	byKind := map[conversation.ItemKind][]int{}
	for i, item := range turn.Items {
		byKind[item.Kind] = append(byKind[item.Kind], i)
	}

	wsIdx := byKind[conversation.ItemKindWorldState]
	if len(wsIdx) != 1 {
		t.Fatalf("expected 1 world_state item, got %d", len(wsIdx))
	}
	ws := turn.Items[wsIdx[0]]
	if ws.WorldState == nil || ws.WorldState.CWD != "/tmp/project" || ws.WorldState.ApprovalPolicy != "on-request" {
		t.Fatalf("world_state metadata not typed/bounded: %#v", ws)
	}
	if ws.Source != "world_state" {
		t.Fatalf("world_state item must record its provenance source: %#v", ws)
	}
	if want := time.Date(2026, 7, 20, 10, 0, 2, 0, time.UTC); !ws.Timestamp.Equal(want) {
		t.Fatalf("world_state timestamp = %v, want %v", ws.Timestamp, want)
	}

	callIdx := byKind[conversation.ItemKindToolSearchCall]
	outIdx := byKind[conversation.ItemKindToolSearchOutput]
	if len(callIdx) != 1 || len(outIdx) != 1 {
		t.Fatalf("expected 1 tool_search_call and 1 tool_search_output item, got %#v", byKind)
	}
	call, output := turn.Items[callIdx[0]], turn.Items[outIdx[0]]
	if call.ID != "call-search-1" || call.ToolCallID != "call-search-1" || call.ToolName != "repo_search" {
		t.Fatalf("tool_search_call identity not typed: %#v", call)
	}
	if string(call.Input) != `{"query":"TODO"}` {
		t.Fatalf("tool_search_call input not retained: %s", call.Input)
	}
	if output.ToolCallID != call.ToolCallID {
		t.Fatalf("tool_search_output must correlate with its call via ToolCallID: call=%#v output=%#v", call, output)
	}
	if output.Output != "3 matches found" || output.IsError {
		t.Fatalf("tool_search_output fields wrong: %#v", output)
	}
	if callIdx[0] >= outIdx[0] {
		t.Fatalf("stream order not preserved: call at %d, output at %d", callIdx[0], outIdx[0])
	}
	// The search pair must never be confused with shell/function tools: the
	// legacy ToolCalls projection (what tool stats and normalized tool_use
	// records consume) must stay empty for this turn.
	if len(turn.ToolCalls) != 0 {
		t.Fatalf("tool searches must not leak into the legacy ToolCalls projection: %#v", turn.ToolCalls)
	}

	setIdx := byKind[conversation.ItemKindSettingsApplied]
	if len(setIdx) != 1 {
		t.Fatalf("expected 1 settings_applied item, got %d", len(setIdx))
	}
	settings := turn.Items[setIdx[0]]
	if settings.Settings == nil || settings.Source != "event_msg" {
		t.Fatalf("settings item not typed with provenance: %#v", settings)
	}
	wantKeys := []string{"approval_policy", "model"}
	if len(settings.Settings.Keys) != 2 || settings.Settings.Keys[0] != wantKeys[0] || settings.Settings.Keys[1] != wantKeys[1] {
		t.Fatalf("settings keys must be sorted and value-free: %#v", settings.Settings)
	}
}
