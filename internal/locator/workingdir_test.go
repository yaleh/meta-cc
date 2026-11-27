package locator

import (
	"os"
	"path/filepath"
	"testing"
)

// TestResolveWorkingDir_EmptyUsesProcessCWD pins the fallback half of the
// contract: no working_dir argument means the process cwd, absolutized.
func TestResolveWorkingDir_EmptyUsesProcessCWD(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}

	got, err := ResolveWorkingDir("")
	if err != nil {
		t.Fatalf("ResolveWorkingDir(\"\"): %v", err)
	}
	if !filepath.IsAbs(got) {
		t.Errorf("ResolveWorkingDir(\"\") = %q, want an absolute path", got)
	}
	if got != cwd {
		t.Errorf("ResolveWorkingDir(\"\") = %q, want the process cwd %q", got, cwd)
	}
}

// TestResolveWorkingDir_ExplicitAbsolutePathIsClientOfAbs verifies an explicit
// working_dir is absolutized and cleaned (Abs semantics), not merely passed
// through — the copy-pasted sites disagreed on whether to Abs at all.
func TestResolveWorkingDir_ExplicitAbsolutePathIsClientOfAbs(t *testing.T) {
	dir := t.TempDir()
	// A path that is absolute but not clean; filepath.Abs must Clean it.
	input := filepath.Join(dir, "sub", "..", "leaf")

	got, err := ResolveWorkingDir(input)
	if err != nil {
		t.Fatalf("ResolveWorkingDir(%q): %v", input, err)
	}
	want := filepath.Join(dir, "leaf")
	if got != want {
		t.Errorf("ResolveWorkingDir(%q) = %q, want cleaned %q", input, got, want)
	}
}

// TestResolveWorkingDir_RelativePathAnchoredAtCWD verifies a relative
// working_dir resolves against the process cwd, so every caller that omitted
// the Abs step (GetQueryFiles, the Claude provider) now sees the same path the
// sites that did Abs already produced.
func TestResolveWorkingDir_RelativePathAnchoredAtCWD(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	got, err := ResolveWorkingDir("child")
	if err != nil {
		t.Fatalf("ResolveWorkingDir(\"child\"): %v", err)
	}
	want := filepath.Join(dir, "child")
	if got != want {
		t.Errorf("ResolveWorkingDir(\"child\") = %q, want %q", got, want)
	}
}

// TestResolveWorkingDir_DoesNotEvalSymlinks pins the deliberately narrow
// contract: physical-path resolution stays with callers that need it, so this
// helper never silently changes a symlinked alias into its target.
func TestResolveWorkingDir_DoesNotEvalSymlinks(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real")
	if err := os.Mkdir(real, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	got, err := ResolveWorkingDir(link)
	if err != nil {
		t.Fatalf("ResolveWorkingDir(%q): %v", link, err)
	}
	if got != link {
		t.Errorf("ResolveWorkingDir(%q) = %q, want the unresolved link path %q", link, got, link)
	}
}
