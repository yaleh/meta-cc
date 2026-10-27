package dispatch

import (
	"github.com/yaleh/meta-cc/internal/config"
	pipelinepkg "github.com/yaleh/meta-cc/internal/mcp/pipeline"
	mcquery "github.com/yaleh/meta-cc/internal/mcp/query"
	toolspkg "github.com/yaleh/meta-cc/internal/mcp/tools"
)

// PipelineConfig aliases the pipeline config type so executor-side wrappers
// can keep their public signatures without importing mcp/pipeline.
type PipelineConfig = pipelinepkg.PipelineConfig

// BuildResponse runs the response pipeline for a query handler result.
func BuildResponse(cfg *config.Config, result mcquery.QueryResult, args map[string]interface{}, toolName string, pc pipelinepkg.PipelineConfig) (string, error) {
	return pipelinepkg.BuildResponse(cfg, result, args, toolName, pc)
}

// NewToolPipelineConfig creates a PipelineConfig from args map.
func NewToolPipelineConfig(toolName string, args map[string]interface{}) pipelinepkg.PipelineConfig {
	return pipelinepkg.PipelineConfig{
		JQFilter:                GetStringParam(args, "jq_filter", ".[]"),
		StatsOnly:               GetBoolParam(args, "stats_only", false),
		StatsFirst:              GetBoolParam(args, "stats_first", false),
		OutputFormat:            GetStringParam(args, "output_format", "jsonl"),
		MaxMessageLength:        GetIntParam(args, "max_message_length", 0),
		ContentSummary:          GetBoolParam(args, "content_summary", false),
		PreviewLength:           GetIntParam(args, "preview_length", pipelinepkg.DefaultPreviewLength),
		GroupBySession:          GetBoolParam(args, "group_by_session", false),
		StatsLevel:              GetStringParam(args, "stats_level", "turn"),
		ContextTurns:            GetIntParam(args, "context_turns", 0),
		UseTimestampStats:       pipelinepkg.TimestampStatsTools[toolName],
		ApplyMessageFilters:     toolName == "query_session_content",
		ExcludeCompactSummaries: GetBoolParam(args, "exclude_compact_summaries", true),
		IncludeSubagents:        GetBoolParam(args, "include_subagents", true),
		Offset:                  GetIntParam(args, "offset", 0),
		PageSize:                GetIntParam(args, "page_size", 0),
	}
}

// DetermineScope returns the scope for a tool call.
func DetermineScope(toolName string, args map[string]interface{}) string {
	defaultScope := "project"
	if toolName == "get_session_stats" {
		defaultScope = "session"
	}
	return GetStringParam(args, "scope", defaultScope)
}

// ValidateToolArgs validates a tool name's arguments against the tool schema.
func ValidateToolArgs(toolName string, args map[string]interface{}) error {
	return toolspkg.ValidateToolArgs(toolName, args)
}
