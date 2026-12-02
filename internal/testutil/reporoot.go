package testutil

import (
	"os"
	"path/filepath"
	"testing"
)

// RepoRoot resolves the module root relative to the calling test package's
// working directory. It assumes the caller lives two directories below the
// module root (e.g. cmd/mcp-server, internal/release), which is where `go test`
// runs the test binary, and verifies the resolved directory contains go.mod.
//
// This is the single definition shared by test packages; do not copy the body
// into another package.
func RepoRoot(t testing.TB) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	root, err := filepath.Abs(filepath.Join(wd, "..", ".."))
	if err != nil {
		t.Fatalf("resolving repo root from %s: %v", wd, err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("could not locate repo root (no go.mod) starting from %s: %v", wd, err)
	}
	return root
}
