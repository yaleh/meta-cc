package agy

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yaleh/meta-cc/internal/locator/agy"

	_ "modernc.org/sqlite"

	"github.com/yaleh/meta-cc/internal/config"
	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/provider"
	providerrecords "github.com/yaleh/meta-cc/internal/provider/records"
	"github.com/yaleh/meta-cc/internal/provider/selection"
	"github.com/yaleh/meta-cc/internal/testutil"
)

// stubProvider is a minimal Provider standing in for the Claude/Codex
// providers in the registry-level aggregation test, so the assertion is about
// the registry/selection wiring rather than about unrelated corpora on the
// host.
type stubProvider struct {
	id      conversation.ProviderID
	session conversation.Session
}

func (s stubProvider) ID() conversation.ProviderID      { return s.id }
func (s stubProvider) IsAvailable(context.Context) bool { return true }
func (s stubProvider) ListSessions(context.Context) ([]conversation.Session, error) {
	return []conversation.Session{s.session}, nil
}
func (s stubProvider) GetSession(context.Context, string) (conversation.Session, error) {
	return s.session, nil
}
func (s stubProvider) LoadTurns(context.Context, string) ([]conversation.Turn, error) {
	return nil, nil
}

// TestRegistryAllAggregatesAgyWithProvenance covers AC "an agy host's
// explicit provider=all contains Claude, Codex and agy, each retaining its
// own provider provenance": on a META_CC_HOST=agy process, an omitted
// provider resolves to agy alone, while an explicit all fans out over the
// full registry and every returned session keeps the provider that produced
// it (agy data is never relabelled as Claude/Codex or vice versa).
func TestRegistryAllAggregatesAgyWithProvenance(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "agy-1", validTranscript())
	agyProvider := NewProvider(agy.NewAgyLocatorAt(root), "")

	registry := provider.NewRegistry(
		agyProvider,
		stubProvider{id: conversation.ProviderClaude, session: conversation.Session{
			ID: "claude-1", Provider: conversation.ProviderClaude,
		}},
		stubProvider{id: conversation.ProviderCodex, session: conversation.Session{
			ID: "codex-1", Provider: conversation.ProviderCodex,
		}},
	)

	restore := config.SwapProcessDefault("agy")
	defer restore()

	// An agy host with an omitted provider resolves to agy alone.
	omitted, err := selection.Resolve("")
	if err != nil {
		t.Fatalf("Resolve(\"\"): %v", err)
	}
	if len(omitted) != 1 || omitted[0] != conversation.ProviderAgy {
		t.Fatalf("agy host omitted provider = %v, want [agy]", omitted)
	}

	// An explicit all fans out over every provider in declaration order.
	all, err := selection.Resolve("all")
	if err != nil {
		t.Fatalf("Resolve(all): %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("Resolve(all) = %v, want claude+codex+agy", all)
	}

	sessions, err := registry.MergedSessions(context.Background(), all)
	if err != nil {
		t.Fatalf("MergedSessions(): %v", err)
	}
	got := make(map[conversation.ProviderID]string)
	for _, session := range sessions {
		got[session.Provider] = session.ID
	}
	if got[conversation.ProviderClaude] != "claude-1" ||
		got[conversation.ProviderCodex] != "codex-1" ||
		got[conversation.ProviderAgy] != "agy-1" {
		t.Fatalf("provider=all sessions = %#v, want one session per provider with its own provenance", got)
	}
}

func TestProviderMetadataAndIdentity(t *testing.T) {
	p := NewProvider(agy.NewAgyLocatorAt(t.TempDir()), "")
	if got := p.ID(); got != conversation.ProviderAgy {
		t.Fatalf("ID() = %q, want %q", got, conversation.ProviderAgy)
	}
}

func TestProviderIsAvailable(t *testing.T) {
	if NewProvider(agy.NewAgyLocatorAt(""), "").IsAvailable(context.Background()) {
		t.Fatal("provider with empty root reported available")
	}

	root := t.TempDir()
	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	if p.IsAvailable(context.Background()) {
		t.Fatal("provider over empty root reported available")
	}
	writeTranscript(t, root, "sess-1", validTranscript())
	if !p.IsAvailable(context.Background()) {
		t.Fatal("provider over a transcript-only root reported unavailable")
	}
}

