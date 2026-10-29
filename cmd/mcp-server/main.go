// Command mcp-server exposes meta-cc's session-history analysis to MCP clients
// over stdio. This file is wiring only: configuration, logging, tracing,
// resource monitoring and signal handling are set up here, then the JSON-RPC
// read loop in internal/mcp/transport hands decoded requests to the dispatcher
// in internal/mcp/dispatch, which routes them to the tool executor.
package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yaleh/meta-cc/internal/config"
	"github.com/yaleh/meta-cc/internal/mcp/dispatch"
	"github.com/yaleh/meta-cc/internal/mcp/metrics"
	"github.com/yaleh/meta-cc/internal/mcp/transport"
	"github.com/yaleh/meta-cc/internal/version"
)

func main() {
	// Load configuration with fail-fast validation
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration error", "error", err)
		os.Exit(1)
	}

	// Initialize structured logging with configuration
	InitLogger(cfg)

	slog.Info("MCP server starting",
		"server_name", version.ServerName,
		"version", version.Version,
		"commit", version.Commit,
		"build_time", version.BuildTime,
	)

	// Initialize distributed tracing
	tracingCleanup, err := InitTracing()
	if err != nil {
		slog.Error("failed to initialize tracing",
			"error", err.Error(),
			"error_type", classifyError(err),
		)
		// Continue without tracing (non-fatal)
	} else {
		defer tracingCleanup()
	}

	// Start resource monitoring (USE metrics)
	metrics.StartResourceMonitoring(10 * time.Second)

	// Setup cleanup on exit
	defer func() {
		slog.Info("MCP server shutting down")
		if err := CleanupSessionCache(); err != nil {
			slog.Error("failed to cleanup session cache",
				"error", err.Error(),
				"error_type", classifyError(err),
			)
		}
	}()

	// Handle interrupt signals gracefully
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		// Cleanup will be called by defer
		os.Exit(0)
	}()

	slog.Info("MCP server ready", "status", "listening")

	dispatcher := dispatch.New(NewToolExecutor(), cfg)
	if err := transport.ServeRequests(os.Stdin, transport.MaxRequestLineBytes, dispatcher.HandleRequest); err != nil {
		slog.Error("scanner error",
			"error", err.Error(),
			"error_type", "io_error",
		)
		transport.WriteError(nil, -32603, "Input error: "+err.Error())
	}
}
