// Package dispatch routes decoded JSON-RPC requests from the MCP server to the
// tool executor and emits the corresponding JSON-RPC responses.
//
// It owns the request lifecycle — tracing, metrics, request-scoped logging, the
// panic guard, and the tools/call output envelope — while the wire format and
// read loop live in internal/mcp/transport and the business logic lives in
// internal/mcp/executor.
package dispatch

import (
	"context"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/yaleh/meta-cc/internal/config"
	"github.com/yaleh/meta-cc/internal/mcp/metrics"
	"github.com/yaleh/meta-cc/internal/mcp/observability"
	"github.com/yaleh/meta-cc/internal/mcp/tools"
	"github.com/yaleh/meta-cc/internal/mcp/transport"
	"github.com/yaleh/meta-cc/internal/version"
)

// ToolExecutor is the slice of the tool executor the dispatcher needs. Keeping
// it an interface lets the dispatcher be constructed with a test double and
// keeps internal/mcp/executor out of the transport path.
type ToolExecutor interface {
	ExecuteTool(cfg *config.Config, toolName string, args map[string]interface{}) (string, error)
}

// Dispatcher handles JSON-RPC requests for the MCP server.
type Dispatcher struct {
	Executor ToolExecutor
	Config   *config.Config
}

// New builds a Dispatcher over executor and cfg.
func New(executor ToolExecutor, cfg *config.Config) *Dispatcher {
	return &Dispatcher{Executor: executor, Config: cfg}
}

// HandleRequest is the transport.Handler for the MCP server's JSON-RPC methods.
func (d *Dispatcher) HandleRequest(req transport.JSONRPCRequest) {
	// Top-level request guard (DIR-060): any request-scoped panic — e.g. a
	// slice-bounds overflow from a hostile pagination parameter — must degrade
	// to a JSON-RPC error response instead of crashing the whole server
	// process (a denial of service triggerable by any client). Registered
	// first so it runs last (LIFO), after the span/metrics defers below have
	// unwound. HandleRequest is invoked synchronously per request from the
	// transport read loop, so recovering here keeps the loop serving subsequent
	// requests.
	defer func() {
		if r := recover(); r != nil {
			transport.WritePanicError(req.ID, req.Method, r)
		}
	}()

	// Create root span for the request
	ctx := context.Background()
	var span trace.Span
	if observability.GetTracer() != nil {
		ctx, span = observability.GetTracer().Start(ctx, "jsonrpc.request",
			trace.WithAttributes(
				attribute.String("rpc.method", req.Method),
				attribute.String("rpc.jsonrpc.version", req.JSONRPC),
			),
		)
		defer span.End()
	}

	// Track request queue depth (arrival)
	metrics.RecordRequestQueueInc()

	traceID := observability.GetTraceID(ctx)
	spanID := observability.GetSpanID(ctx)

	slog.Debug("handling JSON-RPC request",
		"method", req.Method,
		"id", req.ID,
		"trace_id", traceID,
		"span_id", spanID,
	)

	// Track concurrent requests (processing starts)
	metrics.RecordRequestQueueDec()
	metrics.RecordConcurrentRequestInc()
	defer metrics.RecordConcurrentRequestDec()

	switch req.Method {
	case "initialize":
		d.handleInitialize(ctx, req)
	case "tools/list":
		// Record tools/list request (no tool name)
		metrics.RecordRequest("list", "tools/list", "success")
		d.handleToolsList(ctx, req)
	case "tools/call":
		d.handleToolsCall(ctx, req)
	default:
		slog.Warn("unknown method requested",
			"method", req.Method,
			"id", req.ID,
			"trace_id", traceID,
			"span_id", spanID,
		)
		// Record unknown method as error
		metrics.RecordRequest("unknown", req.Method, "invalid")
		metrics.RecordError("server", "validation_error", "error")
		if span != nil {
			span.SetStatus(codes.Error, "Method not found")
			span.RecordError(nil)
		}
		transport.WriteError(req.ID, -32601, "Method not found")
	}
}

func (d *Dispatcher) handleInitialize(ctx context.Context, req transport.JSONRPCRequest) {
	traceID := observability.GetTraceID(ctx)
	slog.Info("initialize request",
		"trace_id", traceID,
	)

	result := map[string]interface{}{
		"protocolVersion": "2024-11-05",
		"capabilities": map[string]interface{}{
			"tools": map[string]bool{},
		},
		"serverInfo": map[string]string{
			"name":    version.ServerName,
			"version": version.Version,
		},
	}
	transport.WriteResponse(req.ID, result)
}

