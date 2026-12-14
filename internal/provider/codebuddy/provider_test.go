package codebuddy

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/yaleh/meta-cc/internal/conversation"
	cb "github.com/yaleh/meta-cc/internal/locator/codebuddy"
	projpath "github.com/yaleh/meta-cc/internal/locator/path"
)

const (
	fixtureSessionID = "0b7c9d10-2e3f-4a5b-8c6d-7e8f90123456"
	fixtureCWD       = "/workspace/example-project"
	unmatchedCallID  = "chatcmpl-tool-00000000000000000000000000000003"
)

func fixturePath(t *testing.T) string {
	t.Helper()
	return filepath.Join("..", "..", "..", "tests", "fixtures", "codebuddy", "session-basic.jsonl")
}

// installFixture copies the committed synthetic fixture into a temp CodeBuddy
// root at the contract path projects/<encoded-cwd>/<sessionId>.jsonl.
func installFixture(t *testing.T) (*cb.Locator, string) {
	t.Helper()
	root := t.TempDir()
	data, err := os.ReadFile(fixturePath(t))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	dir := filepath.Join(root, "projects", cb.EncodeProjectDir(fixtureCWD))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dir, fixtureSessionID+".jsonl")
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return cb.NewLocatorAt(root), dst
}

func writeTranscript(t *testing.T, root, id, cwd string, lines []string) {
	t.Helper()
	dir := filepath.Join(root, "projects", cb.EncodeProjectDir(cwd))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	body := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(dir, id+".jsonl"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func countItems(turns []conversation.Turn, kind conversation.ItemKind) int {
	n := 0
	for _, turn := range turns {
		for _, item := range turn.Items {
			if item.Kind == kind {
				n++
			}
		}
	}
	return n
}

func findToolCall(turns []conversation.Turn, name string) (conversation.ToolCall, bool) {
	for _, turn := range turns {
		for _, call := range turn.ToolCalls {
			if call.Name == name {
				return call, true
			}
		}
	}
	return conversation.ToolCall{}, false
}

func TestListSessionsFromFixture(t *testing.T) {
	loc, _ := installFixture(t)
	p := NewProvider(loc, fixtureCWD)

	sessions, err := p.ListSessions(t.Context())
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if len(sessions) != 1 {
		t.Fatalf("ListSessions returned %d sessions, want 1", len(sessions))
	}
	got := sessions[0]
	if got.ID != fixtureSessionID {
		t.Errorf("session ID = %q, want %q", got.ID, fixtureSessionID)
	}
	if got.Provider != conversation.ProviderCodebuddy {
		t.Errorf("session Provider = %q, want %q", got.Provider, conversation.ProviderCodebuddy)
	}
	if got.CWD != fixtureCWD {
		t.Errorf("session CWD = %q, want %q", got.CWD, fixtureCWD)
	}
	if got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
		t.Fatalf("session timestamps not derived: created=%v updated=%v", got.CreatedAt, got.UpdatedAt)
	}
	if !got.UpdatedAt.After(got.CreatedAt) {
		t.Errorf("UpdatedAt %v is not after CreatedAt %v", got.UpdatedAt, got.CreatedAt)
	}
	if !p.IsAvailable(t.Context()) {
		t.Error("IsAvailable = false with a fixture installed")
	}
}

func TestGetSessionExactIDAndFailClosedIDs(t *testing.T) {
	loc, _ := installFixture(t)
	p := NewProvider(loc, fixtureCWD)

	session, err := p.GetSession(t.Context(), fixtureSessionID)
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if session.ID != fixtureSessionID || session.CWD != fixtureCWD {
		t.Errorf("GetSession = %+v", session)
	}

	if _, err := p.GetSession(t.Context(), "0b7c9d10-0000-4000-8000-000000000000"); !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("GetSession(missing) error = %v, want ErrSessionNotFound", err)
	}
	for _, id := range []string{"../../etc/passwd", "/etc/passwd", "a/b"} {
		if _, err := p.GetSession(t.Context(), id); err == nil {
			t.Errorf("GetSession accepted unsafe id %q", id)
		}
		if _, err := p.LoadTurns(t.Context(), id); err == nil {
			t.Errorf("LoadTurns accepted unsafe id %q", id)
		}
	}
}

