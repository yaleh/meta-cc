package main

// MCP-level integration tests for the agy provider: the committed JSONL
// fixtures in tests/fixtures/agy are materialized into a temporary
// contract-confirmed agy store, then queried through the same executor the MCP
// server uses (query_sessions / query_session_content). This is what makes the
// fixtures a consumed corpus rather than files that only exist under a test
// directory.

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/yaleh/meta-cc/internal/config"
	"github.com/yaleh/meta-cc/internal/mcp/executor"
)

const agyMCPFixtureDir = "../../tests/fixtures/agy"

type agyMCPFixture struct {
	id, file, title, modified string
}

var agyMCPFixtures = []agyMCPFixture{
	{id: "agy-fixture-basic", file: "session-basic.jsonl", title: "Fixture basic conversation", modified: "2026-12-10 09:01:02+00:00"},
	{id: "agy-fixture-tools", file: "session-tools.jsonl", title: "Fixture tool conversation", modified: "2026-12-10 09:11:03+00:00"},
}

type agyMCPStore struct {
	root    string
	project string
}

// setupAgyMCPStore creates an isolated agy store populated from the committed
// fixtures and points the production locator at it through META_CC_AGY_ROOT.
// The other providers are pointed at empty directories so provider="all" is a
// deterministic agy assertion rather than a claim about the host corpus.
func setupAgyMCPStore(t *testing.T) agyMCPStore {
	t.Helper()
	root := t.TempDir()
	project := t.TempDir()

	t.Setenv("META_CC_AGY_ROOT", root)
	t.Setenv("HOME", t.TempDir())
	// A non-existent projects root makes the Claude provider report itself
	// unavailable; an existing but empty one makes it "available" and then fail
	// the whole provider="all" listing with "no sessions found".
	t.Setenv("META_CC_PROJECTS_ROOT", filepath.Join(t.TempDir(), "missing-projects-root"))
	t.Setenv("CODEX_HOME", t.TempDir())

	createAgyMCPSummaries(t, root)
	for _, fixture := range agyMCPFixtures {
		installAgyMCPFixture(t, root, project, fixture)
	}
	return agyMCPStore{root: root, project: project}
}

func installAgyMCPFixture(t *testing.T, root, project string, fixture agyMCPFixture) {
	t.Helper()
	content := readAgyMCPFixture(t, fixture.file)
	writeAgyMCPFile(t, filepath.Join(root, "brain", fixture.id, ".system_generated", "logs", "transcript.jsonl"), content)
	writeAgyMCPConversationVersion(t, root, fixture.id, 1)
	insertAgyMCPSummary(t, root, fixture.id, fixture.title, project, fixture.modified)
}

func readAgyMCPFixture(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(agyMCPFixtureDir, name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	if strings.TrimSpace(string(raw)) == "" {
		t.Fatalf("fixture %s is empty", name)
	}
	return string(raw)
}

func writeAgyMCPFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func createAgyMCPSummaries(t *testing.T, root string) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(root, "conversation_summaries.db"))
	if err != nil {
		t.Fatalf("open summaries db: %v", err)
	}
	defer db.Close()
	for _, statement := range []string{
		`CREATE TABLE search_schema_version (version INTEGER)`,
		`CREATE TABLE conversation_summaries (conversation_id TEXT, title TEXT, workspace_uris TEXT, last_modified_time TEXT)`,
		`INSERT INTO search_schema_version(version) VALUES (3)`,
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("exec %q: %v", statement, err)
		}
	}
}

func insertAgyMCPSummary(t *testing.T, root, id, title, project, modified string) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(root, "conversation_summaries.db"))
	if err != nil {
		t.Fatalf("open summaries db: %v", err)
	}
	defer db.Close()
	if _, err := db.Exec(
		`INSERT INTO conversation_summaries(conversation_id, title, workspace_uris, last_modified_time) VALUES (?, ?, ?, ?)`,
		id, title, `["file://`+project+`"]`, modified,
	); err != nil {
		t.Fatalf("insert summary row for %s: %v", id, err)
	}
}

func writeAgyMCPConversationVersion(t *testing.T, root, id string, version int) {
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
	if _, err := db.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, version)); err != nil {
		t.Fatalf("set user_version: %v", err)
	}
}

