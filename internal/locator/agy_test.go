package locator

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestNewAgyLocatorRootResolution(t *testing.T) {
	t.Setenv(AgyRootEnv, "/tmp/custom-agy-root")
	if got := NewAgyLocator().Root(); got != "/tmp/custom-agy-root" {
		t.Fatalf("Root() = %q, want /tmp/custom-agy-root", got)
	}

	t.Setenv(AgyRootEnv, "")
	t.Setenv("HOME", "/tmp/agy-home")
	root := NewAgyLocator().Root()
	want := filepath.Join("/tmp/agy-home", ".gemini", agyAppDataDir)
	if root != want {
		t.Fatalf("Root() = %q, want %q", root, want)
	}
}

func TestAgyLocatorContractPaths(t *testing.T) {
	loc := NewAgyLocatorAt("/state/agy")
	if got, want := loc.SummariesDB(), "/state/agy/conversation_summaries.db"; got != want {
		t.Errorf("SummariesDB() = %q, want %q", got, want)
	}
	if got, want := loc.ConversationsDir(), "/state/agy/conversations"; got != want {
		t.Errorf("ConversationsDir() = %q, want %q", got, want)
	}
	if got, want := loc.BrainDir(), "/state/agy/brain"; got != want {
		t.Errorf("BrainDir() = %q, want %q", got, want)
	}

	id := "6f1d2c3b-4a5e-4f60-8a9b-0c1d2e3f4a5b"
	convDB, convErr := loc.ConversationDB(id)
	if got, want := mustPath(t, convDB, convErr), "/state/agy/conversations/"+id+".db"; got != want {
		t.Errorf("ConversationDB() = %q, want %q", got, want)
	}
	transcript, transcriptErr := loc.TranscriptPath(id)
	if got, want := mustPath(t, transcript, transcriptErr), "/state/agy/brain/"+id+"/.system_generated/logs/transcript.jsonl"; got != want {
		t.Errorf("TranscriptPath() = %q, want %q", got, want)
	}
	full, fullErr := loc.TranscriptFullPath(id)
	if got, want := mustPath(t, full, fullErr), "/state/agy/brain/"+id+"/.system_generated/logs/transcript_full.jsonl"; got != want {
		t.Errorf("TranscriptFullPath() = %q, want %q", got, want)
	}
}

func mustPath(t *testing.T, path string, err error) string {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected path error: %v", err)
	}
	return path
}

func TestAgyLocatorRejectsPathEscape(t *testing.T) {
	loc := NewAgyLocatorAt("/state/agy")
	for _, id := range []string{"", "../escape", "..", ".", "a/b", "/etc/passwd", `..\windows`, "id with space", strings.Repeat("a", 129)} {
		if err := loc.ValidateSessionID(id); err == nil {
			t.Errorf("ValidateSessionID(%q) = nil, want rejection", id)
		}
		if _, err := loc.TranscriptPath(id); err == nil {
			t.Errorf("TranscriptPath(%q) = nil error, want rejection", id)
		}
		if _, err := loc.ConversationDB(id); err == nil {
			t.Errorf("ConversationDB(%q) = nil error, want rejection", id)
		}
	}
	for _, id := range []string{"abc", "6f1d2c3b-4a5e-4f60-8a9b-0c1d2e3f4a5b", "A_1-2"} {
		if err := loc.ValidateSessionID(id); err != nil {
			t.Errorf("ValidateSessionID(%q) = %v, want nil", id, err)
		}
	}
}

func TestAgyLocatorListSessionIDs(t *testing.T) {
	root := t.TempDir()
	loc := NewAgyLocatorAt(root)

	writeFile(t, filepath.Join(root, "conversations", "conv-b.db"))
	writeFile(t, filepath.Join(root, "conversations", "conv-a.db"))
	// A non-.db file and an invalid name are not session locations.
	writeFile(t, filepath.Join(root, "conversations", "notes.txt"))
	writeFile(t, filepath.Join(root, "conversations", "..db"))

	writeFile(t, filepath.Join(root, "brain", "brain-only", ".system_generated", "logs", "transcript.jsonl"))
	// A brain directory without a transcript contributes nothing.
	writeFile(t, filepath.Join(root, "brain", "empty-dir", ".system_generated", "logs", "other.log"))

	got, err := loc.ListSessionIDs()
	if err != nil {
		t.Fatalf("ListSessionIDs(): %v", err)
	}
	want := []string{"brain-only", "conv-a", "conv-b"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ListSessionIDs() = %v, want %v", got, want)
	}
}

func TestAgyLocatorAvailable(t *testing.T) {
	if NewAgyLocatorAt("").Available() {
		t.Fatal("locator with no root reported Available")
	}

	empty := t.TempDir()
	if NewAgyLocatorAt(empty).Available() {
		t.Fatal("empty root reported Available")
	}

	withSummary := t.TempDir()
	writeFile(t, filepath.Join(withSummary, "conversation_summaries.db"))
	if !NewAgyLocatorAt(withSummary).Available() {
		t.Fatal("root with summaries database reported unavailable")
	}

	withTranscript := t.TempDir()
	writeFile(t, filepath.Join(withTranscript, "brain", "s1", ".system_generated", "logs", "transcript.jsonl"))
	if !NewAgyLocatorAt(withTranscript).Available() {
		t.Fatal("root with a transcript reported unavailable")
	}
}

func TestParseAgyWorkspaceURI(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{`["file:///work/project"]`, "/work/project"},
		{`["https://example.com/x","file:///tmp/second"]`, "/tmp/second"},
		{``, ""},
		{`not-json`, ""},
		{`["https://example.com/only"]`, ""},
	}
	for _, tt := range tests {
		if got := ParseAgyWorkspaceURI(tt.in); got != tt.want {
			t.Errorf("ParseAgyWorkspaceURI(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func writeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte("{}\n"), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
