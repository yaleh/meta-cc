package executor

import (
	"github.com/yaleh/meta-cc/internal/mcp/executor/dispatch"
	"github.com/yaleh/meta-cc/internal/mcp/executor/queries"
)

// handlers.go keeps the executor-facing handler names the registry and this
// package's tests use; the implementations now live in the queries subpackage.

func handleQueryUserMessages(e *ToolExecutor, scope string, args map[string]interface{}) (dispatch.QueryResult, error) {
	return queries.HandleQueryUserMessages(e, scope, args)
}

func handleQueryTools(e *ToolExecutor, scope string, args map[string]interface{}) (dispatch.QueryResult, error) {
	return queries.HandleQueryTools(e, scope, args)
}

func handleQueryToolErrors(e *ToolExecutor, scope string, args map[string]interface{}) (dispatch.QueryResult, error) {
	return queries.HandleQueryToolErrors(e, scope, args)
}

func handleQueryTokenUsage(e *ToolExecutor, scope string, args map[string]interface{}) (dispatch.QueryResult, error) {
	return queries.HandleQueryTokenUsage(e, scope, args)
}

func handleQueryConversationFlow(e *ToolExecutor, scope string, args map[string]interface{}) (dispatch.QueryResult, error) {
	return queries.HandleQueryConversationFlow(e, scope, args)
}

func handleQuerySystemErrors(e *ToolExecutor, scope string, args map[string]interface{}) (dispatch.QueryResult, error) {
	return queries.HandleQuerySystemErrors(e, scope, args)
}

func handleQueryFileSnapshots(e *ToolExecutor, scope string, args map[string]interface{}) (dispatch.QueryResult, error) {
	return queries.HandleQueryFileSnapshots(e, scope, args)
}

func handleQueryTimestamps(e *ToolExecutor, scope string, args map[string]interface{}) (dispatch.QueryResult, error) {
	return queries.HandleQueryTimestamps(e, scope, args)
}

func handleQueryToolBlocks(e *ToolExecutor, scope string, args map[string]interface{}) (dispatch.QueryResult, error) {
	return queries.HandleQueryToolBlocks(e, scope, args)
}

// EscapeJQ escapes special characters in strings for jq expressions.
func EscapeJQ(s string) string {
	return dispatch.EscapeJQ(s)
}

// containsClause builds the shared literal-substring jq select() clause.
func containsClause(contains, jqExpr string) string {
	return dispatch.ContainsClause(contains, jqExpr)
}

// parseTimeRange is the shared since/until validation path used by the
// consolidated handlers.
func parseTimeRange(args map[string]interface{}) (dispatch.ParsedTimeRange, error) {
	return dispatch.ParseTimeRangeFromArgs(args)
}