func TestListSessionsFromSummariesAndProjectBoundary(t *testing.T) {
	root := t.TempDir()
	project := t.TempDir()
	other := t.TempDir()

	writeSummaries(t, root, supportedSummariesVersion, []map[string]string{
		{
			"id":         "conv-project",
			"title":      "Project session",
			"workspaces": `["file://` + project + `"]`,
			"modified":   "2026-12-10 14:00:00.123456789+00:00",
		},
		{
			"id":         "conv-other",
			"title":      "Other project",
			"workspaces": `["file://` + other + `"]`,
			"modified":   "2026-12-10 15:00:00+00:00",
		},
	})

	p := NewProvider(agy.NewAgyLocatorAt(root), project)
	sessions, err := p.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions(): %v", err)
	}
	if len(sessions) != 1 {
		t.Fatalf("ListSessions() returned %d sessions, want 1: %#v", len(sessions), sessions)
	}
	session := sessions[0]
	if session.ID != "conv-project" || session.Provider != conversation.ProviderAgy {
		t.Errorf("unexpected session identity: %#v", session)
	}
	if session.CWD != project {
		t.Errorf("CWD = %q, want %q", session.CWD, project)
	}
	if session.Title != "Project session" {
		t.Errorf("Title = %q", session.Title)
	}
	if got := session.UpdatedAt.UTC().Format(time.RFC3339); got != "2026-12-10T14:00:00Z" {
		t.Errorf("UpdatedAt = %s, want 2026-12-10T14:00:00Z", got)
	}
}

func TestListSessionsFallsBackToConversationFiles(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "sess-file-only", validTranscript())

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	sessions, err := p.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions(): %v", err)
	}
	if len(sessions) != 1 || sessions[0].ID != "sess-file-only" {
		t.Fatalf("ListSessions() = %#v, want sess-file-only", sessions)
	}
	if sessions[0].CWD != "" {
		t.Errorf("transcript-only session CWD = %q, want unknown (empty)", sessions[0].CWD)
	}
}

func TestListSessionsRejectsUnsupportedSummariesVersion(t *testing.T) {
	root := t.TempDir()
	writeSummaries(t, root, supportedSummariesVersion+1, nil)

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	_, err := p.ListSessions(context.Background())
	if err == nil {
		t.Fatal("ListSessions() succeeded with an unsupported summaries version")
	}
	if !errors.Is(err, ErrUnsupportedVersion) {
		t.Fatalf("error = %v, want ErrUnsupportedVersion", err)
	}
	if !strings.Contains(err.Error(), "search_schema_version=4") {
		t.Errorf("error %q must name the observed version", err)
	}
}

func TestGetSession(t *testing.T) {
	root := t.TempDir()
	project := t.TempDir()
	writeSummaries(t, root, supportedSummariesVersion, []map[string]string{{
		"id":         "conv-1",
		"title":      "One",
		"workspaces": `["file://` + project + `"]`,
		"modified":   "2026-12-10 14:00:00+00:00",
	}})

	p := NewProvider(agy.NewAgyLocatorAt(root), project)
	session, err := p.GetSession(context.Background(), "conv-1")
	if err != nil {
		t.Fatalf("GetSession(): %v", err)
	}
	if session.ID != "conv-1" || session.CWD != project {
		t.Fatalf("GetSession() = %#v", session)
	}

	_, err = p.GetSession(context.Background(), "nope")
	if !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("GetSession(nope) error = %v, want ErrSessionNotFound", err)
	}

	if _, err := p.GetSession(context.Background(), "../escape"); err == nil {
		t.Fatal("GetSession() accepted a path-escaping session id")
	}
}

