// Package schema is the single home for the JSONL record-shape documentation
// that the Stage-1 discovery tools return to callers. It is deliberately pure
// data with no dependencies: every function returns a freshly built map so a
// caller can never mutate shared documentation state.
package schema

// ClaudeJSONLSchema documents the Claude Code session JSONL record shape.
func ClaudeJSONLSchema() map[string]interface{} {
	return map[string]interface{}{
		"common_fields": []map[string]string{
			{"name": "type", "description": "Record type (user, assistant, system, summary, etc.)"},
			{"name": "timestamp", "description": "ISO8601 timestamp of the record"},
			{"name": "message", "description": "Message content with structured data"},
			{"name": "cwd", "description": "Current working directory"},
			{"name": "gitBranch", "description": "Git branch at time of record"},
		},
		"user_message_fields": []map[string]string{
			{"name": "message.content", "description": "User message content (string or array of content blocks)"},
			{"name": "message.role", "description": "Always 'user' for user messages"},
		},
		"assistant_message_fields": []map[string]string{
			{"name": "message.content", "description": "Assistant response content (array of content blocks)"},
			{"name": "message.role", "description": "Always 'assistant' for assistant messages"},
			{"name": "message.usage", "description": "Token usage statistics"},
		},
		"tool_fields": []map[string]string{
			{"name": "message.content[].type", "description": "Content block type (text, tool_use, tool_result)"},
			{"name": "message.content[].name", "description": "Tool name (for tool_use blocks)"},
			{"name": "message.content[].input", "description": "Tool input parameters (for tool_use blocks)"},
			{"name": "message.content[].is_error", "description": "Error flag (for tool_result blocks)"},
		},
	}
}

// CodexJSONLSchema documents the raw Codex rollout record shape. Codex has
// shipped two on-disk schema versions; both are documented here since a
// single rollout file only ever uses one, detected from its first line.
func CodexJSONLSchema() map[string]interface{} {
	return map[string]interface{}{
		"common_fields": []map[string]string{
			{"name": "timestamp", "description": "ISO8601 timestamp of the record"},
			{"name": "type", "description": "Record type. Legacy schema: session_meta, turn_context, event_msg, response_item. New schema: thread.started, turn.started, item.message, item.tool_call, item.tool_result, turn.completed"},
			{"name": "payload", "description": "Event-specific payload; shape depends on type (see legacy_response_item_fields / new_schema_fields)"},
		},
		"legacy_response_item_fields": []map[string]string{
			{"name": "payload.type", "description": "message | function_call | function_call_output | custom_tool_call | custom_tool_call_output | reasoning (for type == response_item)"},
			{"name": "payload.role", "description": "user | assistant | developer | system (for payload.type == message)"},
			{"name": "payload.content", "description": "Array of content blocks with .type and .text (for payload.type == message)"},
			{"name": "payload.name", "description": "Tool name (for payload.type == function_call / custom_tool_call)"},
			{"name": "payload.output", "description": "Tool output (for payload.type == function_call_output / custom_tool_call_output)"},
			{"name": "payload.is_error", "description": "Error flag (for payload.type == function_call_output / custom_tool_call_output)"},
		},
		"legacy_event_msg_fields": []map[string]string{
			{"name": "payload.type", "description": "user_message | agent_message | token_count | task_started (for type == event_msg)"},
			{"name": "payload.message", "description": "Message text (for payload.type == user_message / agent_message)"},
		},
		"new_schema_fields": []map[string]string{
			{"name": "payload.role", "description": "user | assistant (for type == item.message)"},
			{"name": "payload.content", "description": "Message text (for type == item.message)"},
			{"name": "payload.name", "description": "Tool name (for type == item.tool_call)"},
			{"name": "payload.input", "description": "Tool input (for type == item.tool_call)"},
			{"name": "payload.output", "description": "Tool output (for type == item.tool_result)"},
			{"name": "payload.is_error", "description": "Error flag (for type == item.tool_result)"},
		},
	}
}
