package files

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yaleh/meta-cc/internal/conversation"
)

// TestDiscoverRolloutSessionsProjectBoundary covers the shared project-boundary
// contract (gap-agy-project-boundary-exact-path) on Codex's rollout fallback:
// filter.CWD is resolved through path.WithinProject, so the default stays an
// exact physical match, the opt-in worktree attribution admits a session
// recorded below the project's *-worktrees tree, and a prefix-similar sibling
// (repo-other) never matches.
func TestDiscoverRolloutSessionsProjectBoundary(t *testing.T) {
	base := t.TempDir()
	project := filepath.Join(base, "repo")
	worktree := filepath.Join(base, "repo-worktrees", "task-a")
	probe := filepath.Join(worktree, ".probe", "ws1")
	other := filepath.Join(base, "repo-other")
	for _, dir := range []string{project, probe, other} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	root := t.TempDir()
	writeRollout(t, root, "main", project)
	writeRollout(t, root, "worktree", probe)
	writeRollout(t, root, "other", other)

	ids := func() map[string]bool {
		t.Helper()
		sessions, _, err := DiscoverRolloutSessions(
			[]RolloutRoot{{Path: root}},
			conversation.SessionFilter{CWD: project},
		)
		if err != nil {
			t.Fatalf("DiscoverRolloutSessions: %v", err)
		}
		got := make(map[string]bool, len(sessions))
		for _, session := range sessions {
			got[session.ID] = true
		}
		return got
	}

	t.Setenv("META_CC_PROJECT_WORKTREE_ATTRIBUTION", "")
	if got := ids(); len(got) != 1 || !got["main"] {
		t.Fatalf("default boundary = %v, want only the exact-CWD session", got)
	}

	t.Setenv("META_CC_PROJECT_WORKTREE_ATTRIBUTION", "1")
	got := ids()
	if len(got) != 2 || !got["main"] || !got["worktree"] {
		t.Fatalf("opt-in boundary = %v, want the project and worktree sessions", got)
	}
	if got["other"] {
		t.Fatalf("opt-in boundary = %v, must not attribute the prefix-similar repo-other project", got)
	}
}

func writeRollout(t *testing.T, root, id, cwd string) {
	t.Helper()
	dir := filepath.Join(root, "sessions", "2026", "12", "10")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	line := `{"timestamp":"2026-12-10T09:00:00Z","type":"session_meta","payload":{"id":"` +
		id + `","cwd":"` + cwd + `"}}` + "\n"
	if err := os.WriteFile(filepath.Join(dir, id+".jsonl"), []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}
}
