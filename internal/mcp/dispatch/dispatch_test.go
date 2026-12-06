package dispatch

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/yaleh/meta-cc/internal/mcp/executor"
	"github.com/yaleh/meta-cc/internal/mcp/schema"
	"github.com/yaleh/meta-cc/internal/mcp/tools"
	"github.com/yaleh/meta-cc/internal/mcp/transport"
	"github.com/yaleh/meta-cc/internal/version"
)

func newTestDispatcher() *Dispatcher {
	return New(executor.NewToolExecutor(), nil)
}

// captureOutput redirects the transport writer to a buffer for the duration of
// the test.
func captureOutput(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	orig := transport.OutputWriter
	transport.OutputWriter = buf
	t.Cleanup(func() { transport.OutputWriter = orig })
	return buf
}

func TestHandleInitialize(t *testing.T) {
	req := transport.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "initialize",
		Params:  map[string]interface{}{},
	}

	buf := captureOutput(t)

	newTestDispatcher().handleInitialize(context.Background(), req)

	var resp transport.JSONRPCResponse
	if err := json.Unmarshal(buf.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp.JSONRPC != "2.0" {
		t.Errorf("expected jsonrpc=2.0, got %s", resp.JSONRPC)
	}

	// ID is float64 when unmarshaled from JSON
	if id, ok := resp.ID.(float64); !ok || int(id) != 1 {
		t.Errorf("expected id=1, got %v (type %T)", resp.ID, resp.ID)
	}

	if resp.Error != nil {
		t.Errorf("expected no error, got %v", resp.Error)
	}

	// Check that result contains protocolVersion
	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		t.Fatal("expected result to be a map")
	}

	if _, hasVersion := result["protocolVersion"]; !hasVersion {
		t.Error("expected protocolVersion in result")
	}
}

// TestHandleInitialize_ServerInfoMatchesCanonicalVersion locks the live
// initialize response to internal/version.Version — the single source of
// truth for the current release version (DIR-025). If this ever drifts
// (e.g. someone reintroduces a hardcoded literal), this test fails.
func TestHandleInitialize_ServerInfoMatchesCanonicalVersion(t *testing.T) {
	req := transport.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "initialize",
		Params:  map[string]interface{}{},
	}

	buf := captureOutput(t)

	newTestDispatcher().handleInitialize(context.Background(), req)

	var resp transport.JSONRPCResponse
	if err := json.Unmarshal(buf.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		t.Fatal("expected result to be a map")
	}

	serverInfo, ok := result["serverInfo"].(map[string]interface{})
	if !ok {
		t.Fatal("expected serverInfo in result")
	}

	if got := serverInfo["version"]; got != version.Version {
		t.Errorf("serverInfo.version = %v, want %q (internal/version.Version)", got, version.Version)
	}
	if got := serverInfo["name"]; got != version.ServerName {
		t.Errorf("serverInfo.name = %v, want %q (internal/version.ServerName)", got, version.ServerName)
	}
}

func TestHandleToolsList(t *testing.T) {
	req := transport.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      2,
		Method:  "tools/list",
		Params:  map[string]interface{}{},
	}

	buf := captureOutput(t)

	newTestDispatcher().handleToolsList(context.Background(), req)

	var resp transport.JSONRPCResponse
	if err := json.Unmarshal(buf.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp.JSONRPC != "2.0" {
		t.Errorf("expected jsonrpc=2.0, got %s", resp.JSONRPC)
	}

	if resp.Error != nil {
		t.Errorf("expected no error, got %v", resp.Error)
	}

	// Check that result contains tools array
	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		t.Fatal("expected result to be a map")
	}

	toolsInterface, ok := result["tools"]
	if !ok {
		t.Fatal("expected tools field in result")
	}

	// tools is []interface{} when unmarshaled from JSON
	toolsSlice, ok := toolsInterface.([]interface{})
	if !ok {
		t.Fatalf("expected tools to be a slice, got %T", toolsInterface)
	}

	// TASK-7: Consolidated 10 old query_* tools into 3 new tools
	// Total: 15 tools
	// - 3 consolidated query tools (query_session_content, query_session_signals, query_file_activity)
	// - 1 utility tool (cleanup_temp_files)
	// - 4 two-stage query tools (get_session_directory, inspect_session_files, execute_stage2_query, get_session_metadata)
	// - 6 analysis tools (analyze_errors, quality_scan, get_work_patterns, get_timeline, analyze_bugs, get_tech_debt)
	// - 1 doc session signals tool (query_edit_sequences)
	// DIR-030 added query_sessions (metadata-first session discovery): 16 tools.
	// gap-routine-architecture-analysis-dup-tool-sequence-engine added
	// query_tool_sequences (the single tool-sequence engine over the MCP
	// surface): 17 tools.
	// gap-turn-cost-reading added query_turn_cost (per-assistant-turn cost
	// reading): 18 tools.
	if len(toolsSlice) != 18 {
		t.Errorf("expected 18 tools after adding query_turn_cost, got %d", len(toolsSlice))
	}
}

