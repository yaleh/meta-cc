package tools_test

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/yaleh/meta-cc/internal/mcp/tools"
	"github.com/yaleh/meta-cc/internal/provider/selection"
)

func TestStandardToolParameters(t *testing.T) {
	params := tools.StandardToolParameters()

	requiredParams := []string{
		"scope", "provider", "jq_filter", "stats_only",
		"stats_first", "inline_threshold_bytes",
	}

	for _, param := range requiredParams {
		if _, ok := params[param]; !ok {
			t.Errorf("missing standard parameter: %s", param)
		}
	}
}

// TestStandardToolParameters_OutputFormatNotUniversal is the DIR-044
// regression: output_format used to be declared here (merged onto all 16
// tools) even though pipeline.BuildResponse never consulted it for most of
// them. It's now added per-tool (see OutputFormatProperty) only on the four
// tools whose data flows through pipeline.BuildResponse, not as a standard
// parameter merged onto every tool.
func TestStandardToolParameters_OutputFormatNotUniversal(t *testing.T) {
	params := tools.StandardToolParameters()
	if _, ok := params["output_format"]; ok {
		t.Error("output_format must not be a universal StandardToolParameters entry (DIR-044): " +
			"it's only implemented for the 4 tools routed through pipeline.BuildResponse, " +
			"declare it per-tool via tools.OutputFormatProperty() instead")
	}
}

// TestOutputFormat_ScopedToSupportedTools is the DIR-044 regression: only
// the 4 tools whose results are built via internal/mcp/pipeline.BuildResponse
// (and therefore actually honor output_format=tsv) declare "output_format" in
// their MCP schema. The other 12 tools marshal their own typed,
// non-flat-record analyzer results directly and never touch PipelineConfig,
// so output_format is not advertised on them (previously it was declared but
// silently ignored for every one of the 16 tools).
func TestOutputFormat_ScopedToSupportedTools(t *testing.T) {
	supported := map[string]bool{
		"query_sessions":        true,
		"query_session_content": true,
		"query_session_signals": true,
		"query_file_activity":   true,
	}

	for _, def := range tools.GetToolDefinitions() {
		_, hasOutputFormat := def.InputSchema.Properties["output_format"]
		if supported[def.Name] {
			if !hasOutputFormat {
				t.Errorf("tool %q must declare output_format (it is routed through pipeline.BuildResponse)", def.Name)
			}
		} else {
			if hasOutputFormat {
				t.Errorf("tool %q must not declare output_format (it never reaches pipeline.BuildResponse, "+
					"so output_format would be silently ignored)", def.Name)
			}
		}
	}
}

// analysisServiceTools is the set of six MCP tools backed by
// internal/analysis.Service, dispatched through
// internal/mcp/executor.ExecuteSpecialTool via registerHandler
// (analysis_handlers.go). That dispatch path returns before
// internal/mcp/executor.NewToolPipelineConfig / internal/mcp/pipeline.BuildResponse
// is ever reached, so jq_filter/stats_first/inline_threshold_bytes/offset/page_size
// (only consulted there) are always inert for these six tools (DIR-048/DIR-045).
var analysisServiceTools = []string{
	"analyze_bugs",
	"analyze_errors",
	"quality_scan",
	"get_work_patterns",
	"get_timeline",
	"get_tech_debt",
}

// postProcessingParams are the six StandardToolParameters() entries that
// only have meaning on the internal/mcp/query response path: jq_filter
// (post-filter), stats_first (stats-then-details mode),
// inline_threshold_bytes (pipeline hybrid response threshold), and
// offset/page_size (record-array pagination).
var postProcessingParams = []string{"jq_filter", "stats_first", "inline_threshold_bytes", "offset", "output_mode", "page_size"}

