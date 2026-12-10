package agy

// Fixture-driven tests for the agy provider/locator/parser. They consume the
// committed JSONL fixtures under tests/fixtures/agy by copying them into a
// temporary contract-confirmed store, so the bytes the provider parses are the
// same bytes a reviewer can inspect in the repository. See README.md there for
// provenance, authorization, and redaction notes.

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/locator"
)

// readAgyFixture returns the raw bytes of one committed fixture file.
func readAgyFixture(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(fixtureDir, name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	if strings.TrimSpace(string(raw)) == "" {
		t.Fatalf("fixture %s is empty", name)
	}
	return string(raw)
}

// installAgyFixture copies a committed fixture into the contract-confirmed
// transcript location for id under root, and returns the installed path.
func installAgyFixture(t *testing.T, root, id, name string) string {
	t.Helper()
	return writeTranscript(t, root, id, readAgyFixture(t, name))
}

func TestFixtureSessionBasicParsesMultiTurn(t *testing.T) {
	root := t.TempDir()
	const id = "fixture-basic"
	installAgyFixture(t, root, id, "session-basic.jsonl")

	p := NewProvider(locator.NewAgyLocatorAt(root), "")
	turns, err := p.LoadTurns(context.Background(), id)
	if err != nil {
		t.Fatalf("LoadTurns(): %v", err)
	}
	if len(turns) != 2 {
		t.Fatalf("turns = %d, want 2: %#v", len(turns), turns)
	}

	first, second := turns[0], turns[1]
	if first.UserText != "Summarize the release notes for the fixture." {
		t.Errorf("turn 0 user text = %q", first.UserText)
	}
	if first.AssistantText != "Release 1.5.28 adds configurable tool discovery and fixes two parser bugs." {
		t.Errorf("turn 0 assistant text = %q", first.AssistantText)
	}
	if first.Status != conversation.TurnStatusCompleted {
		t.Errorf("turn 0 status = %q, want completed", first.Status)
	}
	if len(first.ToolCalls) != 0 {
		t.Errorf("turn 0 tool calls = %#v, want none", first.ToolCalls)
	}

	var kinds []conversation.ItemKind
	for _, item := range first.Items {
		kinds = append(kinds, item.Kind)
	}
	wantKinds := []conversation.ItemKind{
		conversation.ItemKindUserMessage,
		conversation.ItemKindReasoning,
		conversation.ItemKindAgentMessage,
		conversation.ItemKindAgentMessage, // SYSTEM_MESSAGE commentary
	}
	if len(kinds) != len(wantKinds) {
		t.Fatalf("turn 0 item kinds = %v, want %v", kinds, wantKinds)
	}
	for i := range wantKinds {
		if kinds[i] != wantKinds[i] {
			t.Fatalf("turn 0 item kinds = %v, want %v", kinds, wantKinds)
		}
	}

	if second.UserText != "Thanks. Keep it to one sentence from now on." {
		t.Errorf("turn 1 user text = %q", second.UserText)
	}
	if second.AssistantText != "Understood." {
		t.Errorf("turn 1 assistant text = %q", second.AssistantText)
	}
	if second.Status != conversation.TurnStatusCompleted {
		t.Errorf("turn 1 status = %q, want completed", second.Status)
	}
}

func TestFixtureSessionToolsParsesCallsAndResults(t *testing.T) {
	root := t.TempDir()
	const id = "fixture-tools"
	installAgyFixture(t, root, id, "session-tools.jsonl")

	p := NewProvider(locator.NewAgyLocatorAt(root), "")
	turns, err := p.LoadTurns(context.Background(), id)
	if err != nil {
		t.Fatalf("LoadTurns(): %v", err)
	}
	if len(turns) != 2 {
		t.Fatalf("turns = %d, want 2: %#v", len(turns), turns)
	}

	// Successful call: an object-shaped args value is passed through, and the
	// following GENERIC row is paired with the pending call.
	first := turns[0]
	if len(first.ToolCalls) != 1 {
		t.Fatalf("turn 0 tool calls = %#v, want one", first.ToolCalls)
	}
	call := first.ToolCalls[0]
	if call.Name != "list_directory" {
		t.Errorf("turn 0 tool name = %q", call.Name)
	}
	if string(call.Input) != `{"path":"."}` {
		t.Errorf("turn 0 tool input = %s", call.Input)
	}
	if call.Output != "README.md\nnotes.txt" || call.IsError {
		t.Errorf("turn 0 tool result = %q isError=%v", call.Output, call.IsError)
	}

	// Failed call: the contract notes string args may be JSON-quoted; the
	// provider unwraps the quoted object, and the ERROR status/GENERIC result
	// mark the call and turn failed instead of silently succeeding.
	second := turns[1]
	if len(second.ToolCalls) != 1 {
		t.Fatalf("turn 1 tool calls = %#v, want one", second.ToolCalls)
	}
	failed := second.ToolCalls[0]
	if failed.Name != "read_file" {
		t.Errorf("turn 1 tool name = %q", failed.Name)
	}
	if string(failed.Input) != `{"path":"notes.txt"}` {
		t.Errorf("turn 1 quoted tool args = %s, want the unwrapped object", failed.Input)
	}
	if failed.Output != "notes.txt: permission denied" || !failed.IsError {
		t.Errorf("turn 1 tool result = %q isError=%v, want a failed result", failed.Output, failed.IsError)
	}
	if second.Status != conversation.TurnStatusFailed {
		t.Errorf("turn 1 status = %q, want failed", second.Status)
	}

	var sawErrorItem, sawToolResult bool
	for _, item := range second.Items {
		switch item.Kind {
		case conversation.ItemKindToolResult:
			sawToolResult = item.IsError
		case conversation.ItemKindAgentMessage:
			if item.IsError && strings.Contains(item.Text, "permission denied") {
				sawErrorItem = true
			}
		}
	}
	if !sawToolResult {
		t.Error("turn 1 has no error tool-result item")
	}
	if !sawErrorItem {
		t.Error("turn 1 has no error diagnostic item")
	}
}

// TestFixtureMissingOptionalFieldsParse pins that the fixtures deliberately
// omit optional fields (tool_calls, error, truncated_fields) where a record
// type does not need them, and that the parser accepts those records.
func TestFixtureMissingOptionalFieldsParse(t *testing.T) {
	basic := nonEmptyLines(readAgyFixture(t, "session-basic.jsonl"))
	if len(basic) == 0 {
		t.Fatal("session-basic.jsonl has no records")
	}
	for i, line := range basic {
		var rec map[string]json.RawMessage
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("session-basic line %d is not a JSON object: %v", i+1, err)
		}
		for _, optional := range []string{"tool_calls", "error", "truncated_fields"} {
			if _, present := rec[optional]; present {
				t.Fatalf("session-basic line %d unexpectedly carries optional field %q", i+1, optional)
			}
		}
		for _, required := range []string{"step_index", "type", "status", "created_at", "content"} {
			if _, present := rec[required]; !present {
				t.Fatalf("session-basic line %d is missing required field %q", i+1, required)
			}
		}
	}

	root := t.TempDir()
	const id = "fixture-basic-optional"
	installAgyFixture(t, root, id, "session-basic.jsonl")
	p := NewProvider(locator.NewAgyLocatorAt(root), "")
	if _, err := p.LoadTurns(context.Background(), id); err != nil {
		t.Fatalf("LoadTurns() rejected records with omitted optional fields: %v", err)
	}
}

