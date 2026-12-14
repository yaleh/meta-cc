package records

// Coverage for the CodeBuddy project boundary in the shared provider-record
// pipeline (CODEBUDDY-005): the CodeBuddy store is host-global, so a
// transcript that never recorded a cwd must not be attributed to a
// project-scoped Build/BuildForSession result. Every content-query surface
// (query_session_content/signals, pipeline context expansion, analysis loader)
// reads the corpus through these two functions.

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yaleh/meta-cc/internal/conversation"
	cb "github.com/yaleh/meta-cc/internal/locator/codebuddy"
	providerpkg "github.com/yaleh/meta-cc/internal/provider"
	codebuddyprovider "github.com/yaleh/meta-cc/internal/provider/codebuddy"
)

func writeCodebuddyRecordTranscript(t *testing.T, root, sessionID, cwd, body string) {
	t.Helper()
	dir := filepath.Join(root, "projects", cb.EncodeProjectDir(cwd))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, sessionID+".jsonl"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func codebuddyRecordBody(sessionID, cwd string) string {
	cwdField := ""
	if cwd != "" {
		cwdField = `,"cwd":"` + cwd + `"`
	}
	return `{"type":"session-meta","id":"rec-1","sessionId":"` + sessionID + `","timestamp":1797000000000}
{"id":"rec-2","timestamp":1797000001000,"type":"message","role":"user","content":[{"type":"input_text","text":"hello"}],"sessionId":"` + sessionID + `"` + cwdField + `}
`
}

// TestBuild_CodebuddyExcludesUnknownCWDSessions proves a project-scoped Build
// only normalizes the project's attributable sessions; a cwd-less transcript
// from the host-global store is excluded.
func TestBuild_CodebuddyExcludesUnknownCWDSessions(t *testing.T) {
	root := t.TempDir()
	t.Setenv(cb.CodebuddyRootEnv, root)
	project := t.TempDir()
	otherProject := t.TempDir()

	writeCodebuddyRecordTranscript(t, root, "sess-ok", project, codebuddyRecordBody("sess-ok", project))
	writeCodebuddyRecordTranscript(t, root, "sess-nocwd", otherProject, codebuddyRecordBody("sess-nocwd", ""))

	registry := providerpkg.NewRegistry(codebuddyprovider.NewProvider(cb.NewLocatorAt(root), project))
	built, _, err := Build(context.Background(), registry, []conversation.ProviderID{conversation.ProviderCodebuddy}, "project", project)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(built) == 0 {
		t.Fatal("expected the project's attributable session to produce records")
	}
	for _, rec := range built {
		if rec["session_id"] == "sess-nocwd" {
			t.Fatal("a transcript with no recorded cwd must not join a project-scoped result")
		}
	}
}

// TestBuildForSession_CodebuddyUnknownCWDWarns proves the exact-session path is
// fail-closed and visible: the cwd-less session is refused with a warning
// instead of being attributed to the requested project.
func TestBuildForSession_CodebuddyUnknownCWDWarns(t *testing.T) {
	root := t.TempDir()
	t.Setenv(cb.CodebuddyRootEnv, root)
	project := t.TempDir()
	otherProject := t.TempDir()
	writeCodebuddyRecordTranscript(t, root, "sess-nocwd", otherProject, codebuddyRecordBody("sess-nocwd", ""))

	registry := providerpkg.NewRegistry(codebuddyprovider.NewProvider(cb.NewLocatorAt(root), project))
	built, warnings, err := BuildForSession(context.Background(), registry, []conversation.ProviderID{conversation.ProviderCodebuddy}, "sess-nocwd", project)
	if err == nil {
		t.Fatal("expected an error: the only matching session is outside the project boundary")
	}
	if len(built) != 0 {
		t.Fatalf("expected no records, got %d", len(built))
	}
	if !strings.Contains(strings.Join(warnings, "\n"), "has no recorded cwd; excluded from project-scoped lookup") {
		t.Fatalf("expected a visible no-recorded-cwd warning, got %v", warnings)
	}
}
