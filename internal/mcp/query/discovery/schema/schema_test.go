package schema

import "testing"

// TestSchemasNonEmpty is a smoke check that each provider's JSONL schema
// documentation still exposes its characteristic field groups after the split.
func TestSchemasNonEmpty(t *testing.T) {
	claude := ClaudeJSONLSchema()
	for _, key := range []string{"common_fields", "user_message_fields", "assistant_message_fields", "tool_fields"} {
		if _, ok := claude[key]; !ok {
			t.Errorf("ClaudeJSONLSchema missing %q", key)
		}
	}

	codex := CodexJSONLSchema()
	for _, key := range []string{"common_fields", "legacy_response_item_fields", "legacy_event_msg_fields", "new_schema_fields"} {
		if _, ok := codex[key]; !ok {
			t.Errorf("CodexJSONLSchema missing %q", key)
		}
	}
}
