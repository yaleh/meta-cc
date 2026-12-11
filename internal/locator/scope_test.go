package locator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yaleh/meta-cc/internal/locator/internal/locatortest"
	"github.com/yaleh/meta-cc/internal/locator/path"
)

// TestSessionDirectoryForScope locks the single scope→session-directory
// derivation that discovery's GetDirectoryForScope and engine's
// GetQueryBaseDir now both delegate to. They were identical copies that had
// already drifted in their empty-corpus error text
// (gap-routine-architecture-analysis-dup-directory-scope-resolver); this test
// covers the moved body: both scopes resolve to the directory holding the
// project's session file.
func TestSessionDirectoryForScope(t *testing.T) {
	projectsRoot := locatortest.SetupProjectsRoot(t)
	projectPath := t.TempDir()
	projectHash := path.PathToHash(projectPath)

	sessionDir := filepath.Join(projectsRoot, projectHash)
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create session dir: %v", err)
	}
	sessionFile := filepath.Join(sessionDir, "session.jsonl")
	if err := os.WriteFile(sessionFile, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write session: %v", err)
	}

	for _, scope := range []string{"project", "session"} {
		got, err := SessionDirectoryForScope(scope, projectPath)
		if err != nil {
			t.Fatalf("scope %q: unexpected error: %v", scope, err)
		}
		if got != sessionDir {
			t.Errorf("scope %q = %q, want %q", scope, got, sessionDir)
		}
	}
}
