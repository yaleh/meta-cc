package tools

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/yaleh/meta-cc/internal/mcp/schema"
	"github.com/yaleh/meta-cc/internal/provider/selection"
)

// Type aliases so callers don't need to import schema directly.
type Tool = schema.Tool
type ToolSchema = schema.ToolSchema
type Property = schema.Property

// ProviderDescription returns the "provider" parameter description shared by
// every MCP tool that accepts provider selection. The accepted names are
// derived from selection.Names() — the canonical provider set — so a newly
// registered provider is advertised by every tool schema at once instead of
// being silently omitted by hardcoded copies (gap: the schemas kept naming
// only the claude/codex/all trio long after agy became a valid provider).
func ProviderDescription() string {
	return fmt.Sprintf(`Provider filter: %s. When omitted, defaults to the host that launched this MCP server: claude under Claude Code, codex under Codex, agy under Antigravity, claude for standalone installations (META_CC_HOST). Explicit values always override the host default. Use %q only when your jq filter is compatible with every provider. Responses carry provider provenance so you can verify which corpus was searched.`, providerNameList(), selection.AllName)
}

// providerNameList renders the accepted provider values as an Oxford-comma
// list derived from selection.Names(), e.g.
// `"claude", "codex", "agy", or "all"`.
func providerNameList() string {
	quoted := make([]string, 0, len(selection.Names())+1)
	for _, name := range selection.Names() {
		quoted = append(quoted, strconv.Quote(name))
	}
	quoted = append(quoted, strconv.Quote(selection.AllName))
	if len(quoted) == 1 {
		return quoted[0]
	}
	return strings.Join(quoted[:len(quoted)-1], ", ") + ", or " + quoted[len(quoted)-1]
}

// StandardToolParameters returns the standard set of parameters for all MCP tools
func StandardToolParameters() map[string]Property {
	return map[string]Property{
		"scope": {
			Type:        "string",
			Description: "Query scope: 'project' (default) or 'session'. Note: 'project' covers ALL sessions in the project, including the caller's own session — when verifying what another session did, use the session_id parameter instead of relying on scope alone.",
		},
		"provider": {
			Type:        "string",
			Description: ProviderDescription(),
		},
		"jq_filter": {
			Type: "string",
			Description: "jq expression applied as a post-filter over this tool's own already-produced result set (i.e. AFTER its built-in role/type/pattern semantics, such as role=assistant or type=tool_stats, have already selected records). " +
				"Defaults to '.[]' when omitted, which is a no-op (returns the result set unchanged). IMPORTANT: Do NOT wrap in quotes - use a raw jq expression that operates on the full result array, e.g.: .[] | select(.status == \"error\") or .[] | {field: .field}",
		},
		"stats_only": {
			Type:        "boolean",
			Description: "Return only statistics (default: false)",
		},
		"stats_first": {
			Type:        "boolean",
			Description: "Return stats first, then details (default: false)",
		},
		"inline_threshold_bytes": {
			Type:        "number",
			Description: "Threshold for inline vs file_ref mode in bytes (default: 32768). Can also set META_CC_INLINE_THRESHOLD env var",
		},
		"include_subagents": {
			Type:        "boolean",
			Description: "Include subagent session files (default: true). Pass false to query only top-level sessions.",
		},
		"offset": {
			Type:        "number",
			Description: "Number of records to skip before returning results (for pagination). Default: 0",
		},
		"page_size": {
			Type:        "number",
			Description: "Maximum number of records to return per page (for pagination). Default: 0 = no limit, return all results",
		},
		"output_mode": OutputModeProperty(),
	}
}

// OutputModeProperty is the "output_mode" property shared by tools whose results
// flow through pipeline.BuildResponse → response.AdaptResponse. DIR-023: this
// was formerly read in AdaptResponse but never declared in any tool schema,
// so ValidateToolArgs always rejected it — every real tool call with output_mode
// hard-errored. It's now registered on every tool via StandardToolParameters()
// and scoped in standardParamsForTool to the tools that pass through the
// response pipeline. Analysis tools exclude it via AnalysisStandardToolParameters.
func OutputModeProperty() Property {
	return Property{
		Type: "string",
		Description: "Output mode: \"auto\" (default, size-based hybrid), \"inline\" (always inline JSON), " +
			"or \"file_ref\" (always write to temp file). Auto mode returns inline for results ≤inline_threshold_bytes " +
			"and file_ref for larger results.",
	}
}

