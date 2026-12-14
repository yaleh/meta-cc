package queries

import (
	"fmt"

	"github.com/yaleh/meta-cc/internal/mcp/executor/dispatch"
	mcquery "github.com/yaleh/meta-cc/internal/mcp/query"
	querypkg "github.com/yaleh/meta-cc/internal/query"
)

// HandleQueryTools implements query_session_signals(type="tool_stats").
func HandleQueryTools(e dispatch.Dispatcher, scope string, args map[string]interface{}) (mcquery.QueryResult, error) {
	providerName := dispatch.ProviderParam(args)
	toolName := dispatch.GetStringParam(args, "tool", "")
	status := dispatch.GetStringParam(args, "status", "")
	limit := dispatch.GetIntParam(args, "limit", 0)
	workingDir := dispatch.GetStringParam(args, "working_dir", "")
	includeSubagents := dispatch.GetBoolParam(args, "include_subagents", true)
	sessionID := dispatch.GetStringParam(args, "session_id", "")
	tr, err := dispatch.ParseTimeRangeFromArgs(args)
	if err != nil {
		return mcquery.QueryResult{}, err
	}

	if status != "" && status != "error" && status != "success" {
		return mcquery.QueryResult{}, fmt.Errorf("invalid status %q: must be 'error' or 'success' (or omit status to skip status filtering)", status)
	}

	jqFilter := `select(.type == "assistant") | select(.message.content[] | .type == "tool_use")`

	if toolName != "" {
		escapedTool := dispatch.EscapeJQ(toolName)
		jqFilter = fmt.Sprintf(`%s | select(.message.content[] | select(.type == "tool_use" and .name == "%s"))`, jqFilter, escapedTool)
	}

	if status == "" {
		return e.DispatchProviderQuery(providerName, scope, jqFilter, limit, workingDir, sessionID, tr, includeSubagents)
	}

	// status filtering needs the outcome (.is_error) of each tool_use, but
	// that field lives on a *separate* record: the tool_result block in the
	// next user-role JSONL entry, correlated by tool_use_id (see
	// HandleQueryToolErrors above, which reads .is_error directly off
	// tool_result blocks for a related but different query shape). The jq
	// pipeline here runs one record at a time with no cross-record join, so
	// fetch both tool_use and tool_result records in a single unbounded pass
	// (limit=0) and correlate them here; the caller's limit is applied after
	// filtering below, not before, so it isn't applied to the wrong (joined,
	// unfiltered) record set.
	joinFilter := fmt.Sprintf(
		`(%s), (select(.type == "user" and (.message.content | type == "array")) | select(.message.content[] | .type == "tool_result"))`,
		jqFilter,
	)

	joined, err := e.DispatchProviderQuery(providerName, scope, joinFilter, 0, workingDir, sessionID, tr, includeSubagents)
	if err != nil {
		return mcquery.QueryResult{}, err
	}

	isErrorByToolUseID := make(map[string]bool)
	for _, entry := range joined.Entries {
		rec, ok := entry.(map[string]interface{})
		if !ok || rec["type"] != "user" {
			continue
		}
		message, _ := rec["message"].(map[string]interface{})
		content, _ := message["content"].([]interface{})
		for _, block := range content {
			bm, ok := block.(map[string]interface{})
			if !ok || bm["type"] != "tool_result" {
				continue
			}
			id, _ := bm["tool_use_id"].(string)
			if id == "" {
				continue
			}
			isErr, _ := bm["is_error"].(bool)
			isErrorByToolUseID[id] = isErr
		}
	}

	wantError := status == "error"
	var filtered []interface{}
	for _, entry := range joined.Entries {
		rec, ok := entry.(map[string]interface{})
		if !ok || rec["type"] != "assistant" {
			continue
		}
		message, _ := rec["message"].(map[string]interface{})
		content, _ := message["content"].([]interface{})
		matched := false
		for _, block := range content {
			bm, ok := block.(map[string]interface{})
			if !ok || bm["type"] != "tool_use" {
				continue
			}
			id, _ := bm["id"].(string)
			isErr, found := isErrorByToolUseID[id]
			if !found {
				continue // no matching tool_result observed yet: status unknown, exclude
			}
			if isErr == wantError {
				matched = true
				break
			}
		}
		if matched {
			filtered = append(filtered, entry)
		}
	}

	if limit > 0 && len(filtered) > limit {
		filtered = filtered[:limit]
	}

	return mcquery.QueryResult{Entries: filtered, Warnings: joined.Warnings}, nil
}