// TestAnalysisToolParameters_ExcludesPostProcessingParams is the DIR-048
// regression: AnalysisStandardToolParameters() (the base parameter set used
// for the six analysis.Service-backed tools) must not declare jq_filter,
// stats_first, inline_threshold_bytes, offset, or page_size, since none is
// ever consulted on that dispatch path. scope/provider/stats_only/
// include_subagents are unaffected -- stats_only is genuinely wired
// per-tool (DIR-042), and include_subagents is a data-scope parameter
// (which JSONL files get read at all) rather than a response-formatting
// parameter, so it stays out of this task's scope.
func TestAnalysisToolParameters_ExcludesPostProcessingParams(t *testing.T) {
	params := tools.AnalysisStandardToolParameters()

	for _, p := range postProcessingParams {
		if _, ok := params[p]; ok {
			t.Errorf("AnalysisStandardToolParameters() must not declare %q: it is never consulted "+
				"for analysis.Service tools (see DIR-048)", p)
		}
	}

	for _, p := range []string{"scope", "provider", "stats_only", "include_subagents"} {
		if _, ok := params[p]; !ok {
			t.Errorf("AnalysisStandardToolParameters() must still declare %q", p)
		}
	}
}

// TestAnalysisTools_SchemaExcludesPostProcessingParams is the DIR-048
// regression proving the fix at the live schema level: analyze_bugs,
// analyze_errors, quality_scan, get_work_patterns, get_timeline, and
// get_tech_debt must not advertise jq_filter/stats_first/
// inline_threshold_bytes/offset/page_size in their MCP tool schema. Before
// this fix, all five were merged in via
// StandardToolParameters() with fully-specified, convincing descriptions even
// though internal/analysis/*.go never reads any of them (confirmed by
// `grep -rn '"jq_filter"\|"stats_first"\|"offset"\|"page_size"' internal/analysis/*.go`
// returning zero hits) and the ExecuteSpecialTool dispatch path for these six
// tools never reaches the pipeline code that would have consulted them.
func TestAnalysisTools_SchemaExcludesPostProcessingParams(t *testing.T) {
	index := tools.BuildToolSchemaIndex()

	for _, name := range analysisServiceTools {
		s, err := tools.GetToolSchemaByName(index, name)
		if err != nil {
			t.Fatalf("unexpected error for %s: %v", name, err)
		}
		for _, p := range postProcessingParams {
			if _, ok := s.Properties[p]; ok {
				t.Errorf("tool %q must not declare %q (DIR-048: inert for analysis.Service tools)", name, p)
			}
		}
	}
}

// TestAnalyzeBugs_SchemaDeclaresMaxPatterns is the DIR-096 regression at the
// live schema level: analyze_bugs grew a first-class pattern-count cap
// (max_patterns), and a caller can only discover a parameter the tool
// actually reads if the schema says so. Before this fix the only size knob
// was `limit` (examples per pattern), which could not bound the response --
// the pattern count itself was unbounded, so a default call returned 56
// patterns / 70,248 bytes and spilled to file_ref mode.
func TestAnalyzeBugs_SchemaDeclaresMaxPatterns(t *testing.T) {
	index := tools.BuildToolSchemaIndex()
	s, err := tools.GetToolSchemaByName(index, "analyze_bugs")
	if err != nil {
		t.Fatalf("unexpected error for analyze_bugs: %v", err)
	}

	maxPatterns, ok := s.Properties["max_patterns"]
	if !ok {
		t.Fatal("analyze_bugs must declare max_patterns (DIR-096)")
	}
	if maxPatterns.Type != "number" {
		t.Errorf("max_patterns must be a number property, got %q", maxPatterns.Type)
	}
	if !strings.Contains(maxPatterns.Description, "0 = unlimited") {
		t.Errorf("max_patterns description must document the 0 = unlimited sentinel, got %q", maxPatterns.Description)
	}

	// limit keeps its own 0 = unlimited sentinel; its description now also
	// names the structured example shape consumers receive.
	limit, ok := s.Properties["limit"]
	if !ok {
		t.Fatal("analyze_bugs must keep its per-pattern limit parameter")
	}
	if !strings.Contains(limit.Description, "0 = unlimited") {
		t.Errorf("limit description must document the 0 = unlimited sentinel, got %q", limit.Description)
	}

	// The cap is analyze_bugs-specific: the other analysis.Service-backed
	// tools have no pattern list to cap, so they must not advertise it.
	for _, name := range analysisServiceTools {
		if name == "analyze_bugs" {
			continue
		}
		s, err := tools.GetToolSchemaByName(index, name)
		if err != nil {
			t.Fatalf("unexpected error for %s: %v", name, err)
		}
		if _, ok := s.Properties["max_patterns"]; ok {
			t.Errorf("tool %q must not declare max_patterns (only analyze_bugs reads it)", name)
		}
	}
}

