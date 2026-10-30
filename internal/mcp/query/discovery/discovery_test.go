package discovery

import "testing"

// TestCommonDirectory covers the shared-parent detection used by the Codex
// discovery response: same directory collapses to one path, divergent
// directories collapse to nil, and an empty list also yields nil.
func TestCommonDirectory(t *testing.T) {
	if got := commonDirectory(nil); got != nil {
		t.Errorf("commonDirectory(nil) = %v, want nil", got)
	}
	if got := commonDirectory([]string{"/a/b/1.jsonl", "/a/b/2.jsonl"}); got != "/a/b" {
		t.Errorf("commonDirectory(same dir) = %v, want /a/b", got)
	}
	if got := commonDirectory([]string{"/a/b/1.jsonl", "/a/c/2.jsonl"}); got != nil {
		t.Errorf("commonDirectory(diverging dirs) = %v, want nil", got)
	}
}
