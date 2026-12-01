// Package appserver implements a minimal client for the `codex app-server`
// stdio protocol: a newline-delimited JSON-RPC-ish stream where requests and
// responses carry an "id" and notifications omit it. Only the read-only
// stable surface needed by DIR-029 is modeled — `initialize`, `thread/list`,
// and `thread/read` — based on the schema Codex CLI 0.145 emits via
// `codex app-server generate-json-schema` and an empirical handshake against
// a scratch CODEX_HOME (see docs/reference/codex-app-server.md). Everything
// else (thread/start, approvals, mutation methods, experimental APIs) is
// deliberately out of scope: this package never issues a request that could
// create, resume, mutate, archive, or delete a Codex thread.
package appserver

import (
	"github.com/yaleh/meta-cc/internal/provider/codex/appserver/protocol"
)

// The wire-level DTOs physically live in the protocol subpackage (see its
// package doc); these aliases keep this package's existing names — and every
// in-package caller and test — compiling against the moved definitions.
// Because they are aliases (not new types), values flow freely between the
// two packages and methods such as Envelope.IsNotification, RPCError.Error,
// and ThreadItem.UnmarshalJSON remain defined on the aliased types.
type (
	Envelope         = protocol.Envelope
	RPCError         = protocol.RPCError
	ClientInfo       = protocol.ClientInfo
	InitializeParams = protocol.InitializeParams
	InitializeResult = protocol.InitializeResult
	ThreadListParams = protocol.ThreadListParams
	ThreadListResult = protocol.ThreadListResult
	ThreadReadParams = protocol.ThreadReadParams
	ThreadReadResult = protocol.ThreadReadResult
	Thread           = protocol.Thread
	Turn             = protocol.Turn
	ThreadItem       = protocol.ThreadItem
)