func agyMCPEntry(t *testing.T, raw interface{}) map[string]interface{} {
	t.Helper()
	entry, ok := raw.(map[string]interface{})
	if !ok {
		rawJSON, _ := json.Marshal(raw)
		t.Fatalf("entry is %T, want map[string]interface{}: %s", raw, rawJSON)
	}
	return entry
}

// entryProvider normalizes the in-memory provider field: query_sessions emits a
// string, while normalized content records carry conversation.ProviderID.
func entryProvider(value interface{}) string {
	return fmt.Sprint(value)
}

func TestAgyMCPExplicitProviderQueriesFixtures(t *testing.T) {
	store := setupAgyMCPStore(t)
	exec := executor.NewToolExecutor()

	listing, err := exec.ExecuteToolQuery("query_sessions", "project", map[string]interface{}{
		"provider":    "agy",
		"working_dir": store.project,
	})
	if err != nil {
		t.Fatalf("query_sessions(provider=agy): %v", err)
	}
	if len(listing.Warnings) != 0 {
		t.Fatalf("query_sessions(provider=agy) warnings = %v, want none", listing.Warnings)
	}
	listed := make(map[string]bool)
	for _, raw := range listing.Entries {
		entry := agyMCPEntry(t, raw)
		if got := entryProvider(entry["provider"]); got != "agy" {
			t.Fatalf("query_sessions entry provider = %q, want agy", got)
		}
		id, _ := entry["session_id"].(string)
		listed[id] = true
	}
	for _, fixture := range agyMCPFixtures {
		if !listed[fixture.id] {
			t.Fatalf("query_sessions did not list fixture-backed session %q; entries=%v", fixture.id, listing.Entries)
		}
	}

	content, err := exec.ExecuteToolQuery("query_session_content", "project", map[string]interface{}{
		"provider":    "agy",
		"role":        "all",
		"working_dir": store.project,
	})
	if err != nil {
		t.Fatalf("query_session_content(provider=agy): %v", err)
	}
	if len(content.Entries) == 0 {
		t.Fatal("query_session_content(provider=agy) returned no unified records")
	}

	var sawUserText, sawAssistantText, sawToolUse, sawToolResultError bool
	seenSessions := make(map[string]bool)
	for _, raw := range content.Entries {
		record := agyMCPEntry(t, raw)
		if got := entryProvider(record["provider"]); got != "agy" {
			t.Fatalf("unified record provider = %q, want agy", got)
		}
		sessionID, _ := record["session_id"].(string)
		if sessionID != agyMCPFixtures[0].id && sessionID != agyMCPFixtures[1].id {
			t.Fatalf("unified record session_id = %q, want a fixture-backed session", sessionID)
		}
		seenSessions[sessionID] = true
		if turnID, _ := record["turn_id"].(string); turnID == "" {
			t.Fatalf("unified record has no turn_id: %#v", record)
		}
		if _, ok := record["seq"]; !ok {
			t.Fatalf("unified record has no seq: %#v", record)
		}

		message, _ := record["message"].(map[string]interface{})
		switch record["type"] {
		case "user":
			switch value := message["content"].(type) {
			case string:
				if strings.Contains(value, "Summarize the release notes") {
					sawUserText = true
				}
			case []interface{}:
				for _, part := range value {
					partMap, _ := part.(map[string]interface{})
					if partMap["type"] == "tool_result" && partMap["is_error"] == true {
						sawToolResultError = true
					}
				}
			}
		case "assistant":
			parts, _ := message["content"].([]interface{})
			for _, part := range parts {
				partMap, _ := part.(map[string]interface{})
				switch partMap["type"] {
				case "text":
					if text, _ := partMap["text"].(string); strings.Contains(text, "Release 1.5.28") {
						sawAssistantText = true
					}
				case "tool_use":
					sawToolUse = true
				}
			}
		}
	}
	if !sawUserText {
		t.Error("query_session_content lost the fixture user message")
	}
	if !sawAssistantText {
		t.Error("query_session_content lost the fixture assistant message")
	}
	if !sawToolUse {
		t.Error("query_session_content lost the fixture tool_use block")
	}
	if !sawToolResultError {
		t.Error("query_session_content lost the fixture failed tool_result block")
	}
	for _, fixture := range agyMCPFixtures {
		if !seenSessions[fixture.id] {
			t.Errorf("query_session_content returned no record for session %q", fixture.id)
		}
	}
}

