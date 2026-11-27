package templates

import "testing"

// TestTemplatesNonEmpty is a smoke check that each provider's template catalog
// still exposes its characteristic filters after the split.
func TestTemplatesNonEmpty(t *testing.T) {
	claude := DefaultClaudeQueryTemplates()
	for _, key := range []string{"user_messages", "assistant_messages", "tool_errors", "time_range", "smart_file_filter"} {
		if _, ok := claude[key]; !ok {
			t.Errorf("DefaultClaudeQueryTemplates missing %q", key)
		}
	}

	codex := CodexQueryTemplates()
	for _, key := range []string{"user_messages", "assistant_messages", "tool_errors", "time_range"} {
		if _, ok := codex[key]; !ok {
			t.Errorf("CodexQueryTemplates missing %q", key)
		}
	}
}
