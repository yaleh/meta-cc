package conversation

import (
	"encoding/json"
	"testing"
	"time"
)

// TestProjectLegacyFields exercises the single shared Items->legacy-field
// projection used by both Codex backends (rollout/files and app_server).
// Before this function existed each backend carried its own copy; the two
// bodies had to stay byte-for-byte equivalent by convention only.
func TestProjectLegacyFields(t *testing.T) {
	now := time.Unix(1700000000, 0).UTC()
	turn := Turn{
		ID: "turn-1",
		Items: []Item{
			{Kind: ItemKindUserMessage, Role: "user", Text: "first", Timestamp: now},
			{Kind: ItemKindAgentMessage, Role: "assistant", Text: "thinking", Timestamp: now},
			{Kind: ItemKindToolCall, ID: "call-1", ToolCallID: "call-1", ToolName: "exec_command", Input: json.RawMessage(`{"cmd":"pwd"}`), Timestamp: now},
			{Kind: ItemKindToolResult, ToolCallID: "call-1", Output: "/tmp", Timestamp: now},
			{Kind: ItemKindUserMessage, Role: "user", Text: "second", Timestamp: now},
			{Kind: ItemKindAgentMessage, Role: "assistant", Text: "done", Timestamp: now},
		},
	}

	ProjectLegacyFields(&turn)

	if turn.UserText != "first\nsecond" {
		t.Fatalf("UserText = %q, want %q", turn.UserText, "first\nsecond")
	}
	if turn.AssistantText != "thinking\ndone" {
		t.Fatalf("AssistantText = %q, want %q", turn.AssistantText, "thinking\ndone")
	}
	if len(turn.ToolCalls) != 1 {
		t.Fatalf("ToolCalls = %#v, want 1 call", turn.ToolCalls)
	}
	got := turn.ToolCalls[0]
	if got.ID != "call-1" || got.Name != "exec_command" || got.Output != "/tmp" || got.IsError {
		t.Fatalf("ToolCall = %#v, want call-1/exec_command/output=/tmp/isError=false", got)
	}
	if string(got.Input) != `{"cmd":"pwd"}` {
		t.Fatalf("ToolCall.Input = %s, want {\"cmd\":\"pwd\"}", got.Input)
	}
}

// TestProjectLegacyFieldsPairsResultsByToolCallID proves a tool result is only
// folded into the call with the same ToolCallID, and that a result with no
// matching call is ignored rather than materializing a phantom call.
func TestProjectLegacyFieldsPairsResultsByToolCallID(t *testing.T) {
	now := time.Unix(1700000000, 0).UTC()
	turn := Turn{
		Items: []Item{
			{Kind: ItemKindToolCall, ToolCallID: "a", ToolName: "one", Timestamp: now},
			{Kind: ItemKindToolResult, ToolCallID: "missing", Output: "orphan", Timestamp: now},
			{Kind: ItemKindToolCall, ToolCallID: "b", ToolName: "two", Timestamp: now},
			{Kind: ItemKindToolResult, ToolCallID: "b", Output: "two-output", IsError: true, Timestamp: now},
			{Kind: ItemKindToolResult, ToolCallID: "a", Output: "a-output", Timestamp: now},
		},
	}

	ProjectLegacyFields(&turn)

	if len(turn.ToolCalls) != 2 {
		t.Fatalf("ToolCalls = %#v, want 2", turn.ToolCalls)
	}
	if turn.ToolCalls[0].Output != "a-output" || turn.ToolCalls[0].IsError {
		t.Fatalf("call a = %#v, want a-output/isError=false", turn.ToolCalls[0])
	}
	if turn.ToolCalls[1].Output != "two-output" || !turn.ToolCalls[1].IsError {
		t.Fatalf("call b = %#v, want two-output/isError=true", turn.ToolCalls[1])
	}
}

// TestProjectLegacyFieldsExcludesSearchAndMetadataItems is the DIR-072
// no-duplication proof for the shared projection: search-shaped and typed
// metadata item kinds must never leak into ToolCalls or message text, so a
// turn carrying them can never duplicate them as legacy tool_use content.
func TestProjectLegacyFieldsExcludesSearchAndMetadataItems(t *testing.T) {
	now := time.Unix(1700000000, 0).UTC()
	turn := Turn{
		ID:        "turn-1",
		Timestamp: now,
		Items: []Item{
			{Kind: ItemKindWorldState, WorldState: &WorldState{CWD: "/tmp"}, Timestamp: now},
			{Kind: ItemKindToolSearchCall, ID: "s1", ToolCallID: "s1", ToolName: "repo_search", Input: json.RawMessage(`{"query":"x"}`), Timestamp: now},
			{Kind: ItemKindToolSearchOutput, ToolCallID: "s1", Output: "1 match", Timestamp: now},
			{Kind: ItemKindSettingsApplied, Settings: &SettingsApplied{Keys: []string{"model"}}, Timestamp: now},
			{Kind: ItemKindWebSearch, Query: "golang generics", Timestamp: now},
		},
	}

	ProjectLegacyFields(&turn)

	if len(turn.ToolCalls) != 0 {
		t.Fatalf("search/web-search/metadata items must not duplicate into ToolCalls: %#v", turn.ToolCalls)
	}
	if turn.UserText != "" || turn.AssistantText != "" {
		t.Fatalf("metadata items must not leak into message projections: user=%q assistant=%q", turn.UserText, turn.AssistantText)
	}
}

// TestProjectLegacyFieldsPreservesPreExistingText pins the historical
// behavior both copies shared: the projection only overwrites UserText /
// AssistantText when the Item stream actually carries a message of that
// role, so a turn whose text was populated from a non-Item channel keeps it.
func TestProjectLegacyFieldsPreservesPreExistingText(t *testing.T) {
	now := time.Unix(1700000000, 0).UTC()
	turn := Turn{
		UserText:      "from-legacy-channel",
		AssistantText: "from-legacy-channel-too",
		Items: []Item{
			{Kind: ItemKindToolCall, ToolCallID: "c1", ToolName: "x", Timestamp: now},
		},
	}

	ProjectLegacyFields(&turn)

	if turn.UserText != "from-legacy-channel" || turn.AssistantText != "from-legacy-channel-too" {
		t.Fatalf("pre-existing text was clobbered: user=%q assistant=%q", turn.UserText, turn.AssistantText)
	}
}