// TestPostProcessingParams_StillPresentOnPipelineRoutedTools guards against
// an overly broad fix: jq_filter/stats_first/inline_threshold_bytes/offset/
// page_size must remain on the four tools that actually route through
// internal/mcp/pipeline.BuildResponse.
func TestPostProcessingParams_StillPresentOnPipelineRoutedTools(t *testing.T) {
	pipelineRoutedTools := []string{
		"query_sessions",
		"query_session_content",
		"query_session_signals",
		"query_file_activity",
	}

	index := tools.BuildToolSchemaIndex()
	for _, name := range pipelineRoutedTools {
		s, err := tools.GetToolSchemaByName(index, name)
		if err != nil {
			t.Fatalf("unexpected error for %s: %v", name, err)
		}
		for _, p := range postProcessingParams {
			if _, ok := s.Properties[p]; !ok {
				t.Errorf("tool %q must still declare %q (it is routed through pipeline.BuildResponse)", name, p)
			}
		}
	}
}

func TestMergeParameters(t *testing.T) {
	specific := map[string]tools.Property{
		"limit": {
			Type:        "number",
			Description: "Max results",
		},
		"scope": {
			Type:        "string",
			Description: "Custom scope description",
		},
	}

	merged := tools.MergeParameters(specific)

	if _, ok := merged["limit"]; !ok {
		t.Error("specific parameter 'limit' missing")
	}
	if _, ok := merged["jq_filter"]; !ok {
		t.Error("standard parameter 'jq_filter' missing")
	}
	if merged["scope"].Description != "Custom scope description" {
		t.Errorf("parameter override failed, got: %s", merged["scope"].Description)
	}
}

func TestBuildToolScopesSharedParametersToExecutionPath(t *testing.T) {
	defs := tools.GetToolDefinitions()
	byName := make(map[string]tools.Tool, len(defs))
	for _, def := range defs {
		byName[def.Name] = def
	}

	analysis := byName["analyze_errors"].InputSchema.Properties
	if _, ok := analysis["stats_only"]; !ok {
		t.Fatal("analysis tools must retain stats_only, which their handlers read")
	}
	for _, unread := range []string{"jq_filter", "stats_first", "offset", "output_mode", "page_size", "inline_threshold_bytes"} {
		if _, ok := analysis[unread]; ok {
			t.Errorf("analysis tool must not advertise unread query-pipeline parameter %q", unread)
		}
	}

	query := byName["query_session_signals"].InputSchema.Properties
	for _, wired := range []string{"jq_filter", "stats_first", "offset", "output_mode", "page_size", "inline_threshold_bytes"} {
		if _, ok := query[wired]; !ok {
			t.Errorf("query-pipeline tool must retain wired shared parameter %q", wired)
		}
	}
}

func TestGetToolDefinitions(t *testing.T) {
	defs := tools.GetToolDefinitions()
	if len(defs) == 0 {
		t.Error("expected non-empty tool definitions")
	}

	// Verify all tools serialize to JSON
	for _, tool := range defs {
		_, err := json.Marshal(tool)
		if err != nil {
			t.Errorf("tool %s failed to serialize: %v", tool.Name, err)
		}
	}
}

