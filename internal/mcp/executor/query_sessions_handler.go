package executor

import (
	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/mcp/executor/dispatch"
	"github.com/yaleh/meta-cc/internal/mcp/executor/querysessions"
	codexprovider "github.com/yaleh/meta-cc/internal/provider/codex"
)

// query_sessions_handler.go keeps the executor-facing registration and test
// hooks for the DIR-030 metadata-first session discovery tool; the
// implementation now lives in the querysessions subpackage.

func init() {
	registerQueryHandler("query_sessions", handleQuerySessions)
}

// newCodexProvider is a package-level test hook: this package's tests replace
// it with a Provider backed by a fake app-server. Nil means "use the
// production constructor" (resolved inside querysessions).
var newCodexProvider func() *codexprovider.Provider

// maxLineageDepth is re-exported for this package's tests.
const maxLineageDepth = querysessions.MaxLineageDepth

func handleQuerySessions(e *ToolExecutor, scope string, args map[string]interface{}) (dispatch.QueryResult, error) {
	return querysessions.HandleQuerySessions(e, scope, args, newCodexProvider)
}

func sessionToEntry(s conversation.Session) map[string]interface{} {
	return querysessions.SessionToEntry(s)
}
