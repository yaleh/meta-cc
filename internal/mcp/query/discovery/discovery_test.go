package discovery

import (
	"context"
	"testing"
)

// TestBuildDirectoryResultRejectsInvalidProvider pins the exact error message
// callers have always received for an unknown provider, so the package split
// did not drift the dispatch surface.
func TestBuildDirectoryResultRejectsInvalidProvider(t *testing.T) {
	_, err := BuildDirectoryResult(context.Background(), "bogus", "project", "")
	if err == nil {
		t.Fatal("expected error for invalid provider")
	}
	want := `invalid provider "bogus": must be "claude", "codex", "agy", "codebuddy", or "all"`
	if err.Error() != want {
		t.Errorf("error = %q, want %q", err.Error(), want)
	}
}