// TestGetToolDefinitionsStaysThin is the god-function regression guard: the
// whole 422-line schema table used to live in GetToolDefinitions. Each tool
// family now lives in its own tooldefs_*.go file, and this function must stay
// a short concatenation. Parsing the AST (rather than grepping the source)
// keeps comments and string literals from inflating the measured span.
func TestGetToolDefinitionsStaysThin(t *testing.T) {
	defs := tools.GetToolDefinitions()
	if len(defs) != 18 {
		t.Fatalf("expected 18 tool definitions, got %d", len(defs))
	}

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed to resolve this test file's path")
	}
	toolsGoPath := filepath.Join(filepath.Dir(file), "tools.go")
	src, err := os.ReadFile(toolsGoPath)
	if err != nil {
		t.Fatalf("reading %s: %v", toolsGoPath, err)
	}
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, toolsGoPath, src, 0)
	if err != nil {
		t.Fatalf("parsing %s: %v", toolsGoPath, err)
	}
	for _, decl := range parsed.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Name.Name != "GetToolDefinitions" {
			continue
		}
		start := fset.Position(fd.Pos()).Line
		end := fset.Position(fd.End()).Line
		if span := end - start + 1; span > 50 {
			t.Fatalf("GetToolDefinitions spans %d lines (lines %d-%d); it must stay a <=50-line concatenation of the tooldefs_* family builders", span, start, end)
		}
		return
	}
	t.Fatal("GetToolDefinitions not found in tools.go")
}

func TestBuildToolSchemaIndex(t *testing.T) {
	index := tools.BuildToolSchemaIndex()
	if len(index) == 0 {
		t.Error("expected non-empty schema index")
	}

	// Check a known tool (new consolidated tools)
	if _, ok := index["query_session_content"]; !ok {
		t.Error("expected query_session_content in index")
	}
}

func TestGetToolSchemaByName(t *testing.T) {
	index := tools.BuildToolSchemaIndex()

	schema, err := tools.GetToolSchemaByName(index, "query_session_content")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if schema.Type != "object" {
		t.Errorf("expected object type, got %s", schema.Type)
	}

	_, err = tools.GetToolSchemaByName(index, "nonexistent_tool")
	if err == nil {
		t.Fatal("expected error for nonexistent tool")
	}
	if !strings.Contains(err.Error(), "unknown tool") {
		t.Errorf("expected 'unknown tool' in error, got: %v", err)
	}
}

func TestValidateToolArgs_ValidTool_ValidArgs(t *testing.T) {
	err := tools.ValidateToolArgs("query_session_content", map[string]interface{}{
		"role":  "user",
		"limit": float64(10),
	})
	if err != nil {
		t.Fatalf("unexpected error for valid tool+args: %v", err)
	}
}

func TestValidateToolArgs_ValidTool_EmptyArgs(t *testing.T) {
	err := tools.ValidateToolArgs("query_session_signals", map[string]interface{}{
		"type": "errors",
	})
	if err != nil {
		t.Fatalf("unexpected error for valid args: %v", err)
	}
}

func TestValidateToolArgs_ValidTool_InvalidArgKey(t *testing.T) {
	err := tools.ValidateToolArgs("query_session_content", map[string]interface{}{
		"unknown_key": "value",
	})
	if err == nil {
		t.Fatal("expected error for invalid arg key")
	}
	if !strings.Contains(err.Error(), "unknown_key") {
		t.Errorf("expected 'unknown_key' in error, got: %v", err)
	}
}

func TestValidateToolArgs_UnknownTool(t *testing.T) {
	err := tools.ValidateToolArgs("no_such_tool", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected error for unknown tool")
	}
	if !strings.Contains(err.Error(), "no_such_tool") {
		t.Errorf("expected tool name in error, got: %v", err)
	}
}

// Phase A: New consolidated tool schema tests

func TestNewConsolidatedToolsPresent(t *testing.T) {
	index := tools.BuildToolSchemaIndex()
	newTools := []string{
		"query_session_content",
		"query_session_signals",
		"query_file_activity",
	}
	for _, name := range newTools {
		if _, ok := index[name]; !ok {
			t.Errorf("expected new tool %q in schema index", name)
		}
	}
}