// rawErrorJQ is the pre-DIR-097 type=errors filter: it hands back the raw
// user-role JSONL record for every failing tool_result, in whatever irregular
// shape that record happens to have. It is still reachable via the "raw" flag
// (see HandleQueryToolErrors) for consumers that need the untouched record.
const rawErrorJQ = `select(.type == "user" and (.message.content | type == "array")) | ` +
	`select(.message.content[] | select(.type == "tool_result" and .is_error == true))`

// HandleQueryToolErrors implements query_session_signals(type="errors").
//
// By default every error is projected onto the stable five-field shape
// documented in docs/guides/mcp-query-tools.md (DIR-097), so a consumer builds
// its jq against a contract instead of against the raw record variance. The
// pre-DIR-097 raw records remain available via raw=true.
func HandleQueryToolErrors(e dispatch.Dispatcher, scope string, args map[string]interface{}) (mcquery.QueryResult, error) {
	providerName := dispatch.ProviderParam(args)
	limit := dispatch.GetIntParam(args, "limit", 0)
	workingDir := dispatch.GetStringParam(args, "working_dir", "")
	includeSubagents := dispatch.GetBoolParam(args, "include_subagents", true)
	raw := dispatch.GetBoolParam(args, "raw", false)

	sessionID := dispatch.GetStringParam(args, "session_id", "")
	tr, err := dispatch.ParseTimeRangeFromArgs(args)
	if err != nil {
		return mcquery.QueryResult{}, err
	}

	if raw {
		return e.DispatchProviderQuery(providerName, scope, rawErrorJQ, limit, workingDir, sessionID, tr, includeSubagents)
	}

	// The projection needs the tool name, which lives on the assistant record
	// that issued the call — a different record from the failing tool_result.
	// The jq pipeline runs one record at a time with no cross-record join (see
	// HandleQueryTools' status filtering for the same constraint), so fetch
	// both record kinds in a single unbounded pass (limit=0) and correlate them
	// here. The caller's limit is applied after projection below, not before,
	// so it bounds projected records rather than the joined, unfiltered set.
	paired, err := e.DispatchProviderQuery(providerName, scope, querypkg.ErrorSignalJoinJQ, 0, workingDir, sessionID, tr, includeSubagents)
	if err != nil {
		return mcquery.QueryResult{}, err
	}

	projected := querypkg.ProjectErrorSignals(paired.Entries)
	if limit > 0 && len(projected) > limit {
		projected = projected[:limit]
	}

	return mcquery.QueryResult{Entries: projected, Warnings: paired.Warnings}, nil
}

// queryParams is the argument preamble every convenience query handler shares:
// the provider routing knobs plus the parsed time range. Collecting them once
// here means a new parameter is added in one place instead of being
// synchronized by hand across every handler in signals.go and content.go.
type queryParams struct {
	provider         string
	limit            int
	workingDir       string
	includeSubagents bool
	sessionID        string
	timeRange        mcquery.ParsedTimeRange
}

