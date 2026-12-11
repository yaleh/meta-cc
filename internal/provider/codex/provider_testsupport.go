package codex

import (
	"github.com/yaleh/meta-cc/internal/locator/codex"
	"github.com/yaleh/meta-cc/internal/provider/codex/appserver"
)

// ThreadSource is the app-server RPC surface (thread/list, thread/read)
// that Provider's app-server backend depends on — an alias of
// appserver.ThreadSource. It is exported ONLY so other internal packages'
// tests (e.g. internal/mcp/executor's query_sessions_handler_test.go) can
// inject a fake app-server and exercise the REAL dispatch/ListSessionsPage/
// FetchSessionsBounded code path end to end — including DIR-039's
// partial-result-plus-warning behavior on a mid-pagination failure —
// without spawning a real `codex app-server` subprocess. Production code
// never names this type; it exists purely as a cross-package test seam.
type ThreadSource = appserver.ThreadSource

// NewProviderForAppServerTest builds a Provider in the given mode whose
// app-server backend is wired directly to src instead of spawning a
// subprocess. Exported test seam — not for production use. See ThreadSource.
func NewProviderForAppServerTest(loc *codex.CodexLocator, mode Mode, src ThreadSource) *Provider {
	return newProvider(loc, mode, appserver.NewBackendWithSource(src))
}
