package path

import (
	"os"
	"path/filepath"
	"testing"
)

// seedBoundaryLayout creates a project and a linked-worktree layout:
// <base>/repo (the project) and <base>/repo-worktrees/<name> (a worktree;
// its .git entry marks it as one).
func seedBoundaryLayout(t *testing.T) (base, project, worktree string) {
	t.Helper()
	base = t.TempDir()
	project = filepath.Join(base, "repo")
	worktree = filepath.Join(base, "repo-worktrees", "task-a")
	for _, dir := range []string{project, worktree, filepath.Join(worktree, ".probe", "ws1")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// Linked worktree roots carry a .git entry; ProjectPaths keys on it.
	if err := os.WriteFile(filepath.Join(worktree, ".git"), []byte("gitdir: /elsewhere\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return base, project, worktree
}

func TestWithinProject_ExactPhysicalPath(t *testing.T) {
	base, project, worktree := seedBoundaryLayout(t)
	other := filepath.Join(base, "repo-other")
	adjacent := filepath.Join(base, "repo2")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(adjacent, 0o755); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		cwd     string
		project string
		want    bool
	}{
		{"exact", project, project, true},
		{"exact cleaned", filepath.Join(project, "."), project, true},
		{"child is not the project", filepath.Join(project, "sub"), project, false},
		{"prefix-similar sibling", other, project, false},
		{"numeric suffix", adjacent, project, false},
		{"sibling of parent", filepath.Join(filepath.Dir(base), "repo"), project, false},
		{"worktree is separate by default", worktree, project, false},
		{"worktree descendant is separate by default", filepath.Join(worktree, ".probe", "ws1"), project, false},
		{"unknown cwd is kept", "", project, true},
		{"no requested boundary keeps everything", project, "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(WorktreeAttributionEnv, "")
			if got := WithinProject(tc.cwd, tc.project); got != tc.want {
				t.Errorf("WithinProject(%q, %q) = %v, want %v", tc.cwd, tc.project, got, tc.want)
			}
		})
	}
}

func TestWithinProject_ResolvesSymlinkedAlias(t *testing.T) {
	base, project, _ := seedBoundaryLayout(t)
	link := filepath.Join(base, "repo-link")
	if err := os.Symlink(project, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if !WithinProject(link, project) || !WithinProject(project, link) {
		t.Errorf("symlinked alias %q and target %q must be the same physical project", link, project)
	}
}

func TestWithinProject_WorktreeAttributionOptIn(t *testing.T) {
	base, project, worktree := seedBoundaryLayout(t)
	worktreeRoot := filepath.Join(base, "repo-worktrees")
	evil := filepath.Join(base, "repo-worktrees-evil", "task-a")
	if err := os.MkdirAll(evil, 0o755); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		cwd  string
		want bool
	}{
		{"worktree root attributed", worktree, true},
		{"worktree descendant attributed", filepath.Join(worktree, ".probe", "ws1"), true},
		{"worktrees root itself is not a session project", worktreeRoot, false},
		{"prefix-similar worktrees dir not attributed", evil, false},
		{"exact project still matches", project, true},
		{"unrelated project still excluded", filepath.Join(base, "elsewhere"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := WithinProjectWith(tc.cwd, project, BoundaryOptions{AttributeWorktrees: true}); got != tc.want {
				t.Errorf("WithinProjectWith(%q, %q, attribution) = %v, want %v", tc.cwd, project, got, tc.want)
			}
		})
	}
}

func TestWithinProject_EnvEnablesAttribution(t *testing.T) {
	_, project, worktree := seedBoundaryLayout(t)

	t.Setenv(WorktreeAttributionEnv, "")
	if WithinProject(worktree, project) {
		t.Fatal("worktree attributed without the opt-in env")
	}
	t.Setenv(WorktreeAttributionEnv, "1")
	if !WithinProject(worktree, project) {
		t.Fatal("worktree not attributed with the opt-in env")
	}
	t.Setenv(WorktreeAttributionEnv, "yes")
	if !WithinProject(worktree, project) {
		t.Fatal("worktree not attributed with env=yes")
	}
}

func TestProjectPaths(t *testing.T) {
	base, project, worktree := seedBoundaryLayout(t)
	// A directory under the worktrees root without a .git entry is not a
	// linked worktree and must not contribute a corpus.
	stray := filepath.Join(base, "repo-worktrees", "not-a-worktree")
	if err := os.MkdirAll(stray, 0o755); err != nil {
		t.Fatal(err)
	}

	defaultPaths := ProjectPathsWith(project, BoundaryOptions{})
	if len(defaultPaths) != 1 || defaultPaths[0] != PhysicalPath(project) {
		t.Fatalf("default ProjectPaths = %v, want just the physical project", defaultPaths)
	}

	paths := ProjectPathsWith(project, BoundaryOptions{AttributeWorktrees: true})
	want := map[string]bool{PhysicalPath(project): true, PhysicalPath(worktree): true}
	if len(paths) != len(want) {
		t.Fatalf("attributed ProjectPaths = %v, want project + one worktree", paths)
	}
	for _, got := range paths {
		if !want[got] {
			t.Errorf("unexpected corpus path %q in %v", got, paths)
		}
	}
}
