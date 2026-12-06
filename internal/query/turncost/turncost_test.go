package turncost

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/yaleh/meta-cc/internal/types"
)

func ts(s string) string { return s }

func textBlock(text string) types.ContentBlock {
	return types.ContentBlock{Type: "text", Text: text}
}

func toolUseBlock(id, name string, input map[string]interface{}) types.ContentBlock {
	return types.ContentBlock{Type: "tool_use", ToolUse: &types.ToolUse{ID: id, Name: name, Input: input}}
}

func toolResultBlock(id string) types.ContentBlock {
	return types.ContentBlock{Type: "tool_result", ToolResult: &types.ToolResult{ToolUseID: id}}
}

func userPrompt(uuid, timestamp, text string) types.SessionEntry {
	return types.SessionEntry{
		Type:      "user",
		UUID:      uuid,
		Timestamp: timestamp,
		Message:   &types.Message{Role: "user", Content: []types.ContentBlock{textBlock(text)}},
	}
}

func assistant(uuid, parent, timestamp string, usage map[string]interface{}, blocks ...types.ContentBlock) types.SessionEntry {
	return types.SessionEntry{
		Type:       "assistant",
		UUID:       uuid,
		ParentUUID: parent,
		Timestamp:  timestamp,
		Message:    &types.Message{Role: "assistant", Content: blocks, Usage: usage},
	}
}

func findTurn(t *testing.T, result Result, uuid string) TurnCost {
	t.Helper()
	for _, row := range result.Turns {
		if row.UUID == uuid {
			return row
		}
	}
	t.Fatalf("no turn row for uuid %q (got %d rows)", uuid, len(result.Turns))
	return TurnCost{}
}

// AC3: a turn with no tool calls reports tool_counts:{} and a measured
// user-to-next-user wall time, with model_ms not-measured.
func TestProject_NoToolCallsMeasuresWallTime(t *testing.T) {
	entries := []types.SessionEntry{
		userPrompt("u1", "2026-01-01T00:00:00Z", "first"),
		assistant("a1", "u1", "2026-01-01T00:00:10Z",
			map[string]interface{}{"output_tokens": float64(5), "cache_read_input_tokens": float64(100)},
			textBlock("done")),
		userPrompt("u2", "2026-01-01T00:00:30Z", "second"),
		assistant("a2", "u2", "2026-01-01T00:00:40Z",
			map[string]interface{}{"output_tokens": float64(0)},
			textBlock("done again")),
	}

	result := Project("s1", entries, Options{})
	if len(result.Turns) != 2 {
		t.Fatalf("expected 2 assistant turns, got %d", len(result.Turns))
	}
	if result.ModelMS != ModelNotMeasured {
		t.Fatalf("session model_ms = %q, want %q", result.ModelMS, ModelNotMeasured)
	}

	first := findTurn(t, result, "a1")
	if first.UserTS != "2026-01-01T00:00:00Z" {
		t.Errorf("user_ts = %v, want 2026-01-01T00:00:00Z", first.UserTS)
	}
	if first.NextUserTS != "2026-01-01T00:00:30Z" {
		t.Errorf("next_user_ts = %v, want 2026-01-01T00:00:30Z", first.NextUserTS)
	}
	if first.WallTimeMS != int64(30000) {
		t.Errorf("wall_time_ms = %v, want 30000", first.WallTimeMS)
	}
	if first.ModelMS != ModelNotMeasured {
		t.Errorf("model_ms = %q, want %q", first.ModelMS, ModelNotMeasured)
	}
	if len(first.ToolCounts) != 0 {
		t.Errorf("tool_counts = %v, want empty map", first.ToolCounts)
	}
	if first.FirstToolTS != NotEvaluated || first.LastToolTS != NotEvaluated {
		t.Errorf("tool timestamps = %v/%v, want NOT-EVALUATED", first.FirstToolTS, first.LastToolTS)
	}
	if first.OutputTokens != int64(5) {
		t.Errorf("output_tokens = %v, want 5", first.OutputTokens)
	}
	if first.CacheRead != int64(100) {
		t.Errorf("cache_read = %v, want 100", first.CacheRead)
	}

	last := findTurn(t, result, "a2")
	if last.NextUserTS != NotEvaluated {
		t.Errorf("trailing turn next_user_ts = %v, want NOT-EVALUATED", last.NextUserTS)
	}
	if last.WallTimeMS != NotEvaluated {
		t.Errorf("trailing turn wall_time_ms = %v, want NOT-EVALUATED", last.WallTimeMS)
	}
	if last.CacheRead != NotEvaluated {
		t.Errorf("missing cache_read = %v, want NOT-EVALUATED (not 0)", last.CacheRead)
	}
	if last.OutputTokens != int64(0) {
		t.Errorf("measured zero output_tokens = %v, want 0", last.OutputTokens)
	}
}

