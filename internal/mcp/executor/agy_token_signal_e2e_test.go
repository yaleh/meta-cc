package executor

// End-to-end coverage for the agy token signal (gap-agy-token-usage-and-model-
// never-parsed): a real agy store layout on disk is read through the real
// provider registry and the real MCP handlers, so the assertion is about the
// query_session_signals(type="tokens") contract rather than about the parser
// alone. The store is a transcript-only fixture root injected with
// META_CC_AGY_ROOT, which is how the provider resolves its root in production.

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/yaleh/meta-cc/internal/conversation"
)

const agyTokenTranscript = `{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T03:21:49Z","content":"<USER_REQUEST>call the tool</USER_REQUEST>"}
{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T03:21:50Z","model":"gpt-6.1-sol","input_tokens":15200,"cache_read_tokens":0,"output_tokens":34,"content":"ok"}
`

// writeAgySummaries writes the contract-confirmed summaries database so the
// session row records the project workspace — the same layout the real
// measured session (gap-agy-token-usage-and-model-never-parsed) has.
func writeAgySummaries(t *testing.T, root, id, project string) {
	t.Helper()
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("mkdir agy root: %v", err)
	}
	db, err := sql.Open("sqlite", filepath.Join(root, "conversation_summaries.db"))
	if err != nil {
		t.Fatalf("open summaries db: %v", err)
	}
	defer db.Close()
	for _, stmt := range []string{
		`CREATE TABLE search_schema_version (version INTEGER)`,
		`CREATE TABLE conversation_summaries (conversation_id TEXT, title TEXT, workspace_uris TEXT, last_modified_time TEXT)`,
		`INSERT INTO search_schema_version(version) VALUES (3)`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("exec %q: %v", stmt, err)
		}
	}
	if _, err := db.Exec(
		`INSERT INTO conversation_summaries(conversation_id, title, workspace_uris, last_modified_time) VALUES (?, ?, ?, ?)`,
		id, "token session", `["file://`+project+`"]`, "2026-12-10 03:21:52.747069452+00:00",
	); err != nil {
		t.Fatalf("insert summary row: %v", err)
	}
}

func writeAgyTranscript(t *testing.T, root, id, content string) {
	t.Helper()
	path := filepath.Join(root, "brain", id, ".system_generated", "logs", "transcript.jsonl")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir agy transcript dir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write agy transcript: %v", err)
	}
}

// numericInt normalizes the numeric types that can survive gojq evaluation.
func numericInt(v interface{}) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int64:
		return int(n), true
	case float64:
		return int(n), true
	default:
		return 0, false
	}
}

