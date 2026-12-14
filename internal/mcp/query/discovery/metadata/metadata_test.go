package metadata

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// TestBuildMetadataResultRejectsInvalidProvider pins the exact error message
// callers have always received for an unknown provider, so the package split
// did not drift the dispatch surface.
func TestBuildMetadataResultRejectsInvalidProvider(t *testing.T) {
	_, err := BuildMetadataResult(context.Background(), "bogus", "project", "")
	if err == nil {
		t.Fatal("expected error for invalid provider")
	}
	want := `invalid provider "bogus": must be "claude", "codex", "agy", "codebuddy", or "all"`
	if err.Error() != want {
		t.Errorf("error = %q, want %q", err.Error(), want)
	}
}

// TestCountLines covers the approximate record counter moved out of the
// discovery root: a file with a trailing newline counts each record, an empty
// file counts zero, and a final line without a newline is still counted.
func TestCountLines(t *testing.T) {
	dir := t.TempDir()

	cases := map[string]struct {
		body string
		want int
	}{
		"two_trailing_newline": {"{\"a\":1}\n{\"b\":2}\n", 2},
		"empty":                {"", 0},
		"no_trailing_newline":  {"{\"a\":1}\n{\"b\":2}", 2},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(dir, name+".jsonl")
			if err := os.WriteFile(path, []byte(tc.body), 0o600); err != nil {
				t.Fatalf("write: %v", err)
			}
			got, err := CountLines(path)
			if err != nil {
				t.Fatalf("CountLines: %v", err)
			}
			if got != tc.want {
				t.Errorf("CountLines(%q) = %d, want %d", tc.body, got, tc.want)
			}
		})
	}
}