func TestFixtureSessionDiscovery(t *testing.T) {
	root := t.TempDir()
	installAgyFixture(t, root, "fixture-basic", "session-basic.jsonl")
	installAgyFixture(t, root, "fixture-tools", "session-tools.jsonl")

	loc := locator.NewAgyLocatorAt(root)
	if !loc.Available() {
		t.Fatal("locator reported the fixture store unavailable")
	}
	ids, err := loc.ListSessionIDs()
	if err != nil {
		t.Fatalf("ListSessionIDs(): %v", err)
	}
	want := []string{"fixture-basic", "fixture-tools"}
	if len(ids) != len(want) {
		t.Fatalf("ListSessionIDs() = %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("ListSessionIDs() = %v, want %v", ids, want)
		}
	}

	p := NewProvider(loc, "")
	sessions, err := p.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions(): %v", err)
	}
	if len(sessions) != 2 {
		t.Fatalf("ListSessions() = %#v, want both fixtures", sessions)
	}
	for _, session := range sessions {
		if session.Provider != conversation.ProviderAgy {
			t.Errorf("session %s provider = %q, want agy", session.ID, session.Provider)
		}
		if _, err := p.GetSession(context.Background(), session.ID); err != nil {
			t.Errorf("GetSession(%s): %v", session.ID, err)
		}
	}
}

