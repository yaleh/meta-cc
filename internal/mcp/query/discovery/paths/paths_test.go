package paths

import "testing"

// TestCommonDirectory covers the shared-parent detection used by the Codex
// discovery response: same directory collapses to one path, divergent
// directories collapse to nil, and an empty list also yields nil.
func TestCommonDirectory(t *testing.T) {
	if got := CommonDirectory(nil); got != nil {
		t.Errorf("CommonDirectory(nil) = %v, want nil", got)
	}
	if got := CommonDirectory([]string{"/a/b/1.jsonl", "/a/b/2.jsonl"}); got != "/a/b" {
		t.Errorf("CommonDirectory(same dir) = %v, want /a/b", got)
	}
	if got := CommonDirectory([]string{"/a/b/1.jsonl", "/a/c/2.jsonl"}); got != nil {
		t.Errorf("CommonDirectory(diverging dirs) = %v, want nil", got)
	}
}
