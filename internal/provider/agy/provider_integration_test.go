package agy

// Provider-level integration tests: they materialize the committed JSONL
// fixtures into a contract-confirmed store (summaries SQLite DB, per-conversation
// SQLite DB, transcript tree), drive the real Provider through discovery,
// metadata, and turn loading, and then project the result through
// providerrecords.Normalize — the exact normalization the MCP query path uses.

import (
	"context"
	"strings"
	"testing"

	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/locator"
	providerrecords "github.com/yaleh/meta-cc/internal/provider/records"
)

type fixtureSession struct {
	id, title, modified string
}

var fixtureSessions = []fixtureSession{
	{id: "agy-fixture-basic", title: "Fixture basic conversation", modified: "2026-12-10 09:01:02+00:00"},
	{id: "agy-fixture-tools", title: "Fixture tool conversation", modified: "2026-12-10 09:11:03+00:00"},
}

// materializeFixtureStore writes both committed fixtures into a temporary agy
// store rooted at root, with a summaries DB whose rows point at project and
// per-conversation DBs at the supported version.
func materializeFixtureStore(t *testing.T, root, project string) {
	t.Helper()
	installAgyFixture(t, root, "agy-fixture-basic", "session-basic.jsonl")
	installAgyFixture(t, root, "agy-fixture-tools", "session-tools.jsonl")

	rows := make([]map[string]string, 0, len(fixtureSessions))
	for _, fixture := range fixtureSessions {
		rows = append(rows, map[string]string{
			"id":         fixture.id,
			"title":      fixture.title,
			"workspaces": `["file://` + project + `"]`,
			"modified":   fixture.modified,
		})
		writeConversationDB(t, root, fixture.id, supportedConversationVersion)
	}
	writeSummaries(t, root, supportedSummariesVersion, rows)
}