// AnalysisStandardToolParameters is the base parameter set for the six
// internal/analysis.Service-backed tools (analyze_bugs, analyze_errors,
// quality_scan, get_work_patterns, get_timeline, get_tech_debt). DIR-048:
// these tools are registered via registerHandler
// (internal/mcp/executor/analysis_handlers.go) and dispatch through
// ExecuteSpecialTool, a path that internal/mcp/executor.ExecuteTool
// short-circuits and returns from *before* ever reaching
// NewToolPipelineConfig/pipeline.BuildResponse -- the only place jq_filter
// (a post-filter over a flat record array), stats_first (a stats-then-
// details mode over a flat record array), and offset/page_size (record-array
// pagination) are ever consulted. These six tools return typed, non-flat-
// record analyzer results (e.g. AnalyzeBugsResult, TimelineResult), so those
// five parameters don't have an obvious, clean meaning against them, and
// `grep -rn '"jq_filter"\|"stats_first"\|"offset"\|"page_size"\|"inline_threshold_bytes"' internal/analysis/*.go`
// returns zero hits confirming they were never consulted. This is
// StandardToolParameters() with those five keys removed -- scope, provider,
// stats_only (genuinely wired per-tool since DIR-042), and include_subagents
// (a data-scope parameter about which JSONL files get read at all) are
// unaffected. See BuildAnalysisTool, the
// DIR-044 OutputFormatProperty precedent for scoping a schema parameter to
// only the tools that can actually honor it.
func AnalysisStandardToolParameters() map[string]Property {
	params := StandardToolParameters()
	for _, k := range []string{"jq_filter", "stats_first", "inline_threshold_bytes", "offset", "output_mode", "page_size"} {
		delete(params, k)
	}
	return params
}

// mergeParametersWithBase merges tool-specific params over a given base
// parameter set (specific params win on key collision).
func mergeParametersWithBase(base, specific map[string]Property) map[string]Property {
	result := make(map[string]Property, len(base)+len(specific))
	for k, v := range base {
		result[k] = v
	}
	for k, v := range specific {
		result[k] = v
	}
	return result
}

// BuildAnalysisToolSchema creates a ToolSchema for an analysis.Service-backed
// tool, merged over AnalysisStandardToolParameters() rather than the full
// StandardToolParameters() (see AnalysisStandardToolParameters for why).
func BuildAnalysisToolSchema(properties map[string]Property, required ...string) ToolSchema {
	s := ToolSchema{
		Type:       "object",
		Properties: mergeParametersWithBase(AnalysisStandardToolParameters(), properties),
	}
	if len(required) > 0 {
		s.Required = required
	}
	return s
}

// BuildAnalysisTool creates a Tool for one of the six analysis.Service-backed
// tools (analyze_bugs, analyze_errors, quality_scan, get_work_patterns,
// get_timeline, get_tech_debt), scoping its schema to
// AnalysisStandardToolParameters() instead of the universal
// StandardToolParameters() (DIR-048).
func BuildAnalysisTool(name, description string, properties map[string]Property, required ...string) Tool {
	return Tool{
		Name:        name,
		Description: description,
		InputSchema: BuildAnalysisToolSchema(properties, required...),
	}
}

