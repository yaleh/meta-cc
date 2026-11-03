package rollout

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yaleh/meta-cc/internal/conversation"
)

// TestLoadTurnsFromRolloutToolSearchSurfacesFailures is the DIR-072
// correlation/failure proof: two search calls, one succeeding (status
// completed) and one failing (status failed + error string), must each pair
// with their output via ToolCallID, the failure must surface through
// IsError/Status/Output (error text standing in for absent output), and the
// search pair must never be confused with the shell/function tool call that
// shares the turn — the legacy ToolCalls projection contains ONLY the
// function call.
func TestLoadTurnsFromRolloutToolSearchSurfacesFailures(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tool-search-failures.jsonl")
	content := `{"timestamp":"2026-07-21T08:00:00Z","type":"session_meta","payload":{"id":"sess-sf","cwd":"/tmp/project"}}
{"timestamp":"2026-07-21T08:00:01Z","type":"turn_context","payload":{"turn_id":"turn-sf"}}
{"timestamp":"2026-07-21T08:00:02Z","type":"response_item","payload":{"type":"tool_search_call","call_id":"call-ok","name":"repo_search","arguments":"{\"query\":\"a\"}"}}
{"timestamp":"2026-07-21T08:00:03Z","type":"response_item","payload":{"type":"tool_search_output","call_id":"call-ok","output":"1 match","status":"completed"}}
{"timestamp":"2026-07-21T08:00:04Z","type":"response_item","payload":{"type":"tool_search_call","call_id":"call-bad","name":"web_search","arguments":"{\"query\":\"b\"}"}}
{"timestamp":"2026-07-21T08:00:05Z","type":"response_item","payload":{"type":"tool_search_output","call_id":"call-bad","status":"failed","error":"search backend unavailable"}}
{"timestamp":"2026-07-21T08:00:06Z","type":"response_item","payload":{"type":"function_call","name":"shell","call_id":"call-sh","arguments":"{\"cmd\":\"ls\"}"}}
{"timestamp":"2026-07-21T08:00:07Z","type":"response_item","payload":{"type":"function_call_output","call_id":"call-sh","output":"file.txt"}}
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

	var calls, outputs []conversation.Item
	for _, item := range turn.Items {
		switch item.Kind {
		case conversation.ItemKindToolSearchCall:
			calls = append(calls, item)
		case conversation.ItemKindToolSearchOutput:
			outputs = append(outputs, item)
		}
	}
	if len(calls) != 2 || len(outputs) != 2 {
		t.Fatalf("expected 2 search calls and 2 search outputs, got %d/%d", len(calls), len(outputs))
	}
	byID := map[string]conversation.Item{}
	for _, output := range outputs {
		byID[output.ToolCallID] = output
	}
	ok := byID["call-ok"]
	if ok.Output != "1 match" || ok.IsError || ok.Status != conversation.StatusCompleted {
		t.Fatalf("successful search output wrong: %#v", ok)
	}
	bad := byID["call-bad"]
	if !bad.IsError || bad.Status != conversation.StatusFailed || bad.Output != "search backend unavailable" {
		t.Fatalf("failed search output must surface error via IsError/Status/Output: %#v", bad)
	}

	// Searches are not shell/function tools: the legacy projection must
	// carry ONLY the function call (no duplication, no conflation).
	if len(turn.ToolCalls) != 1 || turn.ToolCalls[0].Name != "shell" || turn.ToolCalls[0].Output != "file.txt" {
		t.Fatalf("legacy ToolCalls must contain only the function call: %#v", turn.ToolCalls)
	}
}

// TestLoadTurnsFromRolloutWorldStateAndSettingsBounded is the DIR-072
// size/privacy proof: an oversized world_state value is capped (never
// embedded in full), unknown/huge world_state fields and sensitive settings
// VALUES never appear anywhere in the marshaled turn, while settings KEYS
// remain available for filtering. The full payloads survive only through
// explicit raw access to the source rollout file.
func TestLoadTurnsFromRolloutWorldStateAndSettingsBounded(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bounded-payloads.jsonl")
	bigCWD := strings.Repeat("x", 5000)
	content := `{"timestamp":"2026-07-22T09:00:00Z","type":"session_meta","payload":{"id":"sess-bd","cwd":"/tmp/project"}}
{"timestamp":"2026-07-22T09:00:01Z","type":"turn_context","payload":{"turn_id":"turn-bd"}}
{"timestamp":"2026-07-22T09:00:02Z","type":"world_state","payload":{"cwd":"` + bigCWD + `","approval_policy":"never","env":{"TOKEN":"huge-environment-secret"}}}
{"timestamp":"2026-07-22T09:00:03Z","type":"event_msg","payload":{"type":"thread_settings_applied","settings":{"model":"\"gpt-5\"","api_key":"\"sk-live-abc123secret\""}}}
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

	var ws, settings *conversation.Item
	for i := range turn.Items {
		switch turn.Items[i].Kind {
		case conversation.ItemKindWorldState:
			ws = &turn.Items[i]
		case conversation.ItemKindSettingsApplied:
			settings = &turn.Items[i]
		}
	}
	if ws == nil || ws.WorldState == nil {
		t.Fatalf("missing typed world_state item: %#v", turn.Items)
	}
	// conversation.maxWorldStateValueLen == 512: the oversized cwd is
	// capped, the short approval_policy survives.
	if len(ws.WorldState.CWD) != 512 {
		t.Fatalf("world_state cwd must be capped at 512 bytes, got %d", len(ws.WorldState.CWD))
	}
	if ws.WorldState.ApprovalPolicy != "never" {
		t.Fatalf("ordinary world_state field lost: %#v", ws.WorldState)
	}
	if settings == nil || settings.Settings == nil {
		t.Fatalf("missing typed settings item: %#v", turn.Items)
	}
	if len(settings.Settings.Keys) != 2 || settings.Settings.Keys[0] != "api_key" || settings.Settings.Keys[1] != "model" {
		t.Fatalf("settings keys must be retained (sorted): %#v", settings.Settings)
	}

	// Nothing sensitive or oversized may leak into the canonical turn:
	// marshal it the way downstream consumers see it and assert the secret
	// values, the unbounded cwd bytes, and the unknown env payload are all
	// absent.
	data, err := json.Marshal(turn)
	if err != nil {
		t.Fatalf("marshal turn: %v", err)
	}
	for _, leaked := range []string{"sk-live-abc123secret", "huge-environment-secret", bigCWD} {
		if strings.Contains(string(data), leaked) {
			t.Fatalf("sensitive/oversized payload leaked into the typed turn: %q", leaked)
		}
	}
}

