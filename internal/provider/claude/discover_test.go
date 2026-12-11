package claude

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yaleh/meta-cc/internal/locator/session"
)

// TestGetSessionEnforcesWorkingDirBoundary is the DIR-032 cwd-boundary
// regression test for a real gap findSessionFile had: it called
// session.FromSessionID (a global, unscoped search across every
// project-hash directory) and returned whatever it found with no
// comparison against p.workingDir — the same class of cross-project leak
// DIR-030's adversarial audit found and fixed on the
// provider_query.go/ExecuteQueryForSession path, just not yet exercised on
// this constructor-level GetSession path. This seeds two distinct projects
// with their own sessions and proves a Provider scoped to project A cannot
// resolve project B's session_id via GetSession, even though
// FromSessionID alone would happily find it.
func TestGetSessionEnforcesWorkingDirBoundary(t *testing.T) {
	root := t.TempDir()
	t.Setenv("META_CC_PROJECTS_ROOT", root)

	data, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "sample-session.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	const fixtureSessionID = "6a32f273-191a-49c8-a5fc-a5dcba08531a"

	// seedProject writes a copy of the fixture under its own project-hash
	// directory with a distinct session ID substituted in, so the two
	// projects' sessions are genuinely different sessions (not two copies
	// of the same one) — the realistic shape of the cross-project leak
	// this test guards against.
	seedProject := func(newSessionID string) (resolvedProject string) {
		project := t.TempDir()
		resolved, err := filepath.EvalSymlinks(project)
		if err != nil {
			t.Fatal(err)
		}
		projectDir := filepath.Join(root, strings.NewReplacer("\\", "-", "/", "-", ":", "-").Replace(resolved))
		if err := os.MkdirAll(projectDir, 0o755); err != nil {
			t.Fatal(err)
		}
		content := strings.ReplaceAll(string(data), fixtureSessionID, newSessionID)
		if err := os.WriteFile(filepath.Join(projectDir, newSessionID+".jsonl"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return resolved
	}

	projectA := seedProject("session-in-project-a")
	projectB := seedProject("session-in-project-b")

	// A Provider scoped to project A must NOT be able to resolve project
	// B's session via GetSession — before the DIR-032 fix,
	// session.FromSessionID's unscoped global search would have found it
	// anyway.
	pA := NewProvider(session.NewSessionLocator(), projectA)
	if _, err := pA.GetSession(context.Background(), "session-in-project-b"); err == nil {
		t.Fatalf("expected GetSession to reject a session_id outside the configured working_dir boundary, got no error")
	}

	// Sanity: the same lookup DOES succeed when correctly scoped to project B.
	pB := NewProvider(session.NewSessionLocator(), projectB)
	if _, err := pB.GetSession(context.Background(), "session-in-project-b"); err != nil {
		t.Fatalf("expected GetSession to succeed within the correct project boundary, got %v", err)
	}
	// And project A's own session remains reachable from project A.
	if _, err := pA.GetSession(context.Background(), "session-in-project-a"); err != nil {
		t.Fatalf("expected GetSession to succeed for project A's own session, got %v", err)
	}
}
