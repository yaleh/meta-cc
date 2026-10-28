package types

import "testing"

// TestIsErrorStatus pins the shared status contract: an unreported status ("")
// and the affirmative terminal statuses are not errors; everything else,
// including unrecognized values, is. The codex rollout reader and the session
// normalizer both depend on this exact reading.
func TestIsErrorStatus(t *testing.T) {
	tests := []struct {
		status string
		want   bool
	}{
		{"", false},
		{"completed", false},
		{"success", false},
		{"ok", false},
		{"failed", true},
		{"error", true},
		{"incomplete", true},
		{"COMPLETED", true},
	}
	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			if got := IsErrorStatus(tt.status); got != tt.want {
				t.Fatalf("IsErrorStatus(%q) = %v, want %v", tt.status, got, tt.want)
			}
		})
	}
}
