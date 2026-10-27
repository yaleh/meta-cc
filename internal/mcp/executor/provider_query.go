package executor

import (
	"github.com/yaleh/meta-cc/internal/mcp/executor/dispatch"
	"github.com/yaleh/meta-cc/internal/mcp/executor/providerquery"
)

// provider_query.go keeps the executor-facing method names (used by this
// package's tests and the consolidated handlers); the implementation now lives
// in the providerquery subpackage.

// ExecuteQueryForProvider runs a provider-scoped query.
func (e *ToolExecutor) ExecuteQueryForProvider(providerName, scope, jqFilter string, limit int, workingDir string, includeSubagents ...bool) (dispatch.QueryResult, error) {
	return providerquery.ExecuteForProvider(e, providerName, scope, jqFilter, limit, workingDir, includeSubagents...)
}

// ExecuteQueryWithTimeRangeForProvider runs a provider-scoped query with a
// time range.
func (e *ToolExecutor) ExecuteQueryWithTimeRangeForProvider(providerName, scope, jqFilter string, limit int, workingDir string, tr dispatch.ParsedTimeRange, includeSubagents ...bool) (dispatch.QueryResult, error) {
	return providerquery.ExecuteWithTimeRangeForProvider(providerName, scope, jqFilter, limit, workingDir, tr, includeSubagents...)
}

// ExecuteQueryForSession is the DIR-030 exact-session_id fast path.
func (e *ToolExecutor) ExecuteQueryForSession(providerName, sessionID, jqFilter string, limit int, workingDir string, tr dispatch.ParsedTimeRange, includeSubagents bool) (dispatch.QueryResult, error) {
	return providerquery.ExecuteForSession(providerName, sessionID, jqFilter, limit, workingDir, tr, includeSubagents)
}

// ExecuteQuery is an internal helper for convenience tools.
func (e *ToolExecutor) ExecuteQuery(scope string, jqFilter string, limit int, workingDir string, includeSubagents ...bool) (dispatch.QueryResult, error) {
	return providerquery.ExecuteQuery(scope, jqFilter, limit, workingDir, includeSubagents...)
}

// ExecuteQueryWithTimeRange is like ExecuteQuery but applies time-range filtering.
func (e *ToolExecutor) ExecuteQueryWithTimeRange(scope string, jqFilter string, limit int, workingDir string, tr dispatch.ParsedTimeRange, includeSubagents ...bool) (dispatch.QueryResult, error) {
	return providerquery.ExecuteQueryWithTimeRange(scope, jqFilter, limit, workingDir, tr, includeSubagents...)
}

// ParseJSONL parses JSONL string into array of interfaces.
func (e *ToolExecutor) ParseJSONL(jsonlData string) ([]interface{}, error) {
	return providerquery.ParseJSONL(jsonlData)
}

// runProviderJQ applies a compiled jq filter to already-built provider
// records (kept for this package's tests).
func runProviderJQ(records []map[string]interface{}, jqFilter string, limit int, tr dispatch.ParsedTimeRange) ([]interface{}, error) {
	return providerquery.RunJQ(records, jqFilter, limit, tr)
}

// dispatchProviderQuery routes a query, preferring the exact-session fast path.
func (e *ToolExecutor) dispatchProviderQuery(providerName, scope, jqFilter string, limit int, workingDir, sessionID string, tr dispatch.ParsedTimeRange, includeSubagents bool) (dispatch.QueryResult, error) {
	return providerquery.DispatchProviderQuery(e, providerName, scope, jqFilter, limit, workingDir, sessionID, tr, includeSubagents)
}

// DispatchProviderQuery implements dispatch.Dispatcher.
func (e *ToolExecutor) DispatchProviderQuery(providerName, scope, jqFilter string, limit int, workingDir, sessionID string, tr dispatch.ParsedTimeRange, includeSubagents bool) (dispatch.QueryResult, error) {
	return e.dispatchProviderQuery(providerName, scope, jqFilter, limit, workingDir, sessionID, tr, includeSubagents)
}

// dispatchIndexedContent is the indexed-content opt-in used by
// query_session_content.
func (e *ToolExecutor) dispatchIndexedContent(providerName, scope, literal, jqFilter string, limit int, workingDir, sessionID string, tr dispatch.ParsedTimeRange, includeSubagents bool) (dispatch.QueryResult, error) {
	return providerquery.DispatchIndexedContent(e, providerName, scope, literal, jqFilter, limit, workingDir, sessionID, tr, includeSubagents)
}

// DispatchIndexedContent implements dispatch.Dispatcher.
func (e *ToolExecutor) DispatchIndexedContent(providerName, scope, literal, jqFilter string, limit int, workingDir, sessionID string, tr dispatch.ParsedTimeRange, includeSubagents bool) (dispatch.QueryResult, error) {
	return e.dispatchIndexedContent(providerName, scope, literal, jqFilter, limit, workingDir, sessionID, tr, includeSubagents)
}
