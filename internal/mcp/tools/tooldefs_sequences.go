package tools

// sequenceToolDefinitions returns the sequence-analysis tool schemas:
// query_edit_sequences and query_tool_sequences.
//
// Extracted from GetToolDefinitions (god-function) so each tool family owns a
// small file; GetToolDefinitions only concatenates the family builders.
func sequenceToolDefinitions() []Tool {
	return []Tool{
		BuildTool("query_edit_sequences", "Analyze file edit/read patterns: docRole, co-accessed docs, DocVoid. Default scope: project.", map[string]Property{
			"files": {
				Type:        "array",
				Description: "Array of absolute file paths to analyze (required)",
				Items: &Property{
					Type: "string",
				},
			},
			"include_content": {
				Type:        "boolean",
				Description: "If true, include full old/new string content in edit events (default: false)",
			},
			"limit_per_file": {
				Type:        "number",
				Description: "Maximum events to return per file (default: 50)",
			},
			"working_dir": {
				Type:        "string",
				Description: "Override working directory for session lookup. Defaults to MCP server CWD.",
			},
		}, "files"),
		BuildTool("query_tool_sequences", "Detect repeated tool-call sequence patterns with occurrences and time span. Default scope: project.", map[string]Property{
			"min_length": {
				Type:        "number",
				Description: "Minimum pattern length in tool calls (default: 2, maximum: 5)",
			},
			"min_occurrences": {
				Type:        "number",
				Description: "Minimum number of occurrences for a pattern to be reported (default: 2; must be at least 1)",
			},
			"pattern": {
				Type:        "string",
				Description: `Optional single pattern to match, e.g. "Read → Edit → Bash" (ASCII "->" is also accepted). When omitted, all repeated patterns of length min_length..5 are returned.`,
			},
			"include_builtin": {
				Type:        "boolean",
				Description: "Include Claude Code built-in tools (Read, Edit, Bash, ...) in patterns (default: true). Pass false to surface only server/user-provided tools such as mcp__* ones.",
			},
			"working_dir": {
				Type:        "string",
				Description: "Override working directory for session lookup. Defaults to MCP server CWD.",
			},
		}),
	}
}