func TestLoadTurnsConvertsContractRecords(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "sess-1", validTranscript())

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	turns, err := p.LoadTurns(context.Background(), "sess-1")
	if err != nil {
		t.Fatalf("LoadTurns(): %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("LoadTurns() returned %d turns, want 1: %#v", len(turns), turns)
	}
	turn := turns[0]
	if turn.UserText != "hello" {
		t.Errorf("UserText = %q, want hello", turn.UserText)
	}
	if turn.AssistantText != "runningdone" {
		t.Errorf("AssistantText = %q, want runningdone", turn.AssistantText)
	}
	if turn.Status != conversation.TurnStatusCompleted {
		t.Errorf("Turn status = %q, want completed", turn.Status)
	}
	if len(turn.ToolCalls) != 1 {
		t.Fatalf("ToolCalls = %#v, want one call", turn.ToolCalls)
	}
	call := turn.ToolCalls[0]
	if call.Name != "read_file" {
		t.Errorf("tool name = %q", call.Name)
	}
	if string(call.Input) != `{"path":"a.txt"}` {
		t.Errorf("tool input = %s", call.Input)
	}
	if call.Output != "file body" || call.IsError {
		t.Errorf("tool result = %q isError=%v, want file body/false", call.Output, call.IsError)
	}

	var kinds []conversation.ItemKind
	for _, item := range turn.Items {
		kinds = append(kinds, item.Kind)
	}
	wantKinds := []conversation.ItemKind{
		conversation.ItemKindUserMessage,
		conversation.ItemKindReasoning,
		conversation.ItemKindAgentMessage,
		conversation.ItemKindToolCall,
		conversation.ItemKindToolResult,
		conversation.ItemKindAgentMessage,
	}
	if len(kinds) != len(wantKinds) {
		t.Fatalf("item kinds = %v, want %v", kinds, wantKinds)
	}
	for i := range wantKinds {
		if kinds[i] != wantKinds[i] {
			t.Fatalf("item kinds = %v, want %v", kinds, wantKinds)
		}
	}
	if turn.Items[3].ToolCallID != turn.Items[4].ToolCallID || turn.Items[3].ToolCallID == "" {
		t.Errorf("tool call/result are not correlated: call=%q result=%q", turn.Items[3].ToolCallID, turn.Items[4].ToolCallID)
	}
}

func TestLoadTurnsUnwrapsQuotedToolArgs(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "sess-quoted", strings.Join([]string{
		`{"step_index":0,"type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T13:59:58Z","content":"go"}`,
		`{"step_index":1,"type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T14:00:00Z","tool_calls":[{"name":"write","args":"{\"path\":\"b.txt\"}"}]}`,
	}, "\n"))

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	turns, err := p.LoadTurns(context.Background(), "sess-quoted")
	if err != nil {
		t.Fatalf("LoadTurns(): %v", err)
	}
	if got := string(turns[0].ToolCalls[0].Input); got != `{"path":"b.txt"}` {
		t.Fatalf("quoted tool args = %s, want unwrapped JSON object", got)
	}
}

func TestLoadTurnsMalformedRecordFailsClosed(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "sess-bad", "{not json\n")

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	_, err := p.LoadTurns(context.Background(), "sess-bad")
	if err == nil {
		t.Fatal("LoadTurns() accepted a malformed JSON record")
	}
	if !strings.Contains(err.Error(), "line 1") || !strings.Contains(err.Error(), "malformed JSON") {
		t.Fatalf("error = %q, want line-numbered malformed-JSON diagnostic", err)
	}
}

func TestLoadTurnsUsesFullTranscriptForTruncatedFields(t *testing.T) {
	root := t.TempDir()
	id := "sess-truncated"
	writeTranscript(t, root, id, `{"step_index":0,"type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T13:59:58Z","content":"short","truncated_fields":["content"]}`+"\n")
	writeFullTranscript(t, root, id, `{"step_index":0,"type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T13:59:58Z","content":"the full untruncated text"}`+"\n")

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	turns, err := p.LoadTurns(context.Background(), id)
	if err != nil {
		t.Fatalf("LoadTurns(): %v", err)
	}
	if got := turns[0].UserText; got != "the full untruncated text" {
		t.Fatalf("UserText = %q, want the full-transcript replacement", got)
	}
}

