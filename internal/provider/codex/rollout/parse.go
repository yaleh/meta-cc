// Package rollout parses Codex rollout JSONL files into conversation turns.
//
// It mirrors the appserver subpackage: the parent codex package owns session
// discovery and rollout-path resolution, while this package owns the event
// stream state machine (turnBuilder) for both the legacy schema
// (session_meta/event_msg/response_item) and the dot schema
// (thread.started/item.*/turn.completed).
package rollout

import (
	"bufio"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/parser"
)

type schemaVersion int

const (
	schemaLegacy schemaVersion = iota
	schemaNew
)

// rolloutEvent is the common envelope shared by both rollout schemas: a
// timestamp, a type discriminator, and an event-specific payload.
type rolloutEvent struct {
	Timestamp string          `json:"timestamp"`
	Type      string          `json:"type"`
	Payload   json.RawMessage `json:"payload"`
}

// ParseFile reads the rollout JSONL file at path and returns the turns it
// describes plus the session-cumulative token usage. At most maxLines lines
// are read; when the file is longer the final (partial) turn is marked
// conversation.HistoryCompletenessTruncated.
func ParseFile(path string, maxLines int) ([]conversation.Turn, conversation.TokenUsage, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, conversation.TokenUsage{}, err
	}
	defer f.Close()

	reader := bufio.NewReader(f)
	var (
		lineCount int
		version   schemaVersion
		detected  bool
		builder   = newTurnBuilder()
	)

	for {
		line, _, readErr := parser.ReadLineFiltered(reader, parser.StrategyDefault)
		if len(line) == 0 && readErr == io.EOF {
			break
		}
		if readErr != nil && readErr != io.EOF {
			return nil, conversation.TokenUsage{}, readErr
		}
		lineCount++
		if lineCount > maxLines {
			slog.Warn("codex rollout truncated", "path", path, "max_lines", maxLines)
			builder.truncated = true
			break
		}
		if !detected {
			version = detectSchemaVersion(line)
			detected = true
		}
		if version == schemaNew {
			builder.applyNew(line)
		} else {
			builder.applyLegacy(line)
		}
		if readErr == io.EOF {
			break
		}
	}
	builder.flush()
	return builder.turns, builder.totalTokenUsage, nil
}

// detectSchemaVersion classifies the first rollout line: dot-schema type
// names (e.g. "turn.started") contain a period, legacy type names do not.
func detectSchemaVersion(firstLine []byte) schemaVersion {
	var payload struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(firstLine, &payload); err == nil && strings.Contains(payload.Type, ".") {
		return schemaNew
	}
	return schemaLegacy
}