func TestAgyMCPOmittedProviderDefaultsToAgy(t *testing.T) {
	store := setupAgyMCPStore(t)
	restore := config.SwapProcessDefault("agy")
	defer restore()

	exec := executor.NewToolExecutor()
	result, err := exec.ExecuteToolQuery("query_session_content", "project", map[string]interface{}{
		"role":        "all",
		"working_dir": store.project,
	})
	if err != nil {
		t.Fatalf("query_session_content with omitted provider: %v", err)
	}
	if len(result.Entries) == 0 {
		t.Fatal("omitted provider returned no records for an agy host")
	}
	seenSessions := make(map[string]bool)
	for _, raw := range result.Entries {
		record := agyMCPEntry(t, raw)
		if got := entryProvider(record["provider"]); got != "agy" {
			t.Fatalf("omitted provider resolved to %q, want agy", got)
		}
		sessionID, _ := record["session_id"].(string)
		seenSessions[sessionID] = true
	}
	for _, fixture := range agyMCPFixtures {
		if !seenSessions[fixture.id] {
			t.Errorf("omitted provider returned no record for session %q", fixture.id)
		}
	}
}

func TestAgyMCPProviderAllIncludesAgy(t *testing.T) {
	store := setupAgyMCPStore(t)

	exec := executor.NewToolExecutor()
	result, err := exec.ExecuteToolQuery("query_sessions", "project", map[string]interface{}{
		"provider":    "all",
		"working_dir": store.project,
	})
	if err != nil {
		t.Fatalf("query_sessions(provider=all): %v", err)
	}
	agySessions := make(map[string]bool)
	for _, raw := range result.Entries {
		entry := agyMCPEntry(t, raw)
		if entryProvider(entry["provider"]) != "agy" {
			continue
		}
		id, _ := entry["session_id"].(string)
		agySessions[id] = true
	}
	for _, fixture := range agyMCPFixtures {
		if !agySessions[fixture.id] {
			t.Errorf("provider=all did not include agy session %q; entries=%v warnings=%v", fixture.id, result.Entries, result.Warnings)
		}
	}
}

func TestAgyMCPDiagnosesDamagedAndUnsupportedSessions(t *testing.T) {
	store := setupAgyMCPStore(t)

	// A damaged transcript: the record bytes after the valid file are not JSON.
	damagedID := "agy-fixture-damaged"
	writeAgyMCPFile(t,
		filepath.Join(store.root, "brain", damagedID, ".system_generated", "logs", "transcript.jsonl"),
		readAgyMCPFixture(t, "session-basic.jsonl")+"{not json\n")
	insertAgyMCPSummary(t, store.root, damagedID, "Damaged fixture", store.project, "2026-12-10 09:20:00+00:00")

	// An unsupported per-conversation version: the transcript is fine, but the
	// store advertises a version this build was not verified against.
	unsupportedID := "agy-fixture-unsupported"
	writeAgyMCPFile(t,
		filepath.Join(store.root, "brain", unsupportedID, ".system_generated", "logs", "transcript.jsonl"),
		readAgyMCPFixture(t, "session-tools.jsonl"))
	writeAgyMCPConversationVersion(t, store.root, unsupportedID, 2)
	insertAgyMCPSummary(t, store.root, unsupportedID, "Unsupported fixture", store.project, "2026-12-10 09:21:00+00:00")

	exec := executor.NewToolExecutor()
	result, err := exec.ExecuteToolQuery("query_session_content", "project", map[string]interface{}{
		"provider":    "agy",
		"role":        "all",
		"working_dir": store.project,
	})
	if err != nil {
		t.Fatalf("query_session_content(): %v", err)
	}
	if len(result.Entries) == 0 {
		t.Fatal("one damaged/unsupported session erased every valid fixture record instead of warning")
	}

	valid := make(map[string]bool)
	for _, raw := range result.Entries {
		record := agyMCPEntry(t, raw)
		id, _ := record["session_id"].(string)
		valid[id] = true
	}
	for _, fixture := range agyMCPFixtures {
		if !valid[fixture.id] {
			t.Errorf("expected valid fixture session %q to survive the damaged-store query", fixture.id)
		}
	}

	warnings := strings.Join(result.Warnings, "\n")
	for _, want := range []string{damagedID, "malformed JSON", unsupportedID, "user_version=2"} {
		if !strings.Contains(warnings, want) {
			t.Errorf("diagnostic warnings = %q, want it to name %q", warnings, want)
		}
	}
}