func TestLoadTurnsTruncatedWithoutFullTranscriptFailsClosed(t *testing.T) {
	root := t.TempDir()
	id := "sess-truncated-missing"
	writeTranscript(t, root, id, `{"step_index":0,"type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T13:59:58Z","content":"short","truncated_fields":["content"]}`+"\n")

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	_, err := p.LoadTurns(context.Background(), id)
	if err == nil || !strings.Contains(err.Error(), "transcript_full.jsonl") {
		t.Fatalf("error = %v, want a diagnostic naming transcript_full.jsonl", err)
	}
}

func TestLoadTurnsRejectsUnsupportedConversationVersion(t *testing.T) {
	root := t.TempDir()
	id := "sess-versioned"
	writeTranscript(t, root, id, validTranscript())
	writeConversationDB(t, root, id, supportedConversationVersion+1)

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	_, err := p.LoadTurns(context.Background(), id)
	if err == nil {
		t.Fatal("LoadTurns() accepted an unsupported conversation user_version")
	}
	if !errors.Is(err, ErrUnsupportedVersion) || !strings.Contains(err.Error(), "user_version=2") {
		t.Fatalf("error = %v, want ErrUnsupportedVersion naming user_version=2", err)
	}
}

func TestLoadTurnsMissingTranscriptFailsClosed(t *testing.T) {
	root := t.TempDir()
	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	_, err := p.LoadTurns(context.Background(), "sess-absent")
	if !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("error = %v, want ErrSessionNotFound", err)
	}
}

func TestLoadTurnsPermissionDeniedFailsClosed(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read a chmod-000 file")
	}
	root := t.TempDir()
	id := "sess-forbidden"
	path := writeTranscript(t, root, id, validTranscript())
	if err := os.Chmod(path, 0o000); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o644) })

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	_, err := p.LoadTurns(context.Background(), id)
	if err == nil {
		t.Fatal("LoadTurns() succeeded on a permission-denied transcript")
	}
	if !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("error = %q, want a permission-denied diagnostic", err)
	}
}

func TestLoadTurnsPreservesUnknownRecordShape(t *testing.T) {
	root := t.TempDir()
	id := "sess-unknown-type"
	writeTranscript(t, root, id, strings.Join([]string{
		`{"step_index":0,"type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T13:59:58Z","content":"hello"}`,
		`{"step_index":1,"type":"SOME_FUTURE_TYPE","status":"DONE","created_at":"2026-12-10T14:00:00Z","content":"x"}`,
	}, "\n"))

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	turns, err := p.LoadTurns(context.Background(), id)
	if err != nil {
		t.Fatalf("LoadTurns(): %v", err)
	}
	if len(turns[0].Items) != 2 {
		t.Fatalf("items = %#v, want the unknown record preserved as a second item", turns[0].Items)
	}
	if turns[0].Items[1].Kind != conversation.ItemKindUnknown {
		t.Fatalf("unknown record kind = %q, want %q", turns[0].Items[1].Kind, conversation.ItemKindUnknown)
	}
}

// TestProviderReadsAuthorizedSample exercises the real provider/locator/
// parser against the authorized, redacted agy transcript shipped by the
// contract task (tests/fixtures/agy/transcript-user-input-sample.jsonl):
// session enumeration, designated-session load, and unified-record read all
// go through the same Provider interface production callers use.
func TestProviderReadsAuthorizedSample(t *testing.T) {
	sample, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "agy", "transcript-user-input-sample.jsonl"))
	if err != nil {
		t.Fatalf("read authorized sample: %v", err)
	}

	root := t.TempDir()
	const id = "authorized-sample"
	writeTranscript(t, root, id, string(sample))

	p := NewProvider(agy.NewAgyLocatorAt(root), "")

	sessions, err := p.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions(): %v", err)
	}
	if len(sessions) != 1 || sessions[0].ID != id {
		t.Fatalf("ListSessions() = %#v, want the authorized sample session", sessions)
	}

	session, err := p.GetSession(context.Background(), id)
	if err != nil {
		t.Fatalf("GetSession(%q): %v", id, err)
	}
	if session.Provider != conversation.ProviderAgy {
		t.Fatalf("sample session provider = %q, want agy", session.Provider)
	}

	turns, err := p.LoadTurns(context.Background(), id)
	if err != nil {
		t.Fatalf("LoadTurns(%q): %v", id, err)
	}
	if len(turns) != 1 {
		t.Fatalf("LoadTurns() returned %d turns, want 1", len(turns))
	}
	if !strings.Contains(turns[0].UserText, "Reply with: ok") {
		t.Fatalf("sample user text = %q, want the authorized prompt", turns[0].UserText)
	}
	if len(turns[0].Items) != 1 || turns[0].Items[0].Kind != conversation.ItemKindUserMessage {
		t.Fatalf("sample items = %#v, want one unified user-message item", turns[0].Items)
	}
}

