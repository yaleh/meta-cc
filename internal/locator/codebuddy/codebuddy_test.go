package codebuddy

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestNewLocatorAtAndEnvOverride(t *testing.T) {
	root := t.TempDir()

	if got := NewLocatorAt(root).Root(); got != root {
		t.Fatalf("NewLocatorAt(%q).Root() = %q", root, got)
	}

	t.Setenv(CodebuddyRootEnv, root)
	if got := NewLocator().Root(); got != root {
		t.Fatalf("NewLocator().Root() with %s = %q, want %q", CodebuddyRootEnv, got, root)
	}
}

func TestEncodeProjectDir(t *testing.T) {
	cases := map[string]string{
		"/work/example-project":        "work-example-project",
		"/tmp":                         "tmp",
		"/data/home/yale/work/meta-cc": "data-home-yale-work-meta-cc",
	}
	for cwd, want := range cases {
		if got := EncodeProjectDir(cwd); got != want {
			t.Errorf("EncodeProjectDir(%q) = %q, want %q", cwd, got, want)
		}
	}
	if got := EncodeProjectDir(""); got != "" {
		t.Errorf("EncodeProjectDir(\"\") = %q, want empty", got)
	}
}

func TestTranscriptPathRejectsUnsafeIDs(t *testing.T) {
	loc := NewLocatorAt(t.TempDir())
	unsafe := []string{
		"",
		"..",
		"../escape",
		"a/b",
		"/etc/passwd",
		"a b",
		"a.b",
		"a\x00b",
	}
	for _, id := range unsafe {
		if _, err := loc.TranscriptPath("/work/example-project", id); err == nil {
			t.Errorf("TranscriptPath accepted unsafe id %q", id)
		}
	}
}

func TestTranscriptPath(t *testing.T) {
	root := t.TempDir()
	loc := NewLocatorAt(root)
	got, err := loc.TranscriptPath("/work/example-project", "abc-123")
	if err != nil {
		t.Fatalf("TranscriptPath: %v", err)
	}
	want := filepath.Join(root, "projects", "work-example-project", "abc-123.jsonl")
	if got != want {
		t.Fatalf("TranscriptPath = %q, want %q", got, want)
	}
	if _, err := loc.TranscriptPath("", "abc-123"); err == nil {
		t.Fatal("TranscriptPath accepted an empty cwd")
	}
	if _, err := (*Locator)(nil).TranscriptPath("/w", "abc"); err == nil {
		t.Fatal("nil locator TranscriptPath did not fail")
	}
}

func TestFindTranscriptScansProjectDirs(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "projects", "work-example-project")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "abc-123.jsonl")
	if err := os.WriteFile(want, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	loc := NewLocatorAt(root)
	got, err := loc.FindTranscript("abc-123")
	if err != nil {
		t.Fatalf("FindTranscript: %v", err)
	}
	if got != want {
		t.Fatalf("FindTranscript = %q, want %q", got, want)
	}

	_, err = loc.FindTranscript("does-not-exist")
	if !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("FindTranscript(missing) error = %v, want ErrSessionNotFound", err)
	}
	if _, err := loc.FindTranscript("../escape"); err == nil {
		t.Fatal("FindTranscript accepted a traversal id")
	}
}

func TestListProjectDirsAndAvailable(t *testing.T) {
	root := t.TempDir()
	loc := NewLocatorAt(root)

	dirs, err := loc.ListProjectDirs()
	if err != nil {
		t.Fatalf("ListProjectDirs on missing tree: %v", err)
	}
	if len(dirs) != 0 {
		t.Fatalf("ListProjectDirs on missing tree = %v, want empty", dirs)
	}
	if loc.Available() {
		t.Fatal("Available() = true with no projects tree")
	}

	dir := filepath.Join(root, "projects", "work-example-project")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "abc-123.jsonl"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	dirs, err = loc.ListProjectDirs()
	if err != nil || len(dirs) != 1 || dirs[0] != dir {
		t.Fatalf("ListProjectDirs = %v, %v; want [%s]", dirs, err, dir)
	}
	if !loc.Available() {
		t.Fatal("Available() = false with a transcript present")
	}
}

func TestFindTranscriptUnreadableProjectDir(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: permission bits are not enforced")
	}
	root := t.TempDir()
	dir := filepath.Join(root, "projects", "locked")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

	loc := NewLocatorAt(root)
	if _, err := loc.FindTranscript("abc-123"); err == nil {
		t.Fatal("FindTranscript did not surface an unreadable projects directory")
	}
}
