package tools

// analysisToolDefinitions returns the six analysis.Service-backed tool schemas:
// analyze_errors, analyze_bugs, quality_scan, get_work_patterns, get_timeline,
// and get_tech_debt.
//
// Extracted from GetToolDefinitions (god-function) so each tool family owns a
// small file; GetToolDefinitions only concatenates the family builders.
func analysisToolDefinitions() []Tool {
	return []Tool{
		BuildAnalysisTool("analyze_errors", "Aggregate tool errors by tool name and error type. Default scope: project.", mergeParametersWithBase(TimeWindowProperties(), map[string]Property{
			"limit": {
				Type:        "number",
				Description: "Max examples per group (0 = unlimited)",
			},
			"working_dir": {
				Type:        "string",
				Description: "Override working directory for session lookup. Defaults to MCP server CWD.",
			},
			"session_id": SessionIDProperty(),
		})),
		BuildAnalysisTool("analyze_bugs", "Detect error-fix pairs and recurring bug patterns. Default scope: project.", mergeParametersWithBase(TimeWindowProperties(), map[string]Property{
			"max_patterns": {
				Type:        "number",
				Description: "Max patterns to return, ranked by recurrence then fix count (default: 20; 0 = unlimited)",
			},
			"limit": {
				Type:        "number",
				Description: "Max examples per pattern (default: 3; 0 = unlimited). Each example is an object {session_id, timestamp, error_text, fix_text?, signature}; error_text/fix_text are clipped to 500 bytes and the examples section as a whole is size-bounded, so one oversized error message cannot crowd out the rest of the response.",
			},
			"working_dir": {
				Type:        "string",
				Description: "Override working directory for session lookup. Defaults to MCP server CWD.",
			},
			"session_id": SessionIDProperty(),
		})),
		BuildAnalysisTool("quality_scan", "Compute quality dimensions: error rate, retry rate, diversity, completion. Default scope: project.", mergeParametersWithBase(TimeWindowProperties(), map[string]Property{
			"working_dir": {
				Type:        "string",
				Description: "Override working directory for session lookup. Defaults to MCP server CWD.",
			},
			"session_id": SessionIDProperty(),
		})),
		BuildAnalysisTool("get_work_patterns", "Get tool frequency, hourly activity, and context switches. Default scope: project.", mergeParametersWithBase(TimeWindowProperties(), map[string]Property{
			"working_dir": {
				Type:        "string",
				Description: "Override working directory for session lookup. Defaults to MCP server CWD.",
			},
			"session_id": SessionIDProperty(),
		})),
		BuildAnalysisTool("get_timeline", "Get chronological session events as JSON. Claude renders visualization. Default scope: project.", mergeParametersWithBase(TimeWindowProperties(), map[string]Property{
			"limit": {
				Type:        "number",
				Description: "Max events to return (0 = unlimited)",
			},
			"stats_only": {
				Type:        "boolean",
				Description: "Return summary statistics (total entries, time range, event type counts) instead of the full event list. Safe for large project scopes.",
			},
			"working_dir": {
				Type:        "string",
				Description: "Override working directory for session lookup. Defaults to MCP server CWD.",
			},
			"session_id": SessionIDProperty(),
		})),
		BuildAnalysisTool("get_tech_debt", "Detect TODO/FIXME/HACK/XXX markers and unresolved errors as tech debt. Default scope: project.", mergeParametersWithBase(TimeWindowProperties(), map[string]Property{
			"working_dir": {
				Type:        "string",
				Description: "Override working directory for session lookup. Defaults to MCP server CWD.",
			},
			"source_dir": {
				Type:        "string",
				Description: "Optional path to source code directory to scan for TODO/FIXME/HACK/XXX markers on disk. Only code files are scanned (docs/data like .md/.json are excluded) and markers count only in comment context, not inside string or regex literals. Results merged with session-transcript markers (per-file counts take the max across buckets; hotspot entries carry provenance session/source/both).",
			},
			"session_id": SessionIDProperty(),
		})),
	}
}