func TestLoadTurnsFromFixture(t *testing.T) {
	loc, _ := installFixture(t)
	p := NewProvider(loc, fixtureCWD)

	turns, err := p.LoadTurns(t.Context(), fixtureSessionID)
	if err != nil {
		t.Fatalf("LoadTurns: %v", err)
	}
	if len(turns) != 2 {
		t.Fatalf("LoadTurns returned %d turns, want 2", len(turns))
	}

	// expectedFixtureReadings (tests/fixtures/codebuddy/conversation-schema.json).
	if got := countItems(turns, conversation.ItemKindUserMessage); got != 2 {
		t.Errorf("user message items = %d, want 2", got)
	}
	if got := countItems(turns, conversation.ItemKindAgentMessage); got != 3 {
		t.Errorf("agent message items = %d, want 3", got)
	}
	if got := countItems(turns, conversation.ItemKindReasoning); got != 4 {
		t.Errorf("reasoning items = %d, want 4", got)
	}
	if got := countItems(turns, conversation.ItemKindToolCall); got != 4 {
		t.Errorf("tool call items = %d, want 4", got)
	}
	if got := countItems(turns, conversation.ItemKindToolResult); got != 3 {
		t.Errorf("tool result items = %d, want 3", got)
	}
	if got := countItems(turns, conversation.ItemKindUnknown); got != 1 {
		t.Errorf("unknown items = %d, want 1", got)
	}

	// Legacy projection is derived from Items: callId-paired outputs land on
	// the matching ToolCall.
	read, ok := findToolCall(turns, "Read")
	if !ok {
		t.Fatal("Read tool call missing from projection")
	}
	if !strings.Contains(read.Output, "Example Project") {
		t.Errorf("Read output = %q, want fixture file content", read.Output)
	}
	if string(read.Input) != `{"file_path":"README.md","limit":20}` {
		t.Errorf("Read input = %s, want the decoded arguments object", string(read.Input))
	}

	bashCalls := 0
	var headers []string
	for _, turn := range turns {
		headers = append(headers, turn.UserText)
		for _, call := range turn.ToolCalls {
			if call.Name == "Bash" {
				bashCalls++
			}
		}
	}
	if bashCalls != 2 {
		t.Errorf("Bash calls = %d, want 2", bashCalls)
	}
	if !strings.Contains(headers[0], "Read the project README") {
		t.Errorf("turn 1 UserText = %q", headers[0])
	}
	if !strings.Contains(headers[1], "interrupted") {
		t.Errorf("turn 2 UserText = %q", headers[1])
	}

	// The incomplete result keeps its text: not dropped, not invented as an
	// error payload.
	var incompleteOutputs []string
	for _, turn := range turns {
		for _, item := range turn.Items {
			if item.Kind == conversation.ItemKindToolResult && item.Status == conversation.StatusUnspecified {
				incompleteOutputs = append(incompleteOutputs, item.Output)
			}
		}
	}
	if len(incompleteOutputs) != 1 || !strings.Contains(incompleteOutputs[0], "timed out") {
		t.Errorf("incomplete result outputs = %v, want one timed-out result", incompleteOutputs)
	}

	// AC3: an unmatched call is preserved and surfaced through warnings.
	warnings := strings.Join(p.Warnings(), "\n")
	if !strings.Contains(warnings, "unmatched function_call") || !strings.Contains(warnings, unmatchedCallID) {
		t.Errorf("warnings = %q, want an unmatched function_call for %s", warnings, unmatchedCallID)
	}
}

func TestUnknownRecordRetained(t *testing.T) {
	loc, _ := installFixture(t)
	p := NewProvider(loc, fixtureCWD)
	turns, err := p.LoadTurns(t.Context(), fixtureSessionID)
	if err != nil {
		t.Fatalf("LoadTurns: %v", err)
	}
	for _, turn := range turns {
		for _, item := range turn.Items {
			if item.Kind != conversation.ItemKindUnknown {
				continue
			}
			if !strings.Contains(string(item.Raw), "synthetic-unknown-record") {
				t.Errorf("unknown item raw = %s, want the original record preserved", string(item.Raw))
			}
			if item.RawTruncated {
				t.Error("small unknown record was truncated")
			}
			return
		}
	}
	t.Fatal("unknown record type was dropped")
}

func TestMalformedRecordFailsClosedWithLine(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "abc-123", "/work/example-project", []string{
		`{"type":"session-meta","id":"r1","timestamp":1000}`,
		`{"type":"message","role":"user","id":"u1","timestamp":2000,"cwd":"/work/example-project","content":[{"type":"input_text","text":"hi"}]}`,
		`{"type":`,
	})
	p := NewProvider(cb.NewLocatorAt(root), "")

	if _, err := p.LoadTurns(t.Context(), "abc-123"); err == nil {
		t.Fatal("LoadTurns accepted a malformed record")
	} else if !strings.Contains(err.Error(), "line 3") {
		t.Errorf("LoadTurns error = %v, want line 3", err)
	}
	if _, err := p.GetSession(t.Context(), "abc-123"); err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Errorf("GetSession error = %v, want line 3", err)
	}
}

func TestNonIntegerTimestampFailsClosed(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "abc-123", "/work/example-project", []string{
		`{"type":"session-meta","id":"r1","timestamp":"yesterday"}`,
	})
	p := NewProvider(cb.NewLocatorAt(root), "")
	_, err := p.LoadTurns(t.Context(), "abc-123")
	if err == nil {
		t.Fatal("LoadTurns accepted a non-integer timestamp")
	}
	if !strings.Contains(err.Error(), "line 1") || !strings.Contains(err.Error(), `"timestamp"`) {
		t.Errorf("error = %v, want line 1 and the offending field", err)
	}
}