func TestHandleRequest_UnknownMethod(t *testing.T) {
	req := transport.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      3,
		Method:  "unknown/method",
		Params:  map[string]interface{}{},
	}

	buf := captureOutput(t)

	newTestDispatcher().HandleRequest(req)

	var resp transport.JSONRPCResponse
	if err := json.Unmarshal(buf.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp.Error == nil {
		t.Error("expected error for unknown method")
	}

	if resp.Error.Code != -32601 {
		t.Errorf("expected error code -32601, got %d", resp.Error.Code)
	}
}

func TestWriteResponse(t *testing.T) {
	buf := captureOutput(t)

	result := map[string]interface{}{
		"test": "value",
	}

	transport.WriteResponse(123, result)

	var resp transport.JSONRPCResponse
	if err := json.Unmarshal(buf.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp.JSONRPC != "2.0" {
		t.Errorf("expected jsonrpc=2.0, got %s", resp.JSONRPC)
	}

	// ID is float64 when unmarshaled from JSON
	if id, ok := resp.ID.(float64); !ok || int(id) != 123 {
		t.Errorf("expected id=123, got %v (type %T)", resp.ID, resp.ID)
	}

	if resp.Error != nil {
		t.Errorf("expected no error, got %v", resp.Error)
	}

	resultMap, ok := resp.Result.(map[string]interface{})
	if !ok {
		t.Fatal("expected result to be a map")
	}

	if resultMap["test"] != "value" {
		t.Errorf("expected test=value, got %v", resultMap["test"])
	}
}

func TestWriteError(t *testing.T) {
	buf := captureOutput(t)

	transport.WriteError(456, -32600, "Invalid Request")

	var resp transport.JSONRPCResponse
	if err := json.Unmarshal(buf.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp.JSONRPC != "2.0" {
		t.Errorf("expected jsonrpc=2.0, got %s", resp.JSONRPC)
	}

	// ID is float64 when unmarshaled from JSON
	if id, ok := resp.ID.(float64); !ok || int(id) != 456 {
		t.Errorf("expected id=456, got %v (type %T)", resp.ID, resp.ID)
	}

	if resp.Error == nil {
		t.Fatal("expected error to be present")
	}

	if resp.Error.Code != -32600 {
		t.Errorf("expected error code -32600, got %d", resp.Error.Code)
	}

	if resp.Error.Message != "Invalid Request" {
		t.Errorf("expected message='Invalid Request', got %s", resp.Error.Message)
	}
}

func TestHandleToolsCall_MissingToolName(t *testing.T) {
	req := transport.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/call",
		Params: map[string]interface{}{
			// Missing "name" field
			"arguments": map[string]interface{}{},
		},
	}

	buf := captureOutput(t)

	newTestDispatcher().handleToolsCall(context.Background(), req)

	var resp transport.JSONRPCResponse
	if err := json.Unmarshal(buf.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp.Error == nil {
		t.Error("expected error for missing tool name")
	}
}

func TestHandleRequest_AllMethods(t *testing.T) {
	tests := []struct {
		name      string
		method    string
		expectErr bool
	}{
		{
			name:      "initialize",
			method:    "initialize",
			expectErr: false,
		},
		{
			name:      "tools/list",
			method:    "tools/list",
			expectErr: false,
		},
		{
			name:      "unknown method",
			method:    "unknown/method",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := transport.JSONRPCRequest{
				JSONRPC: "2.0",
				ID:      1,
				Method:  tt.method,
				Params:  map[string]interface{}{},
			}

			buf := captureOutput(t)

			newTestDispatcher().HandleRequest(req)

			var resp transport.JSONRPCResponse
			if err := json.Unmarshal(buf.Bytes(), &resp); err != nil {
				t.Fatalf("failed to parse response: %v", err)
			}

			if tt.expectErr {
				if resp.Error == nil {
					t.Error("expected error")
				}
			} else {
				if resp.Error != nil {
					t.Errorf("expected no error, got %v", resp.Error)
				}
			}
		})
	}
}

// TestHandleRequest_RecoversFromPanic verifies the DIR-060 dispatch-level
// guard: a panic raised anywhere inside request handling must be recovered and
// turned into a JSON-RPC internal-error response, not crash the process. A nil
// executor forces a deterministic nil-pointer dereference inside
// handleToolsCall, exercising the real dispatch → recover path.
func TestHandleRequest_RecoversFromPanic(t *testing.T) {
	buf := captureOutput(t)

	d := newTestDispatcher()
	d.Executor = nil // force a panic inside handleToolsCall

	req := transport.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      99,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name":      "query_session_signals",
			"arguments": map[string]interface{}{},
		},
	}

	// Must not let the panic escape.
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("HandleRequest let a panic escape the dispatch guard: %v", r)
		}
	}()
	d.HandleRequest(req)

	var resp transport.JSONRPCResponse
	if err := json.Unmarshal(buf.Bytes(), &resp); err != nil {
		t.Fatalf("expected a JSON-RPC error response after recovered panic, got parse error: %v (raw=%q)", err, buf.String())
	}
	if resp.Error == nil {
		t.Fatal("expected an error response from the recovered panic, got none")
	}
	if resp.Error.Code != -32603 {
		t.Errorf("expected JSON-RPC internal error code -32603, got %d", resp.Error.Code)
	}
	if id, ok := resp.ID.(float64); !ok || int(id) != 99 {
		t.Errorf("expected id=99 preserved on the error response, got %v (%T)", resp.ID, resp.ID)
	}
}