func TestAgyTokenSignalE2E(t *testing.T) {
	root := t.TempDir()
	project := t.TempDir()
	const id = "agy-token-session"
	writeAgyTranscript(t, root, id, agyTokenTranscript)
	writeAgySummaries(t, root, id, project)
	t.Setenv("META_CC_AGY_ROOT", root)

	e := NewToolExecutor()
	tests := []struct {
		name string
		args map[string]interface{}
	}{
		{
			// The listing path: providerrecords.Build -> ListSessions (model
			// head scan) -> LoadTurns (per-turn usage) -> Normalize.
			name: "project scoped",
			args: map[string]interface{}{"type": "tokens", "provider": "agy", "working_dir": project},
		},
		{
			// The exact-session fast path: GetSession (model + session
			// aggregate) -> LoadTurns -> Normalize.
			name: "exact session",
			args: map[string]interface{}{"type": "tokens", "provider": "agy", "working_dir": project, "session_id": id},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := handleQuerySessionSignals(e, "project", tc.args)
			if err != nil {
				t.Fatalf("query_session_signals(tokens): %v", err)
			}
			if len(res.Entries) != 1 {
				t.Fatalf("tokens entries = %d, want 1: %#v (warnings: %v)", len(res.Entries), res.Entries, res.Warnings)
			}
			entry, ok := res.Entries[0].(map[string]interface{})
			if !ok {
				t.Fatalf("entry shape = %#v", res.Entries[0])
			}
			if entry["type"] != "assistant" || entry["provider"] != conversation.ProviderAgy || entry["session_id"] != id {
				t.Fatalf("entry identity = %#v, want an agy assistant record for %s", entry, id)
			}
			message, _ := entry["message"].(map[string]interface{})
			if message["model"] != "gpt-6.1-sol" {
				t.Errorf("message.model = %v, want gpt-6.1-sol", message["model"])
			}
			usage, ok := message["usage"].(map[string]interface{})
			if !ok {
				t.Fatalf("message.usage missing: %#v", message)
			}
			if got, _ := numericInt(usage["input_tokens"]); got != 15200 {
				t.Errorf("usage.input_tokens = %v, want 15200", usage["input_tokens"])
			}
			if got, _ := numericInt(usage["output_tokens"]); got != 34 {
				t.Errorf("usage.output_tokens = %v, want 34", usage["output_tokens"])
			}
			if got, ok := numericInt(usage["cache_tokens"]); !ok || got != 0 {
				t.Errorf("usage.cache_tokens = %v, want 0", usage["cache_tokens"])
			}
		})
	}

	// query_sessions with an exact session_id surfaces the session-level
	// cumulative totals the provider materialized in GetSession.
	res, err := handleQuerySessions(e, "project", map[string]interface{}{
		"provider": "agy", "working_dir": project, "session_id": id,
	})
	if err != nil {
		t.Fatalf("query_sessions: %v", err)
	}
	if len(res.Entries) != 1 {
		t.Fatalf("query_sessions entries = %d, want 1: %#v", len(res.Entries), res.Entries)
	}
	entry, _ := res.Entries[0].(map[string]interface{})
	if entry["model"] != "gpt-6.1-sol" {
		t.Errorf("query_sessions model = %v, want gpt-6.1-sol", entry["model"])
	}
	if got, _ := numericInt(entry["input_tokens"]); got != 15200 {
		t.Errorf("query_sessions input_tokens = %v, want 15200", entry["input_tokens"])
	}
	if got, _ := numericInt(entry["output_tokens"]); got != 34 {
		t.Errorf("query_sessions output_tokens = %v, want 34", entry["output_tokens"])
	}
}

// TestAgyTokenSignalCorruptFailsClosed proves a damaged token value is never
// silently reported as zero usage: the listing path records a line-numbered
// warning and an exact-session query fails with the same diagnostic.
func TestAgyTokenSignalCorruptFailsClosed(t *testing.T) {
	root := t.TempDir()
	project := t.TempDir()
	const id = "agy-corrupt-token"
	writeAgyTranscript(t, root, id, strings.Join([]string{
		`{"step_index":0,"type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T03:21:49Z","content":"hi"}`,
		`{"step_index":1,"type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T03:21:50Z","model":"gpt-6.1-sol","input_tokens":"15200","output_tokens":34}`,
	}, "\n"))
	writeAgySummaries(t, root, id, project)
	t.Setenv("META_CC_AGY_ROOT", root)

	e := NewToolExecutor()

	res, err := handleQuerySessionSignals(e, "project", map[string]interface{}{
		"type": "tokens", "provider": "agy", "working_dir": project,
	})
	if err != nil {
		t.Fatalf("listing must tolerate one corrupt session via a warning, got error: %v", err)
	}
	if len(res.Entries) != 0 {
		t.Fatalf("corrupt session produced token entries: %#v", res.Entries)
	}
	joined := strings.Join(res.Warnings, "\n")
	if !strings.Contains(joined, "line 2") || !strings.Contains(joined, "input_tokens") {
		t.Fatalf("warnings = %v, want a line-2/input_tokens diagnostic", res.Warnings)
	}

	_, err = handleQuerySessionSignals(e, "project", map[string]interface{}{
		"type": "tokens", "provider": "agy", "working_dir": project, "session_id": id,
	})
	if err == nil {
		t.Fatal("exact-session token query accepted a corrupt transcript")
	}
	for _, want := range []string{"line 2", "input_tokens"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error = %q, want it to mention %q", err, want)
		}
	}
}