func TestInvalidArgumentsFailsClosed(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "abc-123", "/work/example-project", []string{
		`{"type":"message","role":"user","id":"u1","timestamp":1000,"cwd":"/work/example-project"}`,
		`{"type":"function_call","id":"f1","callId":"c1","name":"Read","arguments":"{not json","timestamp":2000,"cwd":"/work/example-project"}`,
	})
	p := NewProvider(cb.NewLocatorAt(root), "")
	_, err := p.LoadTurns(t.Context(), "abc-123")
	if err == nil {
		t.Fatal("LoadTurns accepted an invalid arguments string")
	}
	if !strings.Contains(err.Error(), "line 2") || !strings.Contains(err.Error(), "arguments") {
		t.Errorf("error = %v, want line 2 and arguments", err)
	}
}

func TestProjectBoundaryExactPhysicalPath(t *testing.T) {
	t.Setenv(projpath.WorktreeAttributionEnv, "")

	parent := t.TempDir()
	project := filepath.Join(parent, "meta-cc")
	worktree := filepath.Join(parent, "meta-cc-worktrees", "CODEBUDDY-002")
	sibling := filepath.Join(parent, "meta-cc-other")
	for _, dir := range []string{project, worktree, sibling} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	root := t.TempDir()
	writeTranscript(t, root, "aaaaaaaa-0000-4000-8000-000000000001", project, []string{
		`{"type":"message","role":"user","id":"u1","timestamp":1000,"cwd":"` + project + `"}`,
	})
	writeTranscript(t, root, "aaaaaaaa-0000-4000-8000-000000000002", worktree, []string{
		`{"type":"message","role":"user","id":"u2","timestamp":2000,"cwd":"` + worktree + `"}`,
	})
	writeTranscript(t, root, "aaaaaaaa-0000-4000-8000-000000000003", sibling, []string{
		`{"type":"message","role":"user","id":"u3","timestamp":3000,"cwd":"` + sibling + `"}`,
	})

	p := NewProvider(cb.NewLocatorAt(root), project)
	sessions, err := p.ListSessions(t.Context())
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if len(sessions) != 1 {
		ids := make([]string, 0, len(sessions))
		for _, s := range sessions {
			ids = append(ids, s.ID+"@"+s.CWD)
		}
		t.Fatalf("ListSessions(project) = %v, want only the exact physical project", ids)
	}
	if sessions[0].CWD != project {
		t.Errorf("kept session CWD = %q, want %q", sessions[0].CWD, project)
	}

	// An unconstrained provider sees all three: the exclusion above is the
	// boundary predicate, not an enumeration bug.
	all := NewProvider(cb.NewLocatorAt(root), "")
	sessions, err = all.ListSessions(t.Context())
	if err != nil {
		t.Fatalf("ListSessions(unconstrained): %v", err)
	}
	if len(sessions) != 3 {
		t.Fatalf("ListSessions(unconstrained) returned %d sessions, want 3", len(sessions))
	}

	// Exact-session reads obey the same boundary.
	if _, err := p.LoadTurns(t.Context(), "aaaaaaaa-0000-4000-8000-000000000002"); !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("LoadTurns(worktree) error = %v, want ErrSessionNotFound", err)
	}
}

func TestOrphanResultAndNameMismatchWarn(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "abc-123", "/work/example-project", []string{
		`{"type":"message","role":"user","id":"u1","timestamp":1000,"cwd":"/work/example-project"}`,
		`{"type":"function_call","id":"f1","callId":"c1","name":"Read","arguments":"{\"file_path\":\"a\"}","timestamp":2000,"cwd":"/work/example-project"}`,
		`{"type":"function_call_result","id":"r1","callId":"c1","name":"Bash","status":"completed","output":{"type":"text","text":"ok"},"timestamp":3000,"cwd":"/work/example-project"}`,
		`{"type":"function_call_result","id":"r2","callId":"c2","name":"Grep","status":"completed","output":{"type":"text","text":"orphan"},"timestamp":4000,"cwd":"/work/example-project"}`,
	})
	p := NewProvider(cb.NewLocatorAt(root), "")
	turns, err := p.LoadTurns(t.Context(), "abc-123")
	if err != nil {
		t.Fatalf("LoadTurns: %v", err)
	}
	if got := countItems(turns, conversation.ItemKindToolResult); got != 2 {
		t.Errorf("tool result items = %d, want 2 (orphan preserved)", got)
	}
	warnings := strings.Join(p.Warnings(), "\n")
	if !strings.Contains(warnings, "tool name mismatch") || !strings.Contains(warnings, "unmatched function_call_result") {
		t.Errorf("warnings = %q, want name-mismatch and orphan-result diagnostics", warnings)
	}
}