func TestQuerySessionContentSchema(t *testing.T) {
	index := tools.BuildToolSchemaIndex()
	s, err := tools.GetToolSchemaByName(index, "query_session_content")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Type != "object" {
		t.Errorf("expected object type, got %s", s.Type)
	}
	// must have role parameter
	if _, ok := s.Properties["role"]; !ok {
		t.Error("query_session_content must have 'role' parameter")
	}
	// role is required
	found := false
	for _, r := range s.Required {
		if r == "role" {
			found = true
		}
	}
	if !found {
		t.Error("query_session_content: 'role' must be required")
	}
}

func TestQuerySessionSignalsSchema(t *testing.T) {
	index := tools.BuildToolSchemaIndex()
	s, err := tools.GetToolSchemaByName(index, "query_session_signals")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := s.Properties["type"]; !ok {
		t.Error("query_session_signals must have 'type' parameter")
	}
	found := false
	for _, r := range s.Required {
		if r == "type" {
			found = true
		}
	}
	if !found {
		t.Error("query_session_signals: 'type' must be required")
	}
}

func TestQueryFileActivitySchema(t *testing.T) {
	index := tools.BuildToolSchemaIndex()
	s, err := tools.GetToolSchemaByName(index, "query_file_activity")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := s.Properties["type"]; !ok {
		t.Error("query_file_activity must have 'type' parameter")
	}
	found := false
	for _, r := range s.Required {
		if r == "type" {
			found = true
		}
	}
	if !found {
		t.Error("query_file_activity: 'type' must be required")
	}
}