// parseQueryParams extracts the shared argument preamble. Callers that build a
// jq pipeline first must still route through dispatchSimpleQuery /
// dispatchIndexedQuery so the parsed range and routing knobs travel together.
func parseQueryParams(args map[string]interface{}) (queryParams, error) {
	tr, err := dispatch.ParseTimeRangeFromArgs(args)
	if err != nil {
		return queryParams{}, err
	}
	return queryParams{
		provider:         dispatch.ProviderParam(args),
		limit:            dispatch.GetIntParam(args, "limit", 0),
		workingDir:       dispatch.GetStringParam(args, "working_dir", ""),
		includeSubagents: dispatch.GetBoolParam(args, "include_subagents", true),
		sessionID:        dispatch.GetStringParam(args, "session_id", ""),
		timeRange:        tr,
	}, nil
}

// dispatchSimpleQuery runs one jq filter through the provider-query path with
// the shared argument preamble applied.
func dispatchSimpleQuery(e dispatch.Dispatcher, scope string, args map[string]interface{}, jqFilter string) (mcquery.QueryResult, error) {
	p, err := parseQueryParams(args)
	if err != nil {
		return mcquery.QueryResult{}, err
	}
	return e.DispatchProviderQuery(p.provider, scope, jqFilter, p.limit, p.workingDir, p.sessionID, p.timeRange, p.includeSubagents)
}

// dispatchIndexedQuery is the query_session_content counterpart of
// dispatchSimpleQuery: same shared preamble, but routed through the
// indexed-content opt-in with a literal candidate selector.
func dispatchIndexedQuery(e dispatch.Dispatcher, scope string, args map[string]interface{}, literal, jqFilter string) (mcquery.QueryResult, error) {
	p, err := parseQueryParams(args)
	if err != nil {
		return mcquery.QueryResult{}, err
	}
	return e.DispatchIndexedContent(p.provider, scope, literal, jqFilter, p.limit, p.workingDir, p.sessionID, p.timeRange, p.includeSubagents)
}

// HandleQueryTokenUsage implements query_session_signals(type="tokens").
//
// The selector is intentionally provider-neutral even though it looks
// Claude-shaped. Claude's transcript records already carry
// {type:"assistant", message:{usage}}; every non-Claude provider (Codex,
// agy, CodeBuddy) is first projected through providerrecords.Normalize onto
// that same canonical record shape — including a per-turn message.usage
// built from the canonical Turn.TokenUsage and message.model from
// Session.Model. A raw agy PLANNER_RESPONSE line never reaches this filter,
// and neither does a raw CodeBuddy providerData.rawUsage/providerData.usage
// record, so the fix for "tokens are always empty" belongs in the provider
// (parse the documented token/model surfaces into Turn.TokenUsage +
// Session.Model), not in a second jq branch keyed on provider.
func HandleQueryTokenUsage(e dispatch.Dispatcher, scope string, args map[string]interface{}) (mcquery.QueryResult, error) {
	jqFilter := `select(.type == "assistant" and has("message")) | select(.message | has("usage"))`
	return dispatchSimpleQuery(e, scope, args, jqFilter)
}

// HandleQuerySystemErrors implements query_session_signals(type="system_errors").
func HandleQuerySystemErrors(e dispatch.Dispatcher, scope string, args map[string]interface{}) (mcquery.QueryResult, error) {
	jqFilter := `select(.type == "system" and .subtype == "api_error")`
	return dispatchSimpleQuery(e, scope, args, jqFilter)
}

// HandleQueryFileSnapshots implements query_file_activity(type="snapshots").
func HandleQueryFileSnapshots(e dispatch.Dispatcher, scope string, args map[string]interface{}) (mcquery.QueryResult, error) {
	jqFilter := `select(.type == "file-history-snapshot" and has("messageId"))`
	return dispatchSimpleQuery(e, scope, args, jqFilter)
}

// HandleQueryTimestamps implements query_session_signals(type="timestamps").
func HandleQueryTimestamps(e dispatch.Dispatcher, scope string, args map[string]interface{}) (mcquery.QueryResult, error) {
	jqFilter := `select(.timestamp != null)`
	return dispatchSimpleQuery(e, scope, args, jqFilter)
}