// TestLoadTurnsFromRolloutUnknownFutureEventsRoundTripAsRaw is the DIR-072
// forward-compatibility proof: events from families the parser does NOT
// recognize (simulated future top-level, event_msg, and response_item
// shapes) must still survive as capped ItemKindUnknown items with raw
// provenance AND in the legacy Extensions.codex_events bag — promoting the
// four known families must not regress the unknown passthrough. A known
// typed family interleaved with them still classifies correctly.
func TestLoadTurnsFromRolloutUnknownFutureEventsRoundTripAsRaw(t *testing.T) {
	path := filepath.Join(t.TempDir(), "future-events.jsonl")
	content := `{"timestamp":"2027-01-01T00:00:00Z","type":"session_meta","payload":{"id":"sess-fut","cwd":"/tmp/project"}}
{"timestamp":"2027-01-01T00:00:01Z","type":"turn_context","payload":{"turn_id":"turn-fut"}}
{"timestamp":"2027-01-01T00:00:02Z","type":"quantum_state","payload":{"superposition":true}}
{"timestamp":"2027-01-01T00:00:03Z","type":"event_msg","payload":{"type":"future_notification","note":"not yet modeled"}}
{"timestamp":"2027-01-01T00:00:04Z","type":"response_item","payload":{"type":"hologram_call","call_id":"call-h"}}
{"timestamp":"2027-01-01T00:00:05Z","type":"world_state","payload":{"cwd":"/tmp/project","approval_policy":"never"}}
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

	var unknown, typed int
	for _, item := range turn.Items {
		if item.Kind == conversation.ItemKindUnknown {
			unknown++
			if len(item.Raw) == 0 {
				t.Fatalf("unknown item must retain raw provenance: %#v", item)
			}
			if item.RawTruncated {
				t.Fatalf("small future events must not be truncated: %#v", item)
			}
			continue
		}
		if item.Kind == conversation.ItemKindWorldState {
			typed++
		}
	}
	if unknown != 3 {
		t.Fatalf("expected 3 unknown passthrough items for the future families, got %d", unknown)
	}
	if typed != 1 {
		t.Fatalf("known family interleaved with unknown events must still classify, got %d typed world_state items", typed)
	}

	var ext struct {
		CodexEvents []json.RawMessage `json:"codex_events"`
	}
	if err := json.Unmarshal(turn.Extensions, &ext); err != nil {
		t.Fatalf("unmarshal extensions: %v", err)
	}
	if len(ext.CodexEvents) != 3 {
		t.Fatalf("future events must also round-trip via Extensions.codex_events, got %d", len(ext.CodexEvents))
	}
}