func TestListSessionsWarnsOnMalformedSession(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "aaaaaaaa-0000-4000-8000-000000000001", "/work/example-project", []string{
		`{"type":"message","role":"user","id":"u1","timestamp":1000,"cwd":"/work/example-project"}`,
	})
	writeTranscript(t, root, "aaaaaaaa-0000-4000-8000-000000000002", "/work/example-project", []string{
		`{"type":"message","role":"user","id":"u2","timestamp":2000,"cwd":"/work/example-project"}`,
		`not-json`,
	})
	p := NewProvider(cb.NewLocatorAt(root), "")
	sessions, err := p.ListSessions(t.Context())
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if len(sessions) != 1 {
		t.Fatalf("ListSessions returned %d sessions, want the one healthy session", len(sessions))
	}
	warnings := strings.Join(p.Warnings(), "\n")
	if !strings.Contains(warnings, "aaaaaaaa-0000-4000-8000-000000000002") || !strings.Contains(warnings, "line 2") {
		t.Errorf("warnings = %q, want the malformed session named with its line", warnings)
	}
}

// --- CODEBUDDY-003: model, title, and token usage -------------------------

const rawUsageSource = "codebuddy:providerData.rawUsage.total_tokens"

// TestFixtureSessionMetadata covers the Session-level half of AC1/AC3: the
// title, model, CreatedAt≠UpdatedAt, and cumulative token totals are
// materialized from the fixture.
func TestFixtureSessionMetadata(t *testing.T) {
	loc, _ := installFixture(t)
	p := NewProvider(loc, fixtureCWD)

	for _, tc := range []struct {
		name    string
		session conversation.Session
	}{
		{"ListSessions", func() conversation.Session {
			sessions, err := p.ListSessions(t.Context())
			if err != nil {
				t.Fatalf("ListSessions: %v", err)
			}
			if len(sessions) != 1 {
				t.Fatalf("ListSessions returned %d sessions, want 1", len(sessions))
			}
			return sessions[0]
		}()},
		{"GetSession", func() conversation.Session {
			session, err := p.GetSession(t.Context(), fixtureSessionID)
			if err != nil {
				t.Fatalf("GetSession: %v", err)
			}
			return session
		}()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.session.Title != "Fixture: multi-turn tool call" {
				t.Errorf("Title = %q, want the ai-title value", tc.session.Title)
			}
			if tc.session.Model != "hy4-flash-free" {
				t.Errorf("Model = %q, want the first non-empty providerData.model", tc.session.Model)
			}
			if tc.session.CreatedAt.IsZero() || !tc.session.UpdatedAt.After(tc.session.CreatedAt) {
				t.Errorf("created/updated = %v / %v, want distinct timestamps", tc.session.CreatedAt, tc.session.UpdatedAt)
			}
			want := conversation.TokenUsage{
				InputTokens:           3700,
				OutputTokens:          260,
				CacheTokens:           1792,
				ReasoningOutputTokens: 76,
				AggregateTokens:       3960,
				AggregateSource:       rawUsageSource,
			}
			if tc.session.TokenUsage != want {
				t.Errorf("Session.TokenUsage = %+v, want %+v", tc.session.TokenUsage, want)
			}
		})
	}
}

// TestFixtureTurnTokenUsage covers the Turn-level half of AC1: each model
// step's usage is attributed to its turn, deduped by messageId so the
// function_call.message.usage and model-usage duplicates of steps M1/M2 are
// not summed twice.
func TestFixtureTurnTokenUsage(t *testing.T) {
	loc, _ := installFixture(t)
	p := NewProvider(loc, fixtureCWD)

	turns, err := p.LoadTurns(t.Context(), fixtureSessionID)
	if err != nil {
		t.Fatalf("LoadTurns: %v", err)
	}
	if len(turns) != 2 {
		t.Fatalf("LoadTurns returned %d turns, want 2", len(turns))
	}
	want := []conversation.TokenUsage{
		{InputTokens: 2800, OutputTokens: 200, CacheTokens: 1536, ReasoningOutputTokens: 64, AggregateTokens: 3000, AggregateSource: rawUsageSource},
		{InputTokens: 900, OutputTokens: 60, CacheTokens: 256, ReasoningOutputTokens: 12, AggregateTokens: 960, AggregateSource: rawUsageSource},
	}
	for i, w := range want {
		if turns[i].TokenUsage != w {
			t.Errorf("turn %d TokenUsage = %+v, want %+v", i, turns[i].TokenUsage, w)
		}
	}
}

// TestMissingUsageIsZero covers the AC3 "缺失 usage 为零值" arm.
func TestMissingUsageIsZero(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "abc-123", "/work/example-project", []string{
		`{"type":"message","role":"user","id":"u1","timestamp":1000,"cwd":"/work/example-project"}`,
		`{"type":"message","role":"assistant","id":"a1","timestamp":2000,"cwd":"/work/example-project","content":[{"type":"output_text","text":"ok"}],"providerData":{"messageId":"m1","model":"hy4"}}`,
	})
	p := NewProvider(cb.NewLocatorAt(root), "")
	turns, err := p.LoadTurns(t.Context(), "abc-123")
	if err != nil {
		t.Fatalf("LoadTurns: %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("LoadTurns returned %d turns, want 1", len(turns))
	}
	if turns[0].TokenUsage.HasAny() {
		t.Errorf("TokenUsage = %+v, want the zero value when no usage surface exists", turns[0].TokenUsage)
	}
	session, err := p.GetSession(t.Context(), "abc-123")
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if session.TokenUsage.HasAny() {
		t.Errorf("Session.TokenUsage = %+v, want the zero value", session.TokenUsage)
	}
}