// AC2: three identical git status calls produce one group with count 3 and
// the first raw command as the example.
func TestProject_ThreeIdenticalGitStatusGroupsOnce(t *testing.T) {
	entries := []types.SessionEntry{
		userPrompt("u1", "2026-01-01T00:00:00Z", "check"),
		assistant("a1", "u1", "2026-01-01T00:00:05Z", nil,
			toolUseBlock("t1", "Bash", map[string]interface{}{"command": "git status"}),
			toolUseBlock("t2", "Bash", map[string]interface{}{"command": "git status"}),
			toolUseBlock("t3", "Bash", map[string]interface{}{"command": "git status"}),
		),
	}

	result := Project("s1", entries, Options{})
	row := findTurn(t, result, "a1")
	if row.ToolCounts["Bash"] != 3 {
		t.Fatalf("tool_counts[Bash] = %d, want 3 (%v)", row.ToolCounts["Bash"], row.ToolCounts)
	}
	if len(row.DuplicateCommandGroups) != 1 {
		t.Fatalf("duplicate groups = %#v, want exactly one", row.DuplicateCommandGroups)
	}
	group := row.DuplicateCommandGroups[0]
	if group.Count != 3 || group.Normalized != "git status" || group.Example != "git status" {
		t.Fatalf("group = %#v, want {git status 3 git status}", group)
	}

	if len(result.SessionDuplicateCommandGroups) != 1 || result.SessionDuplicateCommandGroups[0].Count != 3 {
		t.Fatalf("session-level groups = %#v, want one group of 3", result.SessionDuplicateCommandGroups)
	}
}

// Duplicates spread across turns are visible at the session level even though
// no single turn repeats a command.
func TestProject_SessionLevelGroupsSpanTurns(t *testing.T) {
	entries := []types.SessionEntry{
		userPrompt("u1", "2026-01-01T00:00:00Z", "check"),
		assistant("a1", "u1", "2026-01-01T00:00:05Z", nil,
			toolUseBlock("t1", "Bash", map[string]interface{}{"command": "git status"})),
		assistant("a2", "u1", "2026-01-01T00:01:05Z", nil,
			toolUseBlock("t2", "Bash", map[string]interface{}{"command": "git status"})),
	}

	result := Project("s1", entries, Options{})
	for _, row := range result.Turns {
		if len(row.DuplicateCommandGroups) != 0 {
			t.Errorf("turn %s should have no within-turn duplicate, got %#v", row.UUID, row.DuplicateCommandGroups)
		}
	}
	if len(result.SessionDuplicateCommandGroups) != 1 || result.SessionDuplicateCommandGroups[0].Count != 2 {
		t.Fatalf("session groups = %#v, want one group of 2", result.SessionDuplicateCommandGroups)
	}
}