// TestWritePanicError unit-tests the panic-to-error-response helper in
// isolation: it must emit a well-formed JSON-RPC -32603 error carrying the
// request id and a message describing the recovered value.
func TestWritePanicError(t *testing.T) {
	buf := captureOutput(t)

	transport.WritePanicError(7, "tools/call", "runtime error: slice bounds out of range")

	var resp transport.JSONRPCResponse
	if err := json.Unmarshal(buf.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse panic error response: %v", err)
	}
	if resp.Error == nil {
		t.Fatal("expected error to be present")
	}
	if resp.Error.Code != -32603 {
		t.Errorf("expected code -32603, got %d", resp.Error.Code)
	}
	if id, ok := resp.ID.(float64); !ok || int(id) != 7 {
		t.Errorf("expected id=7, got %v (%T)", resp.ID, resp.ID)
	}
	if resp.Error.Message == "" {
		t.Error("expected a non-empty panic error message")
	}
}

func TestQuerySessionContentHasOutputWarning(t *testing.T) {
	defs := tools.GetToolDefinitions()

	var querySessionContentTool *schema.Tool
	for i := range defs {
		if defs[i].Name == "query_session_content" {
			querySessionContentTool = &defs[i]
			break
		}
	}

	if querySessionContentTool == nil {
		t.Fatal("query_session_content tool not found")
	}

	// Verify max_message_length parameter exists
	props := querySessionContentTool.InputSchema.Properties
	if _, hasParam := props["max_message_length"]; !hasParam {
		t.Error("query_session_content should have max_message_length parameter")
	}
}
