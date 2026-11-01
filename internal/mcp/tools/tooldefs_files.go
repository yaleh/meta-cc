package tools

// fileToolDefinitions returns the file/session-exploration tool schemas:
// cleanup_temp_files, get_session_directory, inspect_session_files,
// execute_stage2_query, and get_session_metadata.
//
// Extracted from GetToolDefinitions (god-function) so each tool family owns a
// small file; GetToolDefinitions only concatenates the family builders.
func fileToolDefinitions() []Tool {
	return []Tool{
		{
			Name:        "cleanup_temp_files",
			Description: "Remove old temporary MCP files. Default scope: none.",
			InputSchema: ToolSchema{
				Type: "object",
				Properties: map[string]Property{
					"max_age_days": {
						Type:        "number",
						Description: "Max file age in days (default: 7)",
					},
				},
			},
		},
		BuildTool("get_session_directory", "Get session directory metadata. Default scope: project.", map[string]Property{
			"scope": {
				Type:        "string",
				Description: "Query scope: 'session' (current session only) or 'project' (all sessions)",
			},
			"provider": {
				Type:        "string",
				Description: `Provider filter: "claude", "codex", or "all". When omitted, defaults to the host that launched this MCP server (claude under Claude Code, codex under Codex, claude for standalone); the response "provider" field shows which corpus was searched. "claude" returns the Claude session directory unchanged; "codex" resolves only Codex rollout files (returned as an explicit "files" list plus "directory" when they share one parent); "all" returns a per-provider breakdown ({"providers": {"claude": ..., "codex": ...}}) since Claude and Codex files never share one directory. Unavailable/invalid providers fail with an error instead of silently falling back to Claude.`,
			},
			"working_dir": {
				Type:        "string",
				Description: "Override working directory for session lookup. Defaults to MCP server CWD.",
			},
		}, "scope"),
		BuildTool("inspect_session_files", "Inspect session files for metadata (record types, time ranges, size).", map[string]Property{
			"files": {
				Type:        "array",
				Description: "Array of absolute file paths to inspect",
				Items: &Property{
					Type: "string",
				},
			},
			"include_samples": {
				Type:        "boolean",
				Description: "If true, include 1-2 sample records per type (default: false)",
			},
		}, "files"),
		{
			Name:        "execute_stage2_query",
			Description: "Execute Stage 2 query on selected files with filtering, sorting, and limits. Align transform field paths with inspect_session_files(include_samples=true) samples. Empty results trigger a warning.",
			InputSchema: ToolSchema{
				Type: "object",
				Properties: map[string]Property{
					"files": {
						Type:        "array",
						Description: "Array of absolute file paths to query (from Stage 1 inspection)",
						Items: &Property{
							Type: "string",
						},
					},
					"filter": {
						Type:        "string",
						Description: "jq filter expression (e.g., 'select(.type == \"user\")'). Required.",
					},
					"sort": {
						Type:        "string",
						Description: "jq sort expression (e.g., 'sort_by(.timestamp)'). Optional.",
					},
					"transform": {
						Type:        "string",
						Description: "jq transform expression (e.g., '{type, timestamp}'). Optional.",
					},
					"limit": {
						Type:        "number",
						Description: "Maximum number of results to return. Optional (default: no limit).",
					},
				},
				Required: []string{"files", "filter"},
			},
		},
		BuildTool("get_session_metadata", "Get session metadata including JSONL schema, file info, and query templates. Default scope: project.", map[string]Property{
			"scope": {
				Type:        "string",
				Description: "Query scope: 'project' (default) or 'session'",
			},
			"provider": {
				Type:        "string",
				Description: `Provider filter: "claude", "codex", or "all". When omitted, defaults to the host that launched this MCP server (claude under Claude Code, codex under Codex, claude for standalone); the response "provider" field shows which corpus was described. "claude" returns the Claude JSONL schema/templates unchanged; "codex" returns Codex's own raw rollout schema and jq templates (never a lossy projection onto the Claude schema); "all" returns a per-provider breakdown ({"providers": {"claude": ..., "codex": ...}}). Unavailable/invalid providers fail with an error instead of silently falling back to Claude.`,
			},
			"working_dir": {
				Type:        "string",
				Description: "Override working directory for session lookup. Defaults to MCP server CWD.",
			},
		}),
	}
}