func TestValidateToolArgs_QuerySessionContent(t *testing.T) {
	err := tools.ValidateToolArgs("query_session_content", map[string]interface{}{
		"role":  "user",
		"limit": float64(10),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateToolArgs_QuerySessionSignals(t *testing.T) {
	err := tools.ValidateToolArgs("query_session_signals", map[string]interface{}{
		"type": "errors",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateToolArgs_QueryFileActivity(t *testing.T) {
	err := tools.ValidateToolArgs("query_file_activity", map[string]interface{}{
		"type": "snapshots",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestQuerySessionContentSchema_ToolRole_DescribesContextFields verifies that the
// block_type parameter description mentions context fields (timestamp/sessionId/turn).
func TestQuerySessionContentSchema_ToolRole_DescribesContextFields(t *testing.T) {
	index := tools.BuildToolSchemaIndex()
	s, err := tools.GetToolSchemaByName(index, "query_session_content")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	prop, ok := s.Properties["block_type"]
	if !ok {
		t.Fatal("query_session_content must have 'block_type' parameter")
	}
	desc := prop.Description
	if !strings.Contains(desc, "timestamp") && !strings.Contains(desc, "sessionId") {
		t.Errorf("block_type description should mention context fields (timestamp/sessionId), got: %q", desc)
	}
}

// Phase D-description: Description hints tests (TASK-13)

func TestQuerySessionContentDescriptionHints(t *testing.T) {
	defs := tools.GetToolDefinitions()
	for _, tool := range defs {
		if tool.Name == "query_session_content" {
			if !strings.Contains(tool.Description, "timestamp") {
				t.Errorf("query_session_content description should contain 'timestamp', got: %q", tool.Description)
			}
			if !strings.Contains(tool.Description, "inspect_session_files") {
				t.Errorf("query_session_content description should contain 'inspect_session_files', got: %q", tool.Description)
			}
			return
		}
	}
	t.Fatal("query_session_content not found in tool definitions")
}

func TestQuerySessionSignalsDescriptionHints(t *testing.T) {
	defs := tools.GetToolDefinitions()
	for _, tool := range defs {
		if tool.Name == "query_session_signals" {
			if !strings.Contains(tool.Description, "since") {
				t.Errorf("query_session_signals description should contain 'since', got: %q", tool.Description)
			}
			if !strings.Contains(tool.Description, "until") {
				t.Errorf("query_session_signals description should contain 'until', got: %q", tool.Description)
			}
			return
		}
	}
	t.Fatal("query_session_signals not found in tool definitions")
}

func TestExecuteStage2QueryDescriptionHints(t *testing.T) {
	defs := tools.GetToolDefinitions()
	for _, tool := range defs {
		if tool.Name == "execute_stage2_query" {
			if !strings.Contains(tool.Description, "inspect_session_files") {
				t.Errorf("execute_stage2_query description should contain 'inspect_session_files', got: %q", tool.Description)
			}
			if !strings.Contains(tool.Description, "transform") {
				t.Errorf("execute_stage2_query description should contain 'transform', got: %q", tool.Description)
			}
			return
		}
	}
	t.Fatal("execute_stage2_query not found in tool definitions")
}

// DIR-024: get_session_directory and get_session_metadata must advertise
// "provider" and "working_dir" so the Stage 1 discovery tools describe the
// same provider-aware contract as the convenience query tools.
func TestGetSessionDirectoryAndMetadataSchema_AdvertiseProviderAndWorkingDir(t *testing.T) {
	index := tools.BuildToolSchemaIndex()

	for _, name := range []string{"get_session_directory", "get_session_metadata"} {
		s, err := tools.GetToolSchemaByName(index, name)
		if err != nil {
			t.Fatalf("unexpected error for %s: %v", name, err)
		}
		if _, ok := s.Properties["provider"]; !ok {
			t.Errorf("%s must have 'provider' parameter", name)
		}
		if _, ok := s.Properties["working_dir"]; !ok {
			t.Errorf("%s must have 'working_dir' parameter", name)
		}
	}
}

// Phase D: Old tools must be removed from tool definitions.
func TestOldToolsRemovedFromDefinitions(t *testing.T) {
	removedTools := []string{
		"query_tool_errors",
		"query_token_usage",
		"query_system_errors",
		"query_timestamps",
		"query_tools",
		"query_summaries",
		"query_tool_blocks",
		"query_user_messages",
		"query_conversation_flow",
		"query_file_snapshots",
	}
	index := tools.BuildToolSchemaIndex()
	for _, name := range removedTools {
		if _, ok := index[name]; ok {
			t.Errorf("old tool %q should have been removed from definitions in Phase D", name)
		}
	}
}

// stalePreAgyProviderList is the pre-agy hardcoded provider list no schema may
// still contain. It is assembled from two literals so this test file itself
// never contains the contiguous string the repository scan rejects.
var stalePreAgyProviderList = `"claude", "codex", ` + `or "all"`

// canonicalProviderNames returns selection.Names() plus the "all"
// pseudo-provider, in the order an advertised accepted-value list renders.
func canonicalProviderNames() []string {
	return append(append([]string{}, selection.Names()...), selection.AllName)
}

// expectedProviderList renders the accepted provider values independently of
// the production helper, so the assertion pins the derivation from
// selection.Names() rather than copying whatever the helper produces.
func expectedProviderList() string {
	quoted := make([]string, len(canonicalProviderNames()))
	for i, name := range canonicalProviderNames() {
		quoted[i] = strconv.Quote(name)
	}
	return strings.Join(quoted[:len(quoted)-1], ", ") + ", or " + quoted[len(quoted)-1]
}

// TestProviderDescription_DerivesFromSelectionNames pins the single source of
// truth: the shared provider description lists exactly the canonical provider
// set (selection.Names()) plus "all", so registering a provider there updates
// every tool schema at once.
func TestProviderDescription_DerivesFromSelectionNames(t *testing.T) {
	desc := tools.ProviderDescription()
	if want := expectedProviderList(); !strings.Contains(desc, want) {
		t.Errorf("ProviderDescription() must contain the canonical provider list %q; got: %q", want, desc)
	}
	for _, name := range canonicalProviderNames() {
		if !strings.Contains(desc, strconv.Quote(name)) {
			t.Errorf("ProviderDescription() must mention canonical provider %q; got: %q", name, desc)
		}
	}
	if strings.Contains(desc, stalePreAgyProviderList) {
		t.Error("ProviderDescription() still contains the pre-agy hardcoded provider list")
	}
}

// TestProviderParameterDescriptions_AdvertiseEveryCanonicalProvider is the
// gap-mcp-provider-description-omits-agy regression: every tool schema that
// advertises the provider filter must list every canonical provider
// (derived from selection.Names(), not a hardcoded copy), and the pre-agy
// hardcoded list must be gone. query_turn_cost is the one
// deliberately provider-restricted tool: it must still name the rejected
// providers (including agy) instead of going silent about them.
func TestProviderParameterDescriptions_AdvertiseEveryCanonicalProvider(t *testing.T) {
	wantList := expectedProviderList()
	canonical := make(map[string]bool, len(providerToolsExpected))
	for _, name := range providerToolsExpected {
		canonical[name] = true
	}

	providerTools := 0
	seen := make(map[string]bool, len(providerToolsExpected))
	for _, def := range tools.GetToolDefinitions() {
		prop, ok := def.InputSchema.Properties["provider"]
		if !ok {
			continue
		}
		providerTools++
		if canonical[def.Name] {
			seen[def.Name] = true
			if !strings.Contains(prop.Description, wantList) {
				t.Errorf("%s provider description must advertise the canonical provider list %q; got: %q",
					def.Name, wantList, prop.Description)
			}
		}
		if strings.Contains(prop.Description, stalePreAgyProviderList) {
			t.Errorf("%s provider description still contains the pre-agy hardcoded provider list", def.Name)
		}
		if !strings.Contains(prop.Description, strconv.Quote(selection.AllName)) {
			t.Errorf("%s provider description must mention the %q pseudo-provider; got: %q",
				def.Name, selection.AllName, prop.Description)
		}
		if !strings.Contains(prop.Description, `"agy"`) {
			t.Errorf("%s provider description must mention agy (accepted or explicitly rejected); got: %q",
				def.Name, prop.Description)
		}
	}

	// AC: the 14 provider-filter tools all hit. Missing names fail loudly.
	for _, name := range providerToolsExpected {
		if !seen[name] {
			t.Errorf("expected tool %q to declare a provider parameter", name)
		}
	}
	if len(seen) != len(providerToolsExpected) {
		t.Errorf("expected %d provider-filter tools to be present, got %d", len(providerToolsExpected), len(seen))
	}
	// query_turn_cost also declares the parameter, but only claude is valid.
	if want := len(providerToolsExpected) + 1; providerTools != want {
		t.Errorf("expected %d tools to declare a provider parameter (%d provider-filter + query_turn_cost), got %d",
			want, len(providerToolsExpected), providerTools)
	}
}

// TestQueryTurnCost_ProviderDescriptionStaysClaudeOnly guards the deliberate
// exception: query_turn_cost names agy only to say it is rejected, and must
// never advertise the multi-provider filter as accepted.
func TestQueryTurnCost_ProviderDescriptionStaysClaudeOnly(t *testing.T) {
	for _, def := range tools.GetToolDefinitions() {
		if def.Name != "query_turn_cost" {
			continue
		}
		desc := def.InputSchema.Properties["provider"].Description
		if !strings.Contains(desc, `Only "claude" is supported`) {
			t.Errorf("query_turn_cost provider description must state claude-only support; got: %q", desc)
		}
		if strings.Contains(desc, expectedProviderList()) {
			t.Errorf("query_turn_cost provider description must not advertise agy/codex/all as accepted; got: %q", desc)
		}
		return
	}
	t.Fatal("query_turn_cost not found in tool definitions")
}

// providerToolsExpected documents the 14 tools that advertise the shared
// provider filter (4 query tools + 6 analysis tools +
// get_session_directory/get_session_metadata + 2 sequence tools).
var providerToolsExpected = []string{
	"query_session_content", "query_session_signals", "query_file_activity", "query_sessions",
	"analyze_errors", "analyze_bugs", "quality_scan", "get_work_patterns", "get_timeline", "get_tech_debt",
	"get_session_directory", "get_session_metadata",
	"query_edit_sequences", "query_tool_sequences",
}