// tokenTranscript exercises the model/token projection: one turn with two
// PLANNER_RESPONSE steps (usage must sum), then a second turn with its own
// usage. Every step reports the same model.
func tokenTranscript() string {
	return strings.Join([]string{
		`{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T15:00:00Z","content":"first"}`,
		`{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T15:00:01Z","content":"a","model":"gpt-6.1-sol","input_tokens":100,"cache_read_tokens":10,"output_tokens":5}`,
		`{"step_index":2,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T15:00:02Z","content":"b","model":"gpt-6.1-sol","input_tokens":50,"cache_read_tokens":0,"output_tokens":2}`,
		`{"step_index":3,"source":"USER_EXPLICIT","type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T15:00:03Z","content":"second"}`,
		`{"step_index":4,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T15:00:04Z","content":"c","model":"gpt-6.1-sol","input_tokens":7,"cache_read_tokens":1,"output_tokens":1}`,
	}, "\n") + "\n"
}

// TestLoadTurnsParsesModelAndTokenUsage covers AC "agy PLANNER_RESPONSE
// model/input_tokens/cache_read_tokens/output_tokens are parsed into
// Turn.TokenUsage and Session.Model": the per-turn counters accumulate across
// multiple planner steps, cache_read_tokens maps to CacheTokens, and the
// session carries the first reported model.
func TestLoadTurnsParsesModelAndTokenUsage(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "sess-tokens", tokenTranscript())

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	turns, err := p.LoadTurns(context.Background(), "sess-tokens")
	if err != nil {
		t.Fatalf("LoadTurns(): %v", err)
	}
	if len(turns) != 2 {
		t.Fatalf("turns = %d, want 2", len(turns))
	}
	if got, want := turns[0].TokenUsage, (conversation.TokenUsage{InputTokens: 150, OutputTokens: 7, CacheTokens: 10}); got != want {
		t.Errorf("turn 0 usage = %+v, want %+v", got, want)
	}
	if got, want := turns[1].TokenUsage, (conversation.TokenUsage{InputTokens: 7, OutputTokens: 1, CacheTokens: 1}); got != want {
		t.Errorf("turn 1 usage = %+v, want %+v", got, want)
	}

	session, err := p.GetSession(context.Background(), "sess-tokens")
	if err != nil {
		t.Fatalf("GetSession(): %v", err)
	}
	if session.Model != "gpt-6.1-sol" {
		t.Errorf("Session.Model = %q, want gpt-6.1-sol", session.Model)
	}
	if got, want := session.TokenUsage, (conversation.TokenUsage{InputTokens: 157, OutputTokens: 8, CacheTokens: 11}); got != want {
		t.Errorf("session usage = %+v, want %+v", got, want)
	}

	// ListSessions must resolve the model too (the summaries table has no
	// model column, so this exercises the bounded transcript head scan).
	listed, err := p.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions(): %v", err)
	}
	if len(listed) != 1 || listed[0].Model != "gpt-6.1-sol" {
		t.Fatalf("ListSessions() = %#v, want one session with model gpt-6.1-sol", listed)
	}
}

