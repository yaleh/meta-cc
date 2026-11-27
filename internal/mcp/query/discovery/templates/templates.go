// Package templates is the single home for the jq query-template catalogs that
// the Stage-1 metadata tools return to callers. It is deliberately pure data
// with no dependencies: every function returns a freshly built map.
package templates

// DefaultClaudeQueryTemplates is the fallback template set used when
// catalog.LoadTemplates() finds nothing on disk.
func DefaultClaudeQueryTemplates() map[string]interface{} {
	return map[string]interface{}{
		"user_messages": map[string]interface{}{
			"description": "Filter for user messages",
			"filter":      "select(.type == \"user\")",
			"category":    "message_type",
		},
		"assistant_messages": map[string]interface{}{
			"description": "Filter for assistant messages",
			"filter":      "select(.type == \"assistant\")",
			"category":    "message_type",
		},
		"tool_errors": map[string]interface{}{
			"description": "Filter for tool errors",
			"filter":      "select(.type == \"user\" and (.message.content | type == \"array\")) | select(.message.content[] | select(.type == \"tool_result\" and .is_error == true))",
			"category":    "error_analysis",
		},
		"time_range": map[string]interface{}{
			"description": "Filter by time range (example: last 24 hours)",
			"filter":      "select(.timestamp >= \"2025-10-29T00:00:00Z\")",
			"category":    "time_filtering",
		},
		"smart_file_filter": map[string]interface{}{
			"description": "Smart file filtering based on metadata",
			"filter":      "# Use file metadata to construct efficient file selection",
			"category":    "file_filtering",
		},
	}
}

// CodexQueryTemplates provides jq starting points against Codex's raw
// (non-normalized) rollout schema.
func CodexQueryTemplates() map[string]interface{} {
	return map[string]interface{}{
		"user_messages": map[string]interface{}{
			"description": "Filter for user messages (legacy + new schema)",
			"filter":      `select((.type == "response_item" and .payload.type == "message" and .payload.role == "user") or (.type == "event_msg" and .payload.type == "user_message") or (.type == "item.message" and .payload.role == "user"))`,
			"category":    "message_type",
		},
		"assistant_messages": map[string]interface{}{
			"description": "Filter for assistant messages (legacy + new schema)",
			"filter":      `select((.type == "response_item" and .payload.type == "message" and .payload.role == "assistant") or (.type == "event_msg" and .payload.type == "agent_message") or (.type == "item.message" and .payload.role == "assistant"))`,
			"category":    "message_type",
		},
		"tool_errors": map[string]interface{}{
			"description": "Filter for failed tool calls (legacy + new schema)",
			"filter":      `select((.type == "response_item" and (.payload.type == "function_call_output" or .payload.type == "custom_tool_call_output") and .payload.is_error == true) or (.type == "item.tool_result" and .payload.is_error == true))`,
			"category":    "error_analysis",
		},
		"time_range": map[string]interface{}{
			"description": "Filter by time range (example: last 24 hours)",
			"filter":      "select(.timestamp >= \"2025-10-29T00:00:00Z\")",
			"category":    "time_filtering",
		},
	}
}
