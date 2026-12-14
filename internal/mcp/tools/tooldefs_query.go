package tools

// queryToolDefinitions returns the four consolidated query tool schemas whose
// results flow through the query response pipeline: query_session_content,
// query_session_signals, query_file_activity, and query_sessions.
//
// Extracted from GetToolDefinitions (god-function) so each tool family owns a
// small file; GetToolDefinitions only concatenates the family builders.
func queryToolDefinitions() []Tool {
	return []Tool{
		BuildTool("query_session_content",
			"Query session messages by role (user/assistant/tool/all). Default scope: project. role=tool outputs: {timestamp, sessionId, turn, ...block fields}. For custom transform, first call inspect_session_files(include_samples=true).",
			map[string]Property{
				"role": {
					Type:        "string",
					Description: "Message role to query: 'user' (user messages), 'assistant' (assistant messages), 'tool' (tool use/result blocks), or 'all' (user+assistant conversation flow)",
				},
				"contains": {
					Type:        "string",
					Description: "Optional literal substring filter applied to message content (case-insensitive). Applies to ALL roles: role=user/assistant/all match against the message content (array content is matched via its JSON text); role=tool matches against the block's name and input (block_type=tool_use) or its content (block_type=tool_result). Matched as an exact substring, not a regex — characters like '.' are NOT wildcards (e.g. \"main.go\" will not match \"mainXgo\"). When role=assistant, use '## Summary' to retrieve summaries.",
				},
				"pattern": {
					Type:        "string",
					Description: "Regex pattern to match in message content (only applies when role=user). If omitted with role=user, matches all messages.",
				},
				"block_type": {
					Type:        "string",
					Description: "When role=tool: 'tool_use' or 'tool_result' (default: 'tool_use'). Each result includes outer context fields: timestamp, sessionId, turn. Remaining fields are the raw upstream block passed through unchanged — e.g. tool_use blocks may carry `caller`, a Claude Code field whose only observed values are null and {\"type\":\"direct\"}; it does NOT indicate subagent origin.",
				},
				"tool_name": {
					Type:        "string",
					Description: "When role=tool and block_type=tool_use: filter by tool name substring or regex (e.g. 'Dispatch' or 'Read|Write'). Omit to return all.",
				},
				"content_type": {
					Type:        "string",
					Description: "When role=user: 'string' (default) or 'array' (tool results)",
				},
				"exclude_system_messages": {
					Type:        "boolean",
					Description: "When role=user: exclude Claude Code system-injected messages. Default: false.",
				},
				"max_message_length": {
					Type:        "number",
					Description: "When role=user: max chars per message content (default: 0 = no truncation). Truncates content, does not filter.",
				},
				"min_content_length": {
					Type:        "number",
					Description: "When role=user: min content length. Only messages with content at least this long are returned.",
				},
				"max_content_length": {
					Type:        "number",
					Description: "When role=user: max content length. Filters out messages longer than this (unlike max_message_length which truncates).",
				},
				"content_summary": {
					Type:        "boolean",
					Description: "Return only session_id/turn/timestamp/preview (100 chars), skip full content.",
				},
				"preview_length": {
					Type:        "integer",
					Description: "Max characters per content_preview when content_summary=true. Default: 100.",
				},
				"group_by_session": {
					Type:        "boolean",
					Description: "When role=user: group results by session. Mutually exclusive with stats_only.",
				},
				"stats_level": {
					Type:        "string",
					Description: "Aggregation level for stats_only/stats_first: 'turn' (default) or 'session'.",
				},
				"context_turns": {
					Type: "integer",
					Description: "When role=user: number of adjacent records to include before/after each matched record, bounded at session start/end and deduplicated across overlapping windows. Default: 0. " +
						"Supported for every provider (claude, codex, all): a match returned with context_turns=0 is never erased by setting context_turns>0. Ordering/counting is by each record's position in that session's normalized record stream (chronological order), not by turn count or timestamp equality — multiple records can share one timestamp. Matched records are marked context:false; added records are marked context:true. " +
						"For codex/all, context is loaded through the same provider/session backend (rollout or app-server) the query itself used; if that reload fails for a given session, its original matches are still returned (context:false, no added context) and a warning is included rather than silently returning no data.",
				},
				"exclude_compact_summaries": {
					Type:        "boolean",
					Description: "Exclude compact summary messages (isCompactSummary=true) from results and context_turns. Default: true. Pass false to include them (e.g. to search the summaries themselves).",
				},
				"since": {
					Type:        "string",
					Description: `Include only records with timestamp >= this value (RFC3339, e.g. "2026-03-07T00:00:00Z")`,
				},
				"until": {
					Type:        "string",
					Description: `Include only records with timestamp < this value (RFC3339)`,
				},
				"limit": {
					Type:        "number",
					Description: "Max results (no limit by default, rely on hybrid output mode)",
				},
				"working_dir": {
					Type:        "string",
					Description: "Override working directory for session lookup. Defaults to MCP server CWD.",
				},
				"session_id":    SessionIDProperty(),
				"output_format": OutputFormatProperty(),
			}, "role"),

		BuildTool("query_session_signals",
			"Query session signals: errors/tokens/system_errors/timestamps/tool_stats. Default scope: project. Time filtering: use since/until params directly—no need for jq_filter time conditions.",
			map[string]Property{
				"type": {
					Type:        "string",
					Description: "Signal type: 'errors' (tool execution errors), 'tokens' (assistant token usage: message.usage carries input_tokens, output_tokens, cache_tokens, and reasoning_output_tokens when the source reports it — Codex reasoning tokens; see docs/reference/jsonl-schema.md 'Token Usage Model'), 'system_errors' (API errors), 'timestamps' (all timestamped entries), or 'tool_stats' (assistant tool calls). For provider='agy', a PLANNER_RESPONSE step's model/input_tokens/cache_read_tokens/output_tokens are normalized into the same message.model/message.usage shape (cache_read_tokens → cache_tokens), so 'tokens' returns agy usage without a provider-specific filter. For provider='codebuddy', the transcript's providerData.rawUsage/usage (or function_call.message.usage) is normalized into the same shape (prompt_tokens → input_tokens, completion_tokens → output_tokens, cached tokens → cache_tokens, reasoning tokens → reasoning_output_tokens), so 'tokens' returns codebuddy usage without a provider-specific filter.",
				},
				"tool": {
					Type:        "string",
					Description: "When type=tool_stats: filter by tool name",
				},
				"status": {
					Type:        "string",
					Description: "When type=tool_stats: filter by status (error/success)",
				},
				"raw": {
					Type:        "boolean",
					Description: "When type=errors: return the untouched source record instead of the projected {timestamp, session_id, tool_name, error_text, category} shape. Default false.",
				},
				"since": {
					Type:        "string",
					Description: `Include only records with timestamp >= this value (RFC3339, e.g. "2026-03-07T00:00:00Z")`,
				},
				"until": {
					Type:        "string",
					Description: `Include only records with timestamp < this value (RFC3339)`,
				},
				"limit": {
					Type:        "number",
					Description: "Max results (no limit by default, rely on hybrid output mode)",
				},
				"working_dir": {
					Type:        "string",
					Description: "Override working directory for session lookup. Defaults to MCP server CWD.",
				},
				"session_id":    SessionIDProperty(),
				"output_format": OutputFormatProperty(),
			}, "type"),

		BuildTool("query_file_activity",
			"Query file history and activity (type=snapshots). Default scope: project.",
			map[string]Property{
				"type": {
					Type:        "string",
					Description: "Activity type: 'snapshots' (file history snapshots with messageId)",
				},
				"limit": {
					Type:        "number",
					Description: "Max results (no limit by default, rely on hybrid output mode)",
				},
				"working_dir": {
					Type:        "string",
					Description: "Override working directory for session lookup. Defaults to MCP server CWD.",
				},
				"session_id":    SessionIDProperty(),
				"output_format": OutputFormatProperty(),
			}, "type"),

		BuildTool("query_sessions",
			"List session/thread metadata without loading turn content. Default scope: project.",
			map[string]Property{
				"cwd": {
					Type:        "string",
					Description: `Exact cwd to scope the listing to. Defaults to the project boundary derived from working_dir (or MCP server CWD) — sessions outside that cwd are never returned, matching every other tool's project-scope behavior.`,
				},
				"session_id": SessionIDProperty(),
				"archived": {
					Type:        "boolean",
					Description: `Codex only (provider="codex" or "all"). Filter by archived state: true = only archived threads, false = only active threads. Archived threads are excluded by default (omitting both this and status is equivalent to archived=false) — pass archived=true or status="archived" to discover them.`,
				},
				"status": {
					Type:        "string",
					Description: `Codex only. "active" or "archived" — an alias for the archived filter expressed as a status value. Conflicting status/archived values fail with an error. Like archived, omitting this defaults to active-only.`,
				},
				"ancestors_of": {
					Type:        "string",
					Description: `Codex only. Given a thread ID, return its ancestor chain (parent, grandparent, ...) instead of the normal listing, each entry annotated with "lineage" ("root", "child", or "unknown" when spawn metadata wasn't available). Traversal stops — and the last entry's "lineage_truncated" is set — if an ancestor lookup crosses the project/cwd boundary or a bounded depth limit is reached, rather than silently continuing into another project's data.`,
				},
				"source_kind": {
					Type:        "array",
					Description: `Codex only. Filter by one or more source kinds: "cli", "vscode", "exec", "appServer", "subAgent", "subAgentReview", "subAgentCompact", "subAgentThreadSpawn", "subAgentOther", "unknown". An unrecognized value is a validation error, not a silently-empty result.`,
					Items:       &Property{Type: "string"},
				},
				"model_provider": {
					Type:        "string",
					Description: `Codex only. Filter by model provider (e.g. "openai").`,
				},
				"model": {
					Type:        "string",
					Description: "Filter by model name substring (case-insensitive).",
				},
				"parent_thread_id": {
					Type:        "string",
					Description: "Codex only. Filter by exact parent/ancestor thread ID (e.g. to list a subagent thread's lineage).",
				},
				"title_contains": {
					Type:        "string",
					Description: "Filter by a case-insensitive substring match against the session title.",
				},
				"created_since": {
					Type:        "string",
					Description: `Include only sessions created at/after this value (RFC3339, e.g. "2026-03-07T00:00:00Z").`,
				},
				"created_until": {
					Type:        "string",
					Description: `Include only sessions created before this value (RFC3339).`,
				},
				"updated_since": {
					Type:        "string",
					Description: `Include only sessions updated at/after this value (RFC3339). Codex only — Claude sessions don't track a separate updated_at.`,
				},
				"updated_until": {
					Type:        "string",
					Description: `Include only sessions updated before this value (RFC3339). Codex only.`,
				},
				"limit": {
					Type:        "number",
					Description: "Max sessions to return (0 = unlimited). Combine with the standard offset/page_size parameters for cursor-style pagination over a large project.",
				},
				"working_dir": {
					Type:        "string",
					Description: "Override working directory for session lookup. Defaults to MCP server CWD.",
				},
				"output_format": OutputFormatProperty(),
			}),

		BuildTool("query_turn_cost",
			"Read-only per-turn cost reading for one session (Claude only). Default scope: session.",
			map[string]Property{
				"session_id": SessionIDProperty(),
				"scope": {
					Type:        "string",
					Description: `"session" reads the most recently modified session; session_id selects an exact session instead. "project" is not meaningful for a per-session reading and requires session_id.`,
				},
				"since": {
					Type:        "string",
					Description: `Include only turns whose user prompt timestamp is >= this value (RFC3339, e.g. "2026-03-07T00:00:00Z"). A turn with no readable timestamp is kept rather than silently dropped.`,
				},
				"until": {
					Type:        "string",
					Description: `Include only turns whose user prompt timestamp is < this value (RFC3339). Exclusive bound.`,
				},
				"working_dir": {
					Type:        "string",
					Description: "Override working directory for session lookup. Defaults to MCP server CWD.",
				},
				"provider": {
					Type:        "string",
					Description: `Only "claude" is supported: the projection reads Claude transcript entries. A "codex", "agy", "codebuddy", or "all" request is rejected rather than returning rows whose token/time fields that provider's transcript did not supply.`,
				},
			}),
	}
}
