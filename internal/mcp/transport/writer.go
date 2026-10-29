package transport

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/yaleh/meta-cc/internal/mcp/metrics"
)

// OutputWriter receives every JSON-RPC response the server emits. It defaults
// to stdout; tests swap it for a buffer.
var OutputWriter io.Writer = os.Stdout

// WriteResponse emits a successful JSON-RPC response for id.
func WriteResponse(id interface{}, result interface{}) {
	resp := JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	}
	_ = json.NewEncoder(OutputWriter).Encode(resp)
}

// WriteError emits a JSON-RPC error response for id.
func WriteError(id interface{}, code int, message string) {
	resp := JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error: &JSONRPCError{
			Code:    code,
			Message: message,
		},
	}
	_ = json.NewEncoder(OutputWriter).Encode(resp)
}

// WritePanicError converts a recovered panic into a JSON-RPC internal-error
// response and records the failure, so a request-scoped panic degrades
// gracefully rather than killing the server (DIR-060).
func WritePanicError(id interface{}, method string, recovered interface{}) {
	slog.Error("recovered from panic while handling request",
		"method", method,
		"id", id,
		"panic", fmt.Sprintf("%v", recovered),
		"error_type", "internal_panic",
	)
	metrics.RecordRequest(method, "request", "error")
	metrics.RecordError("server", "internal_panic", "error")
	WriteError(id, -32603, fmt.Sprintf("internal error: recovered from panic: %v", recovered))
}
