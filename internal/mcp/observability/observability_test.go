package observability_test

import (
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/yaleh/meta-cc/internal/config"
	"github.com/yaleh/meta-cc/internal/mcp/observability"
)

// TestInitTracing tests the InitTracing function
func TestInitTracing(t *testing.T) {
	cleanup, err := observability.InitTracing()
	if err != nil {
		t.Fatalf("InitTracing failed: %v", err)
	}
	defer cleanup()
}

// TestInitLoggerWritesToStderr pins the stdio contract: stdout carries JSON-RPC
// only. A strict MCP client (Google Antigravity was observed to do this) drops
// the server on the first non-JSON stdout line, so diagnostics must go to
// stderr.
func TestInitLoggerWritesToStderr(t *testing.T) {
	previousLogger := slog.Default()
	defer slog.SetDefault(previousLogger)

	oldStdout, oldStderr := os.Stdout, os.Stderr
	defer func() {
		os.Stdout, os.Stderr = oldStdout, oldStderr
	}()

	outRead, outWrite, err := os.Pipe()
	if err != nil {
		t.Fatalf("stdout pipe: %v", err)
	}
	errRead, errWrite, err := os.Pipe()
	if err != nil {
		t.Fatalf("stderr pipe: %v", err)
	}
	os.Stdout, os.Stderr = outWrite, errWrite

	observability.InitLogger(&config.Config{Log: config.LogConfig{Level: slog.LevelInfo, Enabled: true}})
	slog.Info("observability-test-marker")

	if err := outWrite.Close(); err != nil {
		t.Fatalf("close stdout write end: %v", err)
	}
	if err := errWrite.Close(); err != nil {
		t.Fatalf("close stderr write end: %v", err)
	}
	stdoutBytes, err := io.ReadAll(outRead)
	if err != nil {
		t.Fatalf("read stdout: %v", err)
	}
	stderrBytes, err := io.ReadAll(errRead)
	if err != nil {
		t.Fatalf("read stderr: %v", err)
	}

	if strings.Contains(string(stdoutBytes), "observability-test-marker") {
		t.Fatalf("log line leaked to stdout (JSON-RPC channel): %s", stdoutBytes)
	}
	if !strings.Contains(string(stderrBytes), "observability-test-marker") {
		t.Fatalf("log line missing from stderr: %s", stderrBytes)
	}
}
