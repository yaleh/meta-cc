package locator

import (
	"os"
	"path/filepath"
	"testing"
)

// TestPhysicalPath_CleansAndAbsolutizes pins the Abs half of the contract: an
// absolute but unclean path is returned cleaned.
func TestPhysicalPath_CleansAndAbsolutizes(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "sub", "..", "leaf")

	if got, want := PhysicalPath(input), filepath.Join(dir, "leaf"); got != want {
		t.Errorf("PhysicalPath(%q) = %q, want cleaned %q", input, got, want)
	}
}

// TestPhysicalPath_ResolvesSymlink pins the physical half: a symlinked alias
// resolves to its target, which is what makes an aliased project path compare
// equal to the sessions corpus that PathToHash keys by the physical form.
func TestPhysicalPath_ResolvesSymlink(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real")
	if err := os.Mkdir(real, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	want, err := filepath.EvalSymlinks(real)
	if err != nil {
		t.Fatalf("EvalSymlinks(%q): %v", real, err)
	}
	if got := PhysicalPath(link); got != want {
		t.Errorf("PhysicalPath(%q) = %q, want the physical target %q", link, got, want)
	}
}

// TestPhysicalPath_NonexistentFallsBackToAbs pins the fallback: when symlink
// resolution fails (the path does not exist) the Abs'd path is returned, so a
// genuinely nonexistent path stays the caller's existing loud, named miss
// instead of being masked into an empty result.
func TestPhysicalPath_NonexistentFallsBackToAbs(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist")

	got := PhysicalPath(missing)
	if !filepath.IsAbs(got) {
		t.Fatalf("PhysicalPath(%q) = %q, want an absolute path", missing, got)
	}
	if got != missing {
		t.Errorf("PhysicalPath(%q) = %q, want the Abs'd path %q", missing, got, missing)
	}
}