func TestProviderIntegrationConsumesFixturesEndToEnd(t *testing.T) {
	root := t.TempDir()
	project := t.TempDir()
	materializeFixtureStore(t, root, project)

	p := NewProvider(locator.NewAgyLocatorAt(root), project)
	ctx := context.Background()
	if !p.IsAvailable(ctx) {
		t.Fatal("provider reported the fixture-backed store unavailable")
	}

	sessions, warnings, err := p.ListSessionsFiltered(ctx, conversation.SessionFilter{CWD: project})
	if err != nil {
		t.Fatalf("ListSessionsFiltered(): %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("ListSessionsFiltered() warnings = %v, want none", warnings)
	}
	if len(sessions) != len(fixtureSessions) {
		t.Fatalf("ListSessionsFiltered() returned %d sessions, want %d: %#v", len(sessions), len(fixtureSessions), sessions)
	}

	byID := make(map[string]conversation.Session, len(sessions))
	for _, session := range sessions {
		if session.Provider != conversation.ProviderAgy {
			t.Errorf("session %s provider = %q, want agy", session.ID, session.Provider)
		}
		if session.CWD != project {
			t.Errorf("session %s cwd = %q, want %q", session.ID, session.CWD, project)
		}
		byID[session.ID] = session
	}

	sawBasicUser, sawBasicAssistant := false, false
	sawToolUse, sawFailedToolResult := false, false
	for id, wantTitles := range map[string]string{
		"agy-fixture-basic": "Fixture basic conversation",
		"agy-fixture-tools": "Fixture tool conversation",
	} {
		session, ok := byID[id]
		if !ok {
			t.Fatalf("summary-backed session %s missing from the listing", id)
		}
		if session.Title != wantTitles {
			t.Errorf("session %s title = %q, want %q", id, session.Title, wantTitles)
		}
		if _, err := p.GetSession(ctx, id); err != nil {
			t.Errorf("GetSession(%s): %v", id, err)
		}
		turns, err := p.LoadTurns(ctx, id)
		if err != nil {
			t.Fatalf("LoadTurns(%s): %v", id, err)
		}
		records := providerrecords.Normalize(session, turns)
		if len(records) == 0 {
			t.Fatalf("session %s produced no normalized records", id)
		}
		for _, record := range records {
			if got := record["provider"]; got != conversation.ProviderAgy {
				t.Fatalf("normalized record provider = %v, want agy", got)
			}
			if got := record["session_id"]; got != id {
				t.Fatalf("normalized record session_id = %v, want %q", got, id)
			}
			if turnID, _ := record["turn_id"].(string); turnID == "" {
				t.Fatalf("normalized record for %s has no turn_id", id)
			}
			if _, ok := record["seq"]; !ok {
				t.Fatalf("normalized record for %s has no seq", id)
			}
		}

		if id == "agy-fixture-basic" {
			for _, record := range records {
				switch record["type"] {
				case "user":
					if text, _ := messageContent(record).(string); strings.Contains(text, "Summarize the release notes") {
						sawBasicUser = true
					}
				case "assistant":
					if hasTextPart(t, record, "Release 1.5.28 adds configurable tool discovery") {
						sawBasicAssistant = true
					}
				}
			}
		}
		if id == "agy-fixture-tools" {
			for _, record := range records {
				switch record["type"] {
				case "assistant":
					if part := findPart(t, record, "tool_use", "list_directory"); part != nil {
						if input, ok := part["input"].(map[string]interface{}); !ok || input["path"] != "." {
							t.Fatalf("tool_use input = %#v, want path=.", part["input"])
						}
						sawToolUse = true
					}
				case "user":
					if part := findPart(t, record, "tool_result", ""); part != nil {
						if part["is_error"] == true && part["content"] == "notes.txt: permission denied" {
							sawFailedToolResult = true
						}
					}
				}
			}
		}
	}

	if !sawBasicUser {
		t.Error("normalized output lost the basic fixture's user message")
	}
	if !sawBasicAssistant {
		t.Error("normalized output lost the basic fixture's assistant text")
	}
	if !sawToolUse {
		t.Error("normalized output lost the tools fixture's tool_use block")
	}
	if !sawFailedToolResult {
		t.Error("normalized output lost the tools fixture's failed tool_result block")
	}
}

func TestProviderIntegrationProjectBoundaryExcludesOtherWorkspace(t *testing.T) {
	root := t.TempDir()
	project := t.TempDir()
	other := t.TempDir()
	installAgyFixture(t, root, "agy-fixture-basic", "session-basic.jsonl")
	installAgyFixture(t, root, "agy-fixture-tools", "session-tools.jsonl")
	writeSummaries(t, root, supportedSummariesVersion, []map[string]string{
		{"id": "agy-fixture-basic", "title": "In project", "workspaces": `["file://` + project + `"]`, "modified": "2026-12-10 09:01:02+00:00"},
		{"id": "agy-fixture-tools", "title": "Other project", "workspaces": `["file://` + other + `"]`, "modified": "2026-12-10 09:11:03+00:00"},
	})

	p := NewProvider(locator.NewAgyLocatorAt(root), project)
	sessions, err := p.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions(): %v", err)
	}
	if len(sessions) != 1 || sessions[0].ID != "agy-fixture-basic" {
		t.Fatalf("ListSessions() = %#v, want only the project fixture", sessions)
	}
}

// messageContent returns a normalized record's message.content.
func messageContent(record map[string]interface{}) interface{} {
	message, _ := record["message"].(map[string]interface{})
	if message == nil {
		return nil
	}
	return message["content"]
}

// contentParts returns message.content when it is the array form used for
// assistant tool blocks and tool results.
func contentParts(record map[string]interface{}) []interface{} {
	parts, _ := messageContent(record).([]interface{})
	return parts
}

func hasTextPart(t *testing.T, record map[string]interface{}, want string) bool {
	t.Helper()
	part := findPart(t, record, "text", "")
	if part == nil {
		return false
	}
	text, _ := part["text"].(string)
	return strings.Contains(text, want)
}

// findPart returns the first message.content element with the given type and,
// when non-empty, name.
func findPart(t *testing.T, record map[string]interface{}, partType, name string) map[string]interface{} {
	t.Helper()
	for _, raw := range contentParts(record) {
		part, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		if part["type"] != partType {
			continue
		}
		if name != "" && part["name"] != name {
			continue
		}
		return part
	}
	return nil
}