func TestFixtureMalformedLineFailsClosed(t *testing.T) {
	root := t.TempDir()
	const id = "fixture-damaged"
	content := readAgyFixture(t, "session-basic.jsonl")
	validLines := len(nonEmptyLines(content))
	writeTranscript(t, root, id, content+"{not json\n")

	p := NewProvider(locator.NewAgyLocatorAt(root), "")
	_, err := p.LoadTurns(context.Background(), id)
	if err == nil {
		t.Fatal("LoadTurns() accepted a damaged transcript line")
	}
	wantLine := "line " + itoa(validLines+1)
	if !strings.Contains(err.Error(), wantLine) || !strings.Contains(err.Error(), "malformed JSON") {
		t.Fatalf("error = %q, want a %s malformed-JSON diagnostic", err, wantLine)
	}
}

func TestFixtureUnsupportedConversationVersionFailsClosed(t *testing.T) {
	root := t.TempDir()
	const id = "fixture-unsupported"
	installAgyFixture(t, root, id, "session-basic.jsonl")
	writeConversationDB(t, root, id, supportedConversationVersion+1)

	p := NewProvider(locator.NewAgyLocatorAt(root), "")
	_, err := p.LoadTurns(context.Background(), id)
	if err == nil {
		t.Fatal("LoadTurns() accepted an unsupported conversation version")
	}
	if !errors.Is(err, ErrUnsupportedVersion) {
		t.Fatalf("error = %v, want ErrUnsupportedVersion", err)
	}
	if !strings.Contains(err.Error(), "user_version=2") {
		t.Fatalf("error = %q, want the observed version named", err)
	}
}

// TestFixtureFilesContainNoSecretsOrHostPaths guards the redaction promise for
// the two synthetic fixtures, with a positive control so an empty/garbled file
// cannot pass the absence checks vacuously.
func TestFixtureFilesContainNoSecretsOrHostPaths(t *testing.T) {
	fixtures := map[string][]string{
		"session-basic.jsonl": {`"type":"USER_INPUT"`, "Summarize the release notes"},
		"session-tools.jsonl": {`"tool_calls"`, "permission denied"},
	}
	forbidden := []string{
		"/home/", "/data/home/", "C:\\Users\\", "Bearer ", "-----BEGIN ",
		"sk-", "ghp_", "AKIA", "password", "api_key", "API_KEY",
	}
	for name, controls := range fixtures {
		content := readAgyFixture(t, name)
		for _, want := range controls {
			if !strings.Contains(content, want) {
				t.Fatalf("%s is missing expected control token %q", name, want)
			}
		}
		for _, token := range forbidden {
			if strings.Contains(content, token) {
				t.Fatalf("%s contains forbidden secret/host-path token %q", name, token)
			}
		}
	}
}

// TestFixtureREADMEProvenancePerFixture pins that the README records every new
// fixture's source category, authorization status, redaction steps, format
// version, and field-retention rationale (the AC's audit requirements).
func TestFixtureREADMEProvenancePerFixture(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(fixtureDir, "README.md"))
	if err != nil {
		t.Fatalf("read fixture README: %v", err)
	}
	readme := string(raw)
	for _, name := range []string{"session-basic.jsonl", "session-tools.jsonl"} {
		if !strings.Contains(readme, name) {
			t.Fatalf("README does not document fixture %q", name)
		}
	}
	for _, required := range []string{
		"Source category",
		"Authorization status",
		"Redaction steps",
		"Format version",
		"Field retention rationale",
		"1.5.28",
	} {
		if !strings.Contains(readme, required) {
			t.Fatalf("README is missing the %q record", required)
		}
	}
	if lower := strings.ToLower(readme); !strings.Contains(lower, "synthetic") {
		t.Fatal("README must state that the fixtures are synthetic")
	}
}
