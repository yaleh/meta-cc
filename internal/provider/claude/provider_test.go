package claude

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yaleh/meta-cc/internal/locator/session"

	"github.com/yaleh/meta-cc/internal/conversation"
)

// seedProjectDir creates the project-hash transcript directory that mirrors
// how Claude Code stores session JSONL under META_CC_PROJECTS_ROOT, returning
// the resolved project path (for NewProvider) and the on-disk hash directory
// (for writing session files into).
func seedProjectDir(t *testing.T, root string) (resolvedProject, projectDir string) {
	t.Helper()
	project := t.TempDir()
	resolved, err := filepath.EvalSymlinks(project)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, strings.NewReplacer("\\", "-", "/", "-", ":", "-").Replace(resolved))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return resolved, dir
}

// stubSessionJSONL returns the on-disk shape of a session Claude Code created
// but never exchanged a turn in: only mode/permission-mode/system metadata
// entries, no user/assistant messages. These are valid JSON but carry no
// queryable content, and (before the fix) poisoned every project-wide query.
func stubSessionJSONL(sessionID string) []byte {
	lines := []string{
		`{"type":"mode","sessionId":"` + sessionID + `","mode":"default"}`,
		`{"type":"permission-mode","sessionId":"` + sessionID + `","permissionMode":"default"}`,
		`{"type":"system","sessionId":"` + sessionID + `","subtype":"init"}`,
	}
	return []byte(strings.Join(lines, "\n") + "\n")
}

// sessionJSONL returns the on-disk shape of a transcript carrying one
// user/assistant exchange. For a subagent transcript the entry's sessionId is
// the PARENT session's uuid and the subagent's identity lives only in the
// filename — the layout the two real subagent transcripts on this host
// (agent-a16670a1c4453c992.jsonl, agent-ad81c407898530c85.jsonl) actually have.
func sessionJSONL(sessionID, cwd string) []byte {
	lines := []string{
		`{"type":"user","sessionId":"` + sessionID + `","cwd":"` + cwd + `","timestamp":"2026-09-17T08:00:00Z","uuid":"u1","message":{"role":"user","content":"do the thing"}}`,
		`{"type":"assistant","sessionId":"` + sessionID + `","cwd":"` + cwd + `","timestamp":"2026-09-17T08:00:01Z","uuid":"a1","parentUuid":"u1","message":{"role":"assistant","model":"claude-sonnet-5","content":[{"type":"text","text":"done"}],"usage":{"input_tokens":5,"output_tokens":7}}}`,
	}
	return []byte(strings.Join(lines, "\n") + "\n")
}

func TestProviderID(t *testing.T) {
	p := NewProvider(session.NewSessionLocator(), ".")
	if got := p.ID(); got != conversation.ProviderClaude {
		t.Fatalf("ID() = %s", got)
	}
}

func TestIsAvailable(t *testing.T) {
	root := t.TempDir()
	t.Setenv("META_CC_PROJECTS_ROOT", root)
	if !NewProvider(session.NewSessionLocator(), ".").IsAvailable(context.Background()) {
		t.Fatalf("expected available")
	}

	t.Setenv("META_CC_PROJECTS_ROOT", filepath.Join(root, "missing"))
	if NewProvider(session.NewSessionLocator(), ".").IsAvailable(context.Background()) {
		t.Fatalf("expected unavailable")
	}
}

func TestListSessionsAndLoadTurns(t *testing.T) {
	root := t.TempDir()
	project := t.TempDir()
	resolvedProject, err := filepath.EvalSymlinks(project)
	if err != nil {
		t.Fatal(err)
	}
	projectDir := filepath.Join(root, strings.NewReplacer("\\", "-", "/", "-", ":", "-").Replace(resolvedProject))
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "sample-session.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	sessionFile := filepath.Join(projectDir, "sample.jsonl")
	if err := os.WriteFile(sessionFile, data, 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("META_CC_PROJECTS_ROOT", root)
	p := NewProvider(session.NewSessionLocator(), project)
	sessions, err := p.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if len(sessions) != 1 || sessions[0].Provider != conversation.ProviderClaude {
		t.Fatalf("unexpected sessions: %#v", sessions)
	}

	turns, err := p.LoadTurns(context.Background(), sessions[0].ID)
	if err != nil {
		t.Fatalf("LoadTurns: %v", err)
	}
	if len(turns) != 2 && len(turns) != 1 {
		t.Fatalf("unexpected turns: %#v", turns)
	}
	if len(turns) > 0 && len(turns[0].ToolCalls) > 0 && turns[0].ToolCalls[0].Name != "Grep" {
		t.Fatalf("unexpected tool call: %#v", turns[0].ToolCalls[0])
	}
}
