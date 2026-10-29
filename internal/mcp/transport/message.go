// Package transport implements the JSON-RPC 2.0 wire layer of the MCP server:
// the request/response envelopes, the newline-delimited framing loop that reads
// them from an io.Reader, and the writer that serializes replies to stdout.
//
// It knows nothing about which tools exist or how they run: every complete frame
// is handed to a Handler supplied by the caller.
package transport

// JSONRPCRequest is one decoded JSON-RPC request frame.
type JSONRPCRequest struct {
	JSONRPC string                 `json:"jsonrpc"`
	ID      interface{}            `json:"id"`
	Method  string                 `json:"method"`
	Params  map[string]interface{} `json:"params"`
}

// JSONRPCResponse is one JSON-RPC response frame.
type JSONRPCResponse struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      interface{}   `json:"id"`
	Result  interface{}   `json:"result,omitempty"`
	Error   *JSONRPCError `json:"error,omitempty"`
}

// JSONRPCError is the error object carried by a failed JSON-RPC response.
type JSONRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Handler processes one decoded request and is responsible for writing its
// response through WriteResponse or WriteError.
type Handler func(JSONRPCRequest)