// TestNormalizeEmitsTokenSignalShape proves the tokens signal can see agy
// usage: after the provider fills Turn.TokenUsage/Session.Model, the shared
// normalized-record projection (the layer query_session_signals(type=tokens)
// filters with `.type == "assistant" and .message has usage`) carries the
// readable model and counters.
func TestNormalizeEmitsTokenSignalShape(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "sess-signal", tokenTranscript())

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	session, err := p.GetSession(context.Background(), "sess-signal")
	if err != nil {
		t.Fatalf("GetSession(): %v", err)
	}
	turns, err := p.LoadTurns(context.Background(), "sess-signal")
	if err != nil {
		t.Fatalf("LoadTurns(): %v", err)
	}

	var assistant int
	for _, record := range providerrecords.Normalize(session, turns) {
		if record["type"] != "assistant" {
			continue
		}
		assistant++
		message, _ := record["message"].(map[string]interface{})
		if message["model"] != "gpt-6.1-sol" {
			t.Errorf("assistant message.model = %v, want gpt-6.1-sol", message["model"])
		}
		usage, ok := message["usage"].(map[string]interface{})
		if !ok {
			t.Fatalf("assistant record has no message.usage: %#v", record)
		}
		if usage["input_tokens"] != 150 && usage["input_tokens"] != 7 {
			t.Errorf("message.usage.input_tokens = %v, want a per-turn count", usage["input_tokens"])
		}
		if _, ok := usage["cache_tokens"]; !ok {
			t.Errorf("message.usage is missing cache_tokens: %#v", usage)
		}
	}
	if assistant != 2 {
		t.Fatalf("normalized assistant records = %d, want one per turn (2)", assistant)
	}
}

// TestLoadTurnsMissingUsageIsZero covers AC "missing usage fields yield zero
// values without an error".
func TestLoadTurnsMissingUsageIsZero(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "sess-nousage", strings.Join([]string{
		`{"step_index":0,"type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T15:00:00Z","content":"hi"}`,
		`{"step_index":1,"type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T15:00:01Z","content":"hello"}`,
	}, "\n"))

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	turns, err := p.LoadTurns(context.Background(), "sess-nousage")
	if err != nil {
		t.Fatalf("LoadTurns(): %v", err)
	}
	if turns[0].TokenUsage.HasAny() {
		t.Fatalf("turn usage = %+v, want the zero value", turns[0].TokenUsage)
	}
	if turns[0].TokenUsage != (conversation.TokenUsage{}) {
		t.Fatalf("turn usage = %+v, want the zero value", turns[0].TokenUsage)
	}

	session, err := p.GetSession(context.Background(), "sess-nousage")
	if err != nil {
		t.Fatalf("GetSession(): %v", err)
	}
	if session.Model != "" || session.TokenUsage.HasAny() {
		t.Fatalf("session metadata = model %q usage %+v, want zero values", session.Model, session.TokenUsage)
	}
}

// TestLoadTurnsNonNumericTokenFailsClosed covers AC "non-numeric/corrupt
// records fail closed with a line-numbered diagnostic": the value is not
// coerced to zero. GetSession stays tolerant (metadata lookup) and leaves the
// token total unset rather than reporting a partial one.
func TestLoadTurnsNonNumericTokenFailsClosed(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "sess-badtoken", strings.Join([]string{
		`{"step_index":0,"type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T15:00:00Z","content":"hi"}`,
		`{"step_index":1,"type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T15:00:01Z","content":"hello","model":"gpt-6.1-sol","input_tokens":"15200","output_tokens":3}`,
	}, "\n"))

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	_, err := p.LoadTurns(context.Background(), "sess-badtoken")
	if err == nil {
		t.Fatal("LoadTurns() accepted a non-numeric input_tokens value")
	}
	for _, want := range []string{"line 2", "input_tokens", "invalid"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error = %q, want it to mention %q", err, want)
		}
	}

	session, err := p.GetSession(context.Background(), "sess-badtoken")
	if err != nil {
		t.Fatalf("GetSession() must stay tolerant of a damaged transcript: %v", err)
	}
	if session.TokenUsage.HasAny() {
		t.Fatalf("tolerant GetSession reported a partial usage: %+v", session.TokenUsage)
	}
	if session.Model != "gpt-6.1-sol" {
		t.Errorf("Session.Model = %q, want the model readable without the token parse", session.Model)
	}
}