// TestNonNumericTokenFailsClosedWithLine covers the AC3 "非数值 fail-closed
// 并带行号" arm for every documented usage surface.
func TestNonNumericTokenFailsClosedWithLine(t *testing.T) {
	cases := []struct {
		name   string
		record string
		field  string
	}{
		{
			name:   "rawUsage",
			field:  "prompt_tokens",
			record: `{"type":"message","role":"assistant","id":"a1","timestamp":2000,"cwd":"/work/example-project","content":[{"type":"output_text","text":"ok"}],"providerData":{"messageId":"m1","model":"hy4","rawUsage":{"prompt_tokens":"1200","completion_tokens":80}}}`,
		},
		{
			name:   "providerData.usage",
			field:  "inputTokens",
			record: `{"type":"message","role":"assistant","id":"a1","timestamp":2000,"cwd":"/work/example-project","content":[{"type":"output_text","text":"ok"}],"providerData":{"messageId":"m1","model":"hy4","usage":{"inputTokens":"ten","outputTokens":3}}}`,
		},
		{
			name:   "function_call.message.usage",
			field:  "input_tokens",
			record: `{"type":"function_call","id":"f1","callId":"c1","name":"Read","arguments":"{\"file_path\":\"a\"}","timestamp":2000,"cwd":"/work/example-project","message":{"usage":{"input_tokens":"ten","output_tokens":3}},"providerData":{"messageId":"m1","model":"hy4"}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeTranscript(t, root, "abc-123", "/work/example-project", []string{
				`{"type":"message","role":"user","id":"u1","timestamp":1000,"cwd":"/work/example-project"}`,
				tc.record,
			})
			p := NewProvider(cb.NewLocatorAt(root), "")
			_, err := p.LoadTurns(t.Context(), "abc-123")
			if err == nil {
				t.Fatal("LoadTurns accepted a non-numeric token value")
			}
			if !strings.Contains(err.Error(), "line 2") || !strings.Contains(err.Error(), tc.field) {
				t.Errorf("error = %v, want line 2 and %q", err, tc.field)
			}
		})
	}
}

// TestListSessionsWarnsOnCorruptToken proves the listing path never silently
// drops a session whose usage value is damaged: it is skipped with a
// line-numbered diagnostic on the shared WarningRecorder.
func TestListSessionsWarnsOnCorruptToken(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "aaaaaaaa-0000-4000-8000-000000000001", "/work/example-project", []string{
		`{"type":"message","role":"user","id":"u1","timestamp":1000,"cwd":"/work/example-project"}`,
	})
	writeTranscript(t, root, "aaaaaaaa-0000-4000-8000-000000000002", "/work/example-project", []string{
		`{"type":"message","role":"user","id":"u2","timestamp":2000,"cwd":"/work/example-project"}`,
		`{"type":"message","role":"assistant","id":"a1","timestamp":3000,"cwd":"/work/example-project","content":[{"type":"output_text","text":"ok"}],"providerData":{"messageId":"m1","model":"hy4","rawUsage":{"prompt_tokens":"1200"}}}`,
	})
	p := NewProvider(cb.NewLocatorAt(root), "")
	sessions, err := p.ListSessions(t.Context())
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if len(sessions) != 1 {
		t.Fatalf("ListSessions returned %d sessions, want the one healthy session", len(sessions))
	}
	warnings := strings.Join(p.Warnings(), "\n")
	if !strings.Contains(warnings, "aaaaaaaa-0000-4000-8000-000000000002") ||
		!strings.Contains(warnings, "line 2") ||
		!strings.Contains(warnings, "prompt_tokens") {
		t.Errorf("warnings = %q, want the corrupt session named with line 2 and prompt_tokens", warnings)
	}
}

// TestUsageSurfaceFallbacks covers the documented "prefer rawUsage; fall back
// to usage; never sum both" rule for the two fallback surfaces.
func TestUsageSurfaceFallbacks(t *testing.T) {
	cases := []struct {
		name   string
		record string
		want   conversation.TokenUsage
	}{
		{
			name:   "providerData.usage",
			record: `{"type":"message","role":"assistant","id":"a1","timestamp":2000,"cwd":"/work/example-project","content":[{"type":"output_text","text":"ok"}],"providerData":{"messageId":"m1","model":"hy4","usage":{"inputTokens":10,"outputTokens":3,"totalTokens":13,"inputTokensDetails":[{"cached_tokens":4}],"outputTokensDetails":[{"reasoning_tokens":2}]}}}`,
			want: conversation.TokenUsage{
				InputTokens: 10, OutputTokens: 3, CacheTokens: 4, ReasoningOutputTokens: 2,
				AggregateTokens: 13, AggregateSource: "codebuddy:providerData.usage.totalTokens",
			},
		},
		{
			name:   "function_call.message.usage",
			record: `{"type":"function_call","id":"f1","callId":"c1","name":"Read","arguments":"{\"file_path\":\"a\"}","timestamp":2000,"cwd":"/work/example-project","message":{"usage":{"input_tokens":7,"output_tokens":2,"total_tokens":9}},"providerData":{"messageId":"m1","model":"hy4"}}`,
			want: conversation.TokenUsage{
				InputTokens: 7, OutputTokens: 2, AggregateTokens: 9,
				AggregateSource: "codebuddy:message.usage.total_tokens",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeTranscript(t, root, "abc-123", "/work/example-project", []string{
				`{"type":"message","role":"user","id":"u1","timestamp":1000,"cwd":"/work/example-project"}`,
				tc.record,
			})
			p := NewProvider(cb.NewLocatorAt(root), "")
			turns, err := p.LoadTurns(t.Context(), "abc-123")
			if err != nil {
				t.Fatalf("LoadTurns: %v", err)
			}
			if len(turns) != 1 {
				t.Fatalf("LoadTurns returned %d turns, want 1", len(turns))
			}
			if turns[0].TokenUsage != tc.want {
				t.Errorf("TokenUsage = %+v, want %+v", turns[0].TokenUsage, tc.want)
			}
		})
	}
}

// TestUsageDedupedByMessageID pins the anti-double-count rule directly: two
// records of one model step that both carry usage (rawUsage on the assistant
// message, message.usage on the tool call) count once.
func TestUsageDedupedByMessageID(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "abc-123", "/work/example-project", []string{
		`{"type":"message","role":"user","id":"u1","timestamp":1000,"cwd":"/work/example-project"}`,
		`{"type":"message","role":"assistant","id":"a1","timestamp":2000,"cwd":"/work/example-project","content":[{"type":"output_text","text":"ok"}],"providerData":{"messageId":"m1","model":"hy4","rawUsage":{"prompt_tokens":100,"completion_tokens":10,"total_tokens":110}}}`,
		`{"type":"function_call","id":"f1","callId":"c1","name":"Read","arguments":"{\"file_path\":\"a\"}","timestamp":3000,"cwd":"/work/example-project","message":{"usage":{"input_tokens":100,"output_tokens":10,"total_tokens":110}},"providerData":{"messageId":"m1","model":"hy4"}}`,
	})
	p := NewProvider(cb.NewLocatorAt(root), "")
	turns, err := p.LoadTurns(t.Context(), "abc-123")
	if err != nil {
		t.Fatalf("LoadTurns: %v", err)
	}
	want := conversation.TokenUsage{
		InputTokens: 100, OutputTokens: 10, AggregateTokens: 110, AggregateSource: rawUsageSource,
	}
	if turns[0].TokenUsage != want {
		t.Errorf("TokenUsage = %+v, want the step counted once (%+v)", turns[0].TokenUsage, want)
	}
}

// TestTitlePriority pins ai-title > summary > embedded session-meta title.
func TestTitlePriority(t *testing.T) {
	cases := []struct {
		name  string
		lines []string
		want  string
	}{
		{
			name: "ai-title wins over summary and embedded",
			lines: []string{
				`{"type":"message","role":"user","id":"u1","timestamp":1000,"cwd":"/work/example-project"}`,
				`{"type":"summary","id":"s1","timestamp":2000,"summary":"summary title"}`,
				`{"type":"session-meta","id":"m1","timestamp":3000,"meta":{"codebuddy.ai/sessionTitle":[{"type":"ai-title","id":"t0","timestamp":3000,"aiTitle":"embedded title"}]}}`,
				`{"type":"ai-title","id":"t1","timestamp":4000,"aiTitle":"generated title"}`,
			},
			want: "generated title",
		},
		{
			name: "summary wins over embedded",
			lines: []string{
				`{"type":"message","role":"user","id":"u1","timestamp":1000,"cwd":"/work/example-project"}`,
				`{"type":"summary","id":"s1","timestamp":2000,"summary":"summary title"}`,
				`{"type":"session-meta","id":"m1","timestamp":3000,"meta":{"codebuddy.ai/sessionTitle":[{"type":"ai-title","id":"t0","timestamp":3000,"aiTitle":"embedded title"}]}}`,
			},
			want: "summary title",
		},
		{
			name: "embedded title last",
			lines: []string{
				`{"type":"message","role":"user","id":"u1","timestamp":1000,"cwd":"/work/example-project"}`,
				`{"type":"session-meta","id":"m1","timestamp":3000,"meta":{"codebuddy.ai/sessionTitle":[{"type":"ai-title","id":"t0","timestamp":3000,"aiTitle":"embedded title"}]}}`,
			},
			want: "embedded title",
		},
		{
			name: "no title stays empty",
			lines: []string{
				`{"type":"message","role":"user","id":"u1","timestamp":1000,"cwd":"/work/example-project"}`,
			},
			want: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeTranscript(t, root, "abc-123", "/work/example-project", tc.lines)
			p := NewProvider(cb.NewLocatorAt(root), "")
			session, err := p.GetSession(t.Context(), "abc-123")
			if err != nil {
				t.Fatalf("GetSession: %v", err)
			}
			if session.Title != tc.want {
				t.Errorf("Title = %q, want %q", session.Title, tc.want)
			}
		})
	}
}

// ── CODEBUDDY-006: fingerprint, bounded pagination, physical boundary ───────

// writeSession writes a minimal transcript carrying the creation timestamp,
// an ai-title, and a message with the recorded cwd, so listing tests can
// control both the parsed metadata and the file's mtime (write order).
func writeSession(t *testing.T, root, id, cwd string, ts int64, title string) {
	t.Helper()
	writeTranscript(t, root, id, cwd, []string{
		fmt.Sprintf(`{"type":"session-meta","id":"meta-%s","timestamp":%d}`, id, ts),
		fmt.Sprintf(`{"id":"title-%s","type":"ai-title","aiTitle":%q,"timestamp":%d}`, id, title, ts),
		fmt.Sprintf(`{"id":"msg-%s","type":"message","role":"user","content":[{"type":"input_text","text":"hello"}],"timestamp":%d,"cwd":%q}`, id, ts, cwd),
	})
}

func listedIDs(sessions []conversation.Session) []string {
	ids := make([]string, 0, len(sessions))
	for _, session := range sessions {
		ids = append(ids, session.ID)
	}
	return ids
}

func sortedIDs(sessions []conversation.Session) string {
	ids := listedIDs(sessions)
	sort.Strings(ids)
	return strings.Join(ids, ",")
}

// TestListSessionsRecordsTranscriptFingerprint covers AC3's FTS half: both
// listing paths record the absolute transcript path in Extensions so
// ftsindex.DefaultSourceMeta can fingerprint the file's size/mtime instead of
// degrading to Session.UpdatedAt.
func TestListSessionsRecordsTranscriptFingerprint(t *testing.T) {
	loc, transcript := installFixture(t)
	p := NewProvider(loc, fixtureCWD)

	for _, tc := range []struct {
		name    string
		session func() (conversation.Session, error)
	}{
		{
			name: "ListSessions",
			session: func() (conversation.Session, error) {
				sessions, err := p.ListSessions(t.Context())
				if err != nil {
					return conversation.Session{}, err
				}
				return sessions[0], nil
			},
		},
		{
			name: "GetSession",
			session: func() (conversation.Session, error) {
				return p.GetSession(t.Context(), fixtureSessionID)
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session, err := tc.session()
			if err != nil {
				t.Fatalf("session lookup: %v", err)
			}
			var ext map[string]string
			if err := json.Unmarshal(session.Extensions, &ext); err != nil {
				t.Fatalf("Extensions is not a JSON object: %v (%s)", err, session.Extensions)
			}
			if got := ext[transcriptPathExtensionKey]; got != transcript {
				t.Errorf("Extensions[%q] = %q, want the transcript path %q", transcriptPathExtensionKey, got, transcript)
			}
		})
	}
}

// TestListSessionsPagePaginatesDeterministically covers AC2: paging with a
// small page size visits every session exactly once (mtime-ordered inventory,
// canonical order within a page) and the same cursor sequence repeats.
func TestListSessionsPagePaginatesDeterministically(t *testing.T) {
	root := t.TempDir()
	cwd := "/work/example-project"
	for i := 1; i <= 5; i++ {
		writeSession(t, root, fmt.Sprintf("page-%d", i), cwd, int64(i)*1000, fmt.Sprintf("title-%d", i))
	}
	p := NewProvider(cb.NewLocatorAt(root), cwd)

	full, err := p.ListSessions(t.Context())
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if len(full) != 5 {
		t.Fatalf("ListSessions returned %d sessions, want 5", len(full))
	}

	collect := func() []conversation.Session {
		var all []conversation.Session
		cursor := ""
		for pages := 0; ; pages++ {
			if pages > 10 {
				t.Fatal("pagination did not terminate")
			}
			page, err := p.listSessionsPage(t.Context(), conversation.SessionFilter{}, cursor, 2)
			if err != nil {
				t.Fatalf("listSessionsPage: %v", err)
			}
			if len(page.Sessions) > 2 {
				t.Fatalf("page returned %d sessions, want <= 2", len(page.Sessions))
			}
			all = append(all, page.Sessions...)
			if page.NextCursor == "" {
				return all
			}
			cursor = page.NextCursor
		}
	}

	first := collect()
	second := collect()
	if got, want := sortedIDs(first), sortedIDs(full); got != want {
		t.Errorf("paged IDs = %s, want the full listing IDs %s", got, want)
	}
	if got, want := sortedIDs(second), sortedIDs(first); got != want {
		t.Errorf("second pass IDs = %s, want the stable first pass %s", got, want)
	}
}

// TestFetchSessionsBoundedMatchesFullListingTopN covers AC2's bounded result:
// for a corpus that fits in one page, the bounded entry point is exactly the
// full listing's canonical top-N.
func TestFetchSessionsBoundedMatchesFullListingTopN(t *testing.T) {
	root := t.TempDir()
	cwd := "/work/example-project"
	for i := 1; i <= 4; i++ {
		writeSession(t, root, fmt.Sprintf("bounded-%d", i), cwd, int64(i)*1000, fmt.Sprintf("title-%d", i))
	}
	p := NewProvider(cb.NewLocatorAt(root), cwd)

	full, err := p.ListSessions(t.Context())
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	bounded, err := p.FetchSessionsBounded(t.Context(), conversation.SessionFilter{}, 2)
	if err != nil {
		t.Fatalf("FetchSessionsBounded: %v", err)
	}
	if got, want := listedIDs(bounded), listedIDs(full[:2]); !reflect.DeepEqual(got, want) {
		t.Errorf("bounded IDs = %v, want the canonical top 2 %v", got, want)
	}
}

// TestFetchSessionsBoundedContinuesPastFilteredPage covers AC2's filtered-page
// case: a match that first appears on a later page forces the bounded loop to
// follow the cursor instead of stopping at the first (non-matching) page.
func TestFetchSessionsBoundedContinuesPastFilteredPage(t *testing.T) {
	root := t.TempDir()
	cwd := "/work/example-project"
	// Written first => oldest transcript mtime => last page in inventory order.
	writeSession(t, root, "keep-late", cwd, 1000, "keep this one")
	for i := 1; i <= 3; i++ {
		writeSession(t, root, fmt.Sprintf("other-%d", i), cwd, int64(1000+i*1000), fmt.Sprintf("other-%d", i))
	}
	p := NewProvider(cb.NewLocatorAt(root), cwd)

	got, err := p.fetchSessionsBounded(t.Context(), conversation.SessionFilter{TitleContains: "keep"}, 1, 2)
	if err != nil {
		t.Fatalf("fetchSessionsBounded: %v", err)
	}
	if ids := listedIDs(got); len(ids) != 1 || ids[0] != "keep-late" {
		t.Fatalf("bounded IDs = %v, want [keep-late] from the later page", ids)
	}

	empty, err := p.fetchSessionsBounded(t.Context(), conversation.SessionFilter{TitleContains: "no-such-title"}, 1, 2)
	if err != nil {
		t.Fatalf("fetchSessionsBounded(no match): %v", err)
	}
	if len(empty) != 0 {
		t.Errorf("bounded(no match) = %v, want empty", listedIDs(empty))
	}
}

// TestListSessionsPageRejectsInvalidCursor pins the diagnostic-cursor
// contract: a malformed cursor is an error, never a silently restarted page.
func TestListSessionsPageRejectsInvalidCursor(t *testing.T) {
	root := t.TempDir()
	writeSession(t, root, "cursor-1", "/work/example-project", 1000, "one")
	p := NewProvider(cb.NewLocatorAt(root), "/work/example-project")

	for _, cursor := range []string{"not-base64!!", "bm90LWpzb24"} { // second is "not-json"
		if _, err := p.ListSessionsPage(t.Context(), conversation.SessionFilter{}, cursor); err == nil {
			t.Errorf("ListSessionsPage accepted invalid cursor %q", cursor)
		}
	}
}

// TestProjectBoundaryResolvesSymlinkedAlias covers AC3's boundary half: the
// boundary comparison is the shared exact *physical*-path predicate, so a
// transcript recorded under a symlinked spelling of the project is attributed
// to it (while the sibling/prefix isolation stays — see
// TestProjectBoundaryExactPhysicalPath).
func TestProjectBoundaryResolvesSymlinkedAlias(t *testing.T) {
	t.Setenv(projpath.WorktreeAttributionEnv, "")

	parent := t.TempDir()
	project := filepath.Join(parent, "project")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(parent, "alias")
	if err := os.Symlink(project, alias); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	root := t.TempDir()
	writeSession(t, root, "alias-session", alias, 1000, "through the alias")

	p := NewProvider(cb.NewLocatorAt(root), project)
	sessions, err := p.ListSessions(t.Context())
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if len(sessions) != 1 || sessions[0].ID != "alias-session" {
		t.Fatalf("ListSessions(project) = %v, want the alias-recorded session", listedIDs(sessions))
	}
	if _, err := p.GetSession(t.Context(), "alias-session"); err != nil {
		t.Errorf("GetSession(alias-recorded session) = %v, want the physical match", err)
	}
}
