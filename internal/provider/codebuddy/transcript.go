package codebuddy

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/yaleh/meta-cc/internal/conversation"
)

// --- transcript decoding ----------------------------------------------------
//
// This file owns the contract-confirmed record shapes, the fail-closed JSONL
// reader, and the block/argument decoders. Turn assembly lives in builder.go;
// token-usage shapes and aggregation live in usage.go.

// record is the union of the contract-confirmed transcript record shapes.
// Only fields the provider projects are declared; everything else is ignored
// by encoding/json. Unknown record types still decode into this struct (their
// "type" is preserved) and are retained as raw Items.
type record struct {
	Type      string `json:"type"`
	ID        string `json:"id"`
	ParentID  string `json:"parentId"`
	Timestamp int64  `json:"timestamp"` // unix epoch milliseconds
	SessionID string `json:"sessionId"`
	CWD       string `json:"cwd"`

	Role       string      `json:"role"`
	Status     string      `json:"status"`
	Content    []textBlock `json:"content"`
	RawContent []textBlock `json:"rawContent"`

	CallID    string          `json:"callId"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
	Output    *outputBlock    `json:"output"`

	// Session metadata records (CODEBUDDY-003). ai-title carries the
	// generated title, summary the initial-user-message summary, and
	// session-meta an embedded title event; the title priority is
	// ai-title > summary > embedded (history model "Session metadata").
	AITitle string       `json:"aiTitle"`
	Summary string       `json:"summary"`
	Meta    *sessionMeta `json:"meta"`

	// Message is the compact usage envelope on function_call records
	// (message.usage); it is the last-resort usage fallback.
	Message *messageEnvelope `json:"message"`

	ProviderData providerData `json:"providerData"`
}

type textBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type outputBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type sessionMeta struct {
	SessionTitle []titleEvent `json:"codebuddy.ai/sessionTitle"`
}

type titleEvent struct {
	AITitle string `json:"aiTitle"`
}

// rawRecord is one non-blank transcript line with its physical line number.
type rawRecord struct {
	line int
	raw  []byte
	rec  record
}

// sessionData is everything one transcript yields: turns, the listing
// metadata derivable without a metadata DB, and non-fatal diagnostics.
type sessionData struct {
	turns      []conversation.Turn
	cwd        string
	title      string
	model      string
	createdAt  time.Time
	updatedAt  time.Time
	tokenUsage conversation.TokenUsage
	warnings   []string
}

// parseTranscript reads the JSONL transcript at path and materializes turns.
//
// Listing metadata is derived here too (CODEBUDDY-001 "Session metadata"):
// CWD is the first non-empty cwd on a content record, Title the highest
// priority non-empty ai-title/summary/embedded title, Model the first
// non-empty providerData.model, CreatedAt the first record timestamp,
// UpdatedAt the last, and TokenUsage the sum of every model step's usage
// (deduped by providerData.messageId, CODEBUDDY-003).
func parseTranscript(path string) (sessionData, error) {
	records, err := readRecords(path)
	if err != nil {
		return sessionData{}, err
	}

	b := newBuilder(path)
	for _, rr := range records {
		b.observeMetadata(rr)
		if err := b.apply(rr); err != nil {
			return sessionData{}, err
		}
		// Usage is observed after apply so a content record that opens a
		// turn (a user message) has that turn available for attribution.
		b.observeUsage(rr)
	}
	b.finish()
	return sessionData{
		turns:      b.turns,
		cwd:        b.cwd,
		title:      b.title(),
		model:      b.model,
		createdAt:  b.createdAt,
		updatedAt:  b.updatedAt,
		tokenUsage: b.tokenUsage,
		warnings:   b.warnings,
	}, nil
}

// readRecords parses every non-blank line, failing closed with the path and
// physical line number on malformed JSON, a missing type field, or a typed
// field that carries the wrong JSON kind (e.g. "timestamp": "...").
func readRecords(path string) ([]rawRecord, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("codebuddy transcript %s: %w", path, err)
	}
	defer f.Close()

	var records []rawRecord
	reader := bufio.NewReader(f)
	lineNo := 0
	for {
		raw, readErr := reader.ReadBytes('\n')
		if len(raw) > 0 {
			lineNo++
			if strings.TrimSpace(string(raw)) != "" {
				var rec record
				if err := json.Unmarshal(raw, &rec); err != nil {
					var typeErr *json.UnmarshalTypeError
					if errors.As(err, &typeErr) {
						return nil, fmt.Errorf("codebuddy transcript %s: line %d: invalid %q value: %w", path, lineNo, typeErr.Field, err)
					}
					return nil, fmt.Errorf("codebuddy transcript %s: line %d: malformed JSON record: %w", path, lineNo, err)
				}
				if strings.TrimSpace(rec.Type) == "" {
					return nil, fmt.Errorf("codebuddy transcript %s: line %d: record has no type field", path, lineNo)
				}
				records = append(records, rawRecord{line: lineNo, raw: append([]byte(nil), raw...), rec: rec})
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return nil, fmt.Errorf("codebuddy transcript %s: line %d: %w", path, lineNo+1, readErr)
		}
	}
	return records, nil
}

// decodeArguments decodes function_call.arguments, which the contract records
// as a JSON-encoded STRING (decode once). An object, a non-object JSON value,
// or an invalid/empty string fails closed rather than being coerced to an
// empty input object.
func decodeArguments(raw json.RawMessage) (json.RawMessage, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var encoded string
	if err := json.Unmarshal(raw, &encoded); err != nil {
		return nil, fmt.Errorf("must be a JSON-encoded string, got %s: %w", string(raw), err)
	}
	if strings.TrimSpace(encoded) == "" {
		return nil, fmt.Errorf("decoded arguments string is empty")
	}
	if !json.Valid([]byte(encoded)) {
		return nil, fmt.Errorf("decoded arguments string is not valid JSON")
	}
	return append(json.RawMessage(nil), encoded...), nil
}

// joinBlocks joins the text of every block of the given type. When no block
// matches the requested type the remaining text blocks are used (a future
// host rename must not erase a message), preserving loss minimization.
func joinBlocks(blocks []textBlock, wantType string) string {
	var parts []string
	for _, block := range blocks {
		if block.Type == wantType {
			parts = append(parts, block.Text)
		}
	}
	if len(parts) == 0 {
		for _, block := range blocks {
			if block.Text != "" {
				parts = append(parts, block.Text)
			}
		}
	}
	return strings.Join(parts, "\n")
}

// itemStatus maps the observed function_call_result status values. Only
// "completed" is affirmative; "incomplete" is a truncation signal with no
// canonical ItemStatus, so it stays unspecified rather than being invented as
// failed.
func itemStatus(status string) conversation.ItemStatus {
	switch status {
	case "completed":
		return conversation.StatusCompleted
	case "failed", "error":
		return conversation.StatusFailed
	case "in_progress", "running":
		return conversation.StatusInProgress
	default:
		return conversation.StatusUnspecified
	}
}