// TestFixtureSessionBasicCarriesTokenUsage ties the committed fixture to the
// parser: the PLANNER_RESPONSE steps carry model/input_tokens/
// cache_read_tokens/output_tokens, and both the per-turn and session-level
// readings are derived from them.
func TestFixtureSessionBasicCarriesTokenUsage(t *testing.T) {
	root := t.TempDir()
	const id = "fixture-basic-tokens"
	installAgyFixture(t, root, id, "session-basic.jsonl")

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	turns, err := p.LoadTurns(context.Background(), id)
	if err != nil {
		t.Fatalf("LoadTurns(): %v", err)
	}
	if got, want := turns[0].TokenUsage, (conversation.TokenUsage{InputTokens: 15200, OutputTokens: 34, CacheTokens: 0}); got != want {
		t.Errorf("turn 0 usage = %+v, want %+v", got, want)
	}
	if got, want := turns[1].TokenUsage, (conversation.TokenUsage{InputTokens: 800, OutputTokens: 5, CacheTokens: 128}); got != want {
		t.Errorf("turn 1 usage = %+v, want %+v", got, want)
	}

	session, err := p.GetSession(context.Background(), id)
	if err != nil {
		t.Fatalf("GetSession(): %v", err)
	}
	if session.Model != "gpt-6.1-sol" {
		t.Errorf("Session.Model = %q, want gpt-6.1-sol", session.Model)
	}
	if got, want := session.TokenUsage, (conversation.TokenUsage{InputTokens: 16000, OutputTokens: 39, CacheTokens: 128}); got != want {
		t.Errorf("session usage = %+v, want %+v", got, want)
	}
}

// validTranscript is one user input, one planner step with a tool call, its
// generic tool result, and a final planner message. Every line uses only the
// contract-documented fields.
func validTranscript() string {
	return strings.Join([]string{
		`{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T13:59:58Z","content":"hello"}`,
		`{"step_index":1,"type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T14:00:00Z","content":"running","thinking":"think","tool_calls":[{"name":"read_file","args":{"path":"a.txt"}}]}`,
		`{"step_index":2,"type":"GENERIC","status":"DONE","created_at":"2026-12-10T14:00:01Z","content":"file body"}`,
		`{"step_index":3,"type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T14:00:02Z","content":"done"}`,
	}, "\n") + "\n"
}

func writeTranscript(t *testing.T, root, id, content string) string {
	t.Helper()
	path := filepath.Join(root, "brain", id, ".system_generated", "logs", "transcript.jsonl")
	testutil.WriteFile(t, path, content)
	return path
}

func writeFullTranscript(t *testing.T, root, id, content string) {
	t.Helper()
	testutil.WriteFile(t, filepath.Join(root, "brain", id, ".system_generated", "logs", "transcript_full.jsonl"), content)
}

func writeSummaries(t *testing.T, root string, version int, rows []map[string]string) {
	t.Helper()
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("mkdir root: %v", err)
	}
	db, err := sql.Open("sqlite", filepath.Join(root, "conversation_summaries.db"))
	if err != nil {
		t.Fatalf("open summaries db: %v", err)
	}
	defer db.Close()

	statements := []string{
		`CREATE TABLE search_schema_version (version INTEGER)`,
		`CREATE TABLE conversation_summaries (conversation_id TEXT, title TEXT, workspace_uris TEXT, last_modified_time TEXT)`,
		`INSERT INTO search_schema_version(version) VALUES (` + itoa(version) + `)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("exec %q: %v", statement, err)
		}
	}
	for _, row := range rows {
		if _, err := db.Exec(
			`INSERT INTO conversation_summaries(conversation_id, title, workspace_uris, last_modified_time) VALUES (?, ?, ?, ?)`,
			row["id"], row["title"], row["workspaces"], row["modified"],
		); err != nil {
			t.Fatalf("insert summary row: %v", err)
		}
	}
}

func writeConversationDB(t *testing.T, root, id string, userVersion int) {
	t.Helper()
	dir := filepath.Join(root, "conversations")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir conversations: %v", err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, id+".db"))
	if err != nil {
		t.Fatalf("open conversation db: %v", err)
	}
	defer db.Close()
	if _, err := db.Exec(`PRAGMA user_version = ` + itoa(userVersion)); err != nil {
		t.Fatalf("set user_version: %v", err)
	}
}

func itoa(v int) string {
	return strconv.Itoa(v)
}