// Normalization removes paths, timestamps, pids, and run ids before grouping.
func TestNormalizeCommand_StripsVolatileValues(t *testing.T) {
	cases := []struct{ raw, want string }{
		{"cat /tmp/a.txt", "cat <path>"},
		{"cat /home/yale/work/b.txt", "cat <path>"},
		{"cat ./relative/c.txt", "cat <path>"},
		{"sleep 5 --since=2026-01-01T00:00:00Z", "sleep 5 --since=<ts>"},
		{"kill -9 pid=4242", "kill -9 pid=<pid>"},
		{"grep -n foo 2026-01-01T00:00:00Z --run-id=wf_ab12cd34ef", "grep -n foo <ts> --run-id=<runid>"},
		{"status --run-id wf_ab12cd34ef", "status --run-id=<runid>"},
		{"git   status ", "git status"},
	}
	for _, tc := range cases {
		if got := NormalizeCommand(tc.raw); got != tc.want {
			t.Errorf("NormalizeCommand(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}

	// Path variants of the same logical command must collapse.
	variants := []string{
		"cat /tmp/a.txt",
		"cat /home/yale/work/b.txt",
		"cat ./c.txt",
	}
	groups := buildGroups(variants)
	if len(groups) != 1 || groups[0].Count != 3 {
		t.Fatalf("normalized variants did not collapse: %#v", groups)
	}
	if groups[0].Example != "cat /tmp/a.txt" {
		t.Fatalf("example = %q, want first raw command", groups[0].Example)
	}
}

// Missing timestamps are reported as NOT-EVALUATED, never as zero/epoch.
func TestProject_MissingTimestampsNotEvaluated(t *testing.T) {
	entries := []types.SessionEntry{
		userPrompt("u1", "", "no timestamp"),
		assistant("a1", "u1", "", map[string]interface{}{}, textBlock("x")),
	}

	result := Project("s1", entries, Options{})
	row := findTurn(t, result, "a1")
	for name, value := range map[string]interface{}{
		"user_ts":      row.UserTS,
		"next_user_ts": row.NextUserTS,
		"wall_time_ms": row.WallTimeMS,
	} {
		if value != NotEvaluated {
			t.Errorf("%s = %v, want NOT-EVALUATED", name, value)
		}
	}
}

// A turn whose only calls are server tools (no shell command) counts the tool
// but produces no command fingerprint.
func TestProject_ServerToolOnlyTurn(t *testing.T) {
	entries := []types.SessionEntry{
		userPrompt("u1", "2026-01-01T00:00:00Z", "stats"),
		assistant("a1", "u1", "2026-01-01T00:00:05Z", nil,
			toolUseBlock("t1", "mcp__plugin_meta-cc_meta-cc__get_session_stats", map[string]interface{}{"scope": "project"})),
		types.SessionEntry{
			Type: "user", UUID: "r1", ParentUUID: "a1", Timestamp: "2026-01-01T00:00:07Z",
			Message: &types.Message{Role: "user", Content: []types.ContentBlock{toolResultBlock("t1")}},
		},
	}

	result := Project("s1", entries, Options{})
	row := findTurn(t, result, "a1")
	if row.ToolCounts["mcp__plugin_meta-cc_meta-cc__get_session_stats"] != 1 {
		t.Fatalf("tool_counts = %v, want the server tool counted once", row.ToolCounts)
	}
	if len(row.DuplicateCommandGroups) != 0 {
		t.Errorf("server tool should not produce a command group: %#v", row.DuplicateCommandGroups)
	}
	if row.FirstToolTS != "2026-01-01T00:00:05Z" {
		t.Errorf("first_tool_ts = %v, want assistant timestamp", row.FirstToolTS)
	}
	if row.LastToolTS != "2026-01-01T00:00:07Z" {
		t.Errorf("last_tool_ts = %v, want tool_result timestamp", row.LastToolTS)
	}
}

// The time window is inclusive of since and exclusive of until, and is applied
// to the turn's user timestamp.
func TestProject_TimeWindow(t *testing.T) {
	entries := []types.SessionEntry{
		userPrompt("u1", "2026-01-01T00:00:00Z", "before"),
		assistant("a1", "u1", "2026-01-01T00:00:10Z", nil, textBlock("x")),
		userPrompt("u2", "2026-01-01T01:00:00Z", "inside"),
		assistant("a2", "u2", "2026-01-01T01:00:10Z", nil, textBlock("y")),
		userPrompt("u3", "2026-01-01T02:00:00Z", "after"),
		assistant("a3", "u3", "2026-01-01T02:00:10Z", nil, textBlock("z")),
	}
	since := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
	until := time.Date(2026, 1, 1, 2, 0, 0, 0, time.UTC)

	result := Project("s1", entries, Options{Since: &since, Until: &until})
	if len(result.Turns) != 1 || result.Turns[0].UUID != "a2" {
		t.Fatalf("windowed turns = %#v, want only a2", result.Turns)
	}
}

// The row JSON carries every documented key, uses the string marker for
// missing values, and serializes an empty tool_counts as {} (not null).
func TestProject_ResultJSONShape(t *testing.T) {
	entries := []types.SessionEntry{
		userPrompt("u1", "2026-01-01T00:00:00Z", "hi"),
		assistant("a1", "u1", "2026-01-01T00:00:10Z", nil, textBlock("x")),
	}
	blob, err := json.Marshal(Project("s1", entries, Options{}))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded struct {
		ModelMS string                   `json:"model_ms"`
		Turns   []map[string]interface{} `json:"turns"`
	}
	if err := json.Unmarshal(blob, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.ModelMS != "not-measured" {
		t.Errorf("model_ms = %q", decoded.ModelMS)
	}
	row := decoded.Turns[0]
	for _, key := range []string{
		"user_ts", "first_tool_ts", "last_tool_ts", "next_user_ts", "wall_time_ms",
		"tool_counts", "duplicate_command_groups", "output_tokens", "cache_read", "model_ms",
	} {
		if _, ok := row[key]; !ok {
			t.Errorf("row missing key %q: %v", key, row)
		}
	}
	if counts, ok := row["tool_counts"].(map[string]interface{}); !ok || len(counts) != 0 {
		t.Errorf("tool_counts = %#v, want {}", row["tool_counts"])
	}
	if groups, ok := row["duplicate_command_groups"].([]interface{}); !ok || len(groups) != 0 {
		t.Errorf("duplicate_command_groups = %#v, want []", row["duplicate_command_groups"])
	}
	if row["model_ms"] != "not-measured" {
		t.Errorf("row model_ms = %v", row["model_ms"])
	}
}
