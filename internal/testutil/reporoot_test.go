package testutil

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRepoRootResolvesModuleRoot(t *testing.T) {
	root := RepoRoot(t)
	if !filepath.IsAbs(root) {
		t.Fatalf("RepoRoot returned a non-absolute path: %q", root)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("RepoRoot did not resolve a directory containing go.mod: %v", err)
	}
}