// SessionIDProperty is the "session_id" property shared by tools that
// support an exact-thread fast path (DIR-030): unlike scope="session"
// (which means "the most recently modified session"), session_id selects
// one specific session/thread by ID and reads only that session — see
// docs/guides/mcp-query-tools.md's "scope vs session_id" section for the
// full distinction. Declared once so every tool that wires it through
// (see internal/mcp/executor's dispatchProviderQuery/loadData callers)
// documents it identically.
func SessionIDProperty() Property {
	return Property{
		Type: "string",
		Description: `Exact session/thread ID to query, reading only that one session (never "most recent" and never every session in scope). ` +
			`Distinct from scope="session" (which means "the most recently modified session" and is unrelated to a specific ID). ` +
			`When set, "scope" and "cwd"/project-boundary filters still apply to the fetched session's metadata (e.g. a session outside the current project is excluded), but no other session is listed or loaded. ` +
			`Prefer this parameter for cross-session verification (checking what another specific session ran): scope="project" without session_id also returns the caller's own session, which can look like a valid answer to a different question.`,
	}
}

// TimeWindowProperties is the RFC3339 "since"/"until" time-window pair shared
// by the six analysis.Service-backed tools (analyze_errors, analyze_bugs,
// quality_scan, get_work_patterns, get_timeline, get_tech_debt).
//
// DIR-095: get_timeline already honored since/until (and query_session_content
// / query_session_signals declare their own), but the other five analysis
// tools declared no time filter at all — so a "last 2 days" question silently
// produced whole-corpus statistics. They now take the same two parameters,
// with the same semantics: since is inclusive, until is exclusive.
//
// Declared once so all six tools document the window identically rather than
// drifting apart the way five separately hand-written copies would. It is
// merged into each tool's own property map (see BuildAnalysisTool call sites
// below) rather than added to AnalysisStandardToolParameters(), because the
// window is a genuine per-tool data-selection parameter, not part of the
// shared base set.
func TimeWindowProperties() map[string]Property {
	return map[string]Property{
		"since": {
			Type:        "string",
			Description: `Include only records with timestamp >= this value (ISO 8601 / RFC3339, e.g. "2026-01-01T00:00:00Z"). Filtering happens before aggregation, so counts, rates, and stats_only summaries all describe the window rather than the whole corpus. An unparseable value is rejected as invalid input.`,
		},
		"until": {
			Type:        "string",
			Description: `Include only records with timestamp < this value (ISO 8601 / RFC3339, e.g. "2026-06-01T00:00:00Z"). Exclusive bound; pairs with since to bound a window. An unparseable value is rejected as invalid input.`,
		},
	}
}

// OutputFormatProperty is the "output_format" property shared by the four
// consolidated query tools (query_sessions, query_session_content,
// query_session_signals, query_file_activity) whose results are produced via
// internal/mcp/pipeline.BuildResponse. DIR-044: this was formerly declared on
// all 16 MCP tools via StandardToolParameters(), but pipeline.BuildResponse
// never branched on it, so every tool silently ignored it. It's now (a)
// genuinely implemented as real TSV serialization here, in
// pipeline.BuildResponse (see internal/mcp/response's SerializeResponseTSV /
// RecordsToTSV), and (b) scoped to only the tools whose data actually flows
// through that pipeline — the other 12 tools (analyze_errors, analyze_bugs,
// quality_scan, get_work_patterns, get_timeline, get_tech_debt,
// query_edit_sequences, cleanup_temp_files, get_session_directory,
// inspect_session_files, execute_stage2_query, get_session_metadata) marshal
// their own typed, non-flat analyzer-result structs directly and never
// touch PipelineConfig, so output_format is no longer advertised on them
// rather than left declared-but-inert.
func OutputFormatProperty() Property {
	return Property{
		Type: "string",
		Description: "Output format: \"jsonl\" (default) or \"tsv\". TSV output (inline-mode responses only) is a header row " +
			"(the sorted union of field names across all returned records) followed by one tab-separated row per record; " +
			"nested object/array field values are JSON-encoded inline within their own cell rather than flattened, and any " +
			"literal tab/newline/backslash inside a scalar string value is backslash-escaped. Envelope metadata (mode, " +
			"pagination, warnings) is emitted as leading \"#\"-prefixed comment lines before the header. file_ref-mode " +
			"responses (large result sets written to a temp file) are unaffected by this setting and remain JSON.",
	}
}