func (d *Dispatcher) handleToolsList(ctx context.Context, req transport.JSONRPCRequest) {
	traceID := observability.GetTraceID(ctx)
	slog.Debug("tools list request",
		"trace_id", traceID,
	)

	defs := tools.GetToolDefinitions()
	result := map[string]interface{}{
		"tools": defs,
	}
	transport.WriteResponse(req.ID, result)
}

func (d *Dispatcher) handleToolsCall(ctx context.Context, req transport.JSONRPCRequest) {
	// Extract tool name and arguments
	params := req.Params
	toolName, ok := params["name"].(string)
	if !ok {
		traceID := observability.GetTraceID(ctx)
		slog.Error("invalid params: missing tool name",
			"error_type", "validation_error",
			"request_id", req.ID,
			"trace_id", traceID,
		)
		// Record validation error
		metrics.RecordRequest("unknown", "tools/call", "invalid")
		metrics.RecordError("server", "validation_error", "error")
		transport.WriteError(req.ID, -32602, "Invalid params: missing tool name")
		return
	}

	arguments, ok := params["arguments"].(map[string]interface{})
	if !ok {
		arguments = make(map[string]interface{})
	}

	// Create tool execution span
	var span trace.Span
	if observability.GetTracer() != nil {
		ctx, span = observability.GetTracer().Start(ctx, "tool.execute",
			trace.WithAttributes(
				attribute.String("tool.name", toolName),
			),
		)
		defer span.End()
	}

	// Create request-scoped logger
	logger, requestID := observability.NewRequestLogger(toolName)

	// Get scope for logging
	scope := "project" // default
	if s, ok := arguments["scope"].(string); ok {
		scope = s
	}

	traceID := observability.GetTraceID(ctx)
	spanID := observability.GetSpanID(ctx)

	start := time.Now()

	logger.Info("tool execution started",
		"scope", scope,
		"trace_id", traceID,
		"span_id", spanID,
	)

	// Execute tool
	output, err := d.Executor.ExecuteTool(d.Config, toolName, arguments)
	elapsed := time.Since(start)

	if err != nil {
		errorType := observability.ClassifyError(err)
		logger.Error("tool execution failed",
			"error", err.Error(),
			"error_type", errorType,
			"duration_ms", elapsed.Milliseconds(),
			"trace_id", traceID,
			"span_id", spanID,
		)

		// Record span error
		if span != nil {
			span.SetStatus(codes.Error, err.Error())
			span.RecordError(err)
			span.SetAttributes(
				attribute.String("error.type", errorType),
			)
		}

		// Record error metrics
		metrics.RecordRequest(toolName, "tools/call", "error")
		metrics.RecordError(toolName, errorType, metrics.GetErrorSeverity(errorType))
		metrics.RecordRequestDuration(toolName, "error", elapsed)

		// Record USE error metrics (resource errors, timeout errors)
		if resourceType := metrics.ClassifyResourceError(err); resourceType != "" {
			metrics.RecordResourceError(resourceType)
			logger.Debug("resource error detected",
				"resource_type", resourceType,
				"trace_id", traceID,
			)
		}
		if contextType := metrics.ClassifyTimeoutError(err); contextType != "" {
			metrics.RecordTimeoutError(contextType)
			logger.Debug("timeout error detected",
				"context_type", contextType,
				"trace_id", traceID,
			)
		}

		transport.WriteError(req.ID, -32603, err.Error())
		return
	}

	logger.Info("tool execution completed",
		"status", "success",
		"duration_ms", elapsed.Milliseconds(),
		"output_length", len(output),
		"trace_id", traceID,
		"span_id", spanID,
	)

	// Record span success
	if span != nil {
		span.SetStatus(codes.Ok, "success")
		span.SetAttributes(
			attribute.Int("output.length", len(output)),
			attribute.Int64("duration.ms", elapsed.Milliseconds()),
		)
	}

	// Record success metrics
	metrics.RecordRequest(toolName, "tools/call", "success")
	metrics.RecordRequestDuration(toolName, "success", elapsed)

	// Return result
	result := map[string]interface{}{
		"content": []map[string]interface{}{
			{
				"type": "text",
				"text": output,
			},
		},
		"_meta": map[string]interface{}{
			"request_id":  requestID,
			"duration_ms": elapsed.Milliseconds(),
		},
	}
	transport.WriteResponse(req.ID, result)
}