// JqFilterWithSchema creates a jq_filter property with output schema documentation
func JqFilterWithSchema(fields map[string]string, example string) Property {
	var fieldDocs []string
	for field, desc := range fields {
		fieldDocs = append(fieldDocs, fmt.Sprintf("    %s: %s", field, desc))
	}
	sort.Strings(fieldDocs)

	desc := fmt.Sprintf(`jq expression for filtering. Defaults to '.[]' when omitted. Do NOT wrap in quotes.

Output schema:
%s

Example: %s`, strings.Join(fieldDocs, "\n"), example)

	return Property{
		Type:        "string",
		Description: desc,
	}
}

// MergeParameters merges tool-specific params with standard params
func MergeParameters(specific map[string]Property) map[string]Property {
	result := make(map[string]Property)

	// Add standard parameters first
	for k, v := range StandardToolParameters() {
		result[k] = v
	}

	// Override/add specific parameters
	for k, v := range specific {
		result[k] = v
	}

	return result
}

// BuildToolSchema creates a ToolSchema with merged parameters
func BuildToolSchema(properties map[string]Property, required ...string) ToolSchema {
	s := ToolSchema{
		Type:       "object",
		Properties: MergeParameters(properties),
	}
	if len(required) > 0 {
		s.Required = required
	}
	return s
}

// standardParamsForTool limits shared parameters to execution paths that
// actually consume them. BuildTool must not advertise every shared parameter:
// special analysis handlers do not pass through the query response pipeline.
func standardParamsForTool(name string) map[string]Property {
	all := StandardToolParameters()
	var names []string
	switch name {
	case "query_session_content", "query_session_signals", "query_file_activity", "query_sessions":
		names = []string{"scope", "provider", "jq_filter", "stats_only", "stats_first", "inline_threshold_bytes", "include_subagents", "offset", "output_mode", "page_size"}
	case "analyze_errors", "analyze_bugs", "quality_scan", "get_work_patterns", "get_timeline", "get_tech_debt":
		names = []string{"scope", "provider", "stats_only"}
	case "get_session_directory", "get_session_metadata", "query_edit_sequences", "query_tool_sequences":
		names = []string{"scope", "provider"}
	}
	selected := make(map[string]Property, len(names))
	for _, param := range names {
		selected[param] = all[param]
	}
	return selected
}

// BuildTool creates a Tool with parameters scoped to its execution path.
func BuildTool(name, description string, properties map[string]Property, required ...string) Tool {
	merged := standardParamsForTool(name)
	for key, property := range properties {
		merged[key] = property
	}
	return Tool{
		Name:        name,
		Description: description,
		InputSchema: ToolSchema{Type: "object", Properties: merged, Required: required},
	}
}

// GetToolDefinitions returns all tool definitions.
//
// Each tool family owns its own file (see tooldefs_files.go,
// tooldefs_analysis.go, tooldefs_query.go, tooldefs_sequences.go); this
// function is a thin concatenation so no single function holds the whole
// 400+-line schema table.
func GetToolDefinitions() []Tool {
	defs := make([]Tool, 0, 17)
	defs = append(defs, fileToolDefinitions()...)
	defs = append(defs, analysisToolDefinitions()...)
	defs = append(defs, queryToolDefinitions()...)
	defs = append(defs, sequenceToolDefinitions()...)
	return defs
}

// ValidateToolArgs checks that toolName is known and all provided arg keys are declared in its schema.
func ValidateToolArgs(toolName string, args map[string]interface{}) error {
	index := BuildToolSchemaIndex()
	s, err := GetToolSchemaByName(index, toolName)
	if err != nil {
		return err
	}
	return schema.ValidateArgKeys(args, s)
}

// BuildToolSchemaIndex builds the index from tool definitions.
func BuildToolSchemaIndex() map[string]ToolSchema {
	return schema.BuildSchemaIndex(GetToolDefinitions())
}

// GetToolSchemaByName returns the ToolSchema for the named tool, or an error if not found.
func GetToolSchemaByName(index map[string]ToolSchema, name string) (ToolSchema, error) {
	return schema.GetByName(index, name)
}
