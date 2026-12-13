package agy

// Transcript parsing: the contract-confirmed JSONL record shape, the strict
// line-by-line reader, and the step-stream → turn builder (tool-call/result
// pairing, status merge, argument normalization).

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

// transcriptRecord is the contract-documented transcript line. Only the
// fields listed in tests/fixtures/agy/README.md are consumed; anything else
// on the line is not guessed at.
//
// Model and the three token counters are reported on PLANNER_RESPONSE steps
// (docs/reference/agy-history-model.md "Model and token usage"). They are
// plain ints so a non-numeric value fails json.Unmarshal and is reported by
// readTranscriptLines as a line-numbered diagnostic instead of being coerced
// to zero; an absent field stays its zero value, which is the documented
// "source did not report it" reading.
type transcriptRecord struct {
	StepIndex       int              `json:"step_index"`
	Source          string           `json:"source"`
	Type            string           `json:"type"`
	Status          string           `json:"status"`
	CreatedAt       string           `json:"created_at"`
	Content         string           `json:"content"`
	Thinking        string           `json:"thinking"`
	ToolCalls       []transcriptCall `json:"tool_calls"`
	Error           string           `json:"error"`
	TruncatedFields []string         `json:"truncated_fields"`

	Model           string `json:"model"`
	InputTokens     int    `json:"input_tokens"`
	CacheReadTokens int    `json:"cache_read_tokens"`
	OutputTokens    int    `json:"output_tokens"`
}

// tokenUsage projects the record's token counters onto the canonical model.
// cache_read_tokens maps to CacheTokens (cached input reads), per the
// TokenUsage field semantics in internal/conversation/types.go.
func (r transcriptRecord) tokenUsage() conversation.TokenUsage {
	return conversation.TokenUsage{
		InputTokens:  r.InputTokens,
		OutputTokens: r.OutputTokens,
		CacheTokens:  r.CacheReadTokens,
	}
}

type transcriptCall struct {
	Name string          `json:"name"`
	Args json.RawMessage `json:"args"`
}

type transcriptLine struct {
	lineNo int
	raw    []byte
	record transcriptRecord
}

// parseTranscript converts the contract-confirmed transcript JSONL into the
// canonical conversation model.
//
// compactPath is the primary transcript; when a record declares
// truncated_fields, the same step is re-read from fullPath
// (transcript_full.jsonl) per the contract's consumption rule. A malformed
// JSON line, a record with no type, or a missing full-transcript replacement
// is a hard, line-numbered error: a damaged transcript must never be silently
// projected into a partial conversation.
func parseTranscript(compactPath, fullPath string) ([]conversation.Turn, error) {
	lines, err := readTranscriptLines(compactPath)
	if err != nil {
		return nil, err
	}

	var truncated []int
	for i, line := range lines {
		if len(line.record.TruncatedFields) > 0 {
			truncated = append(truncated, i)
		}
	}
	if len(truncated) > 0 {
		if fullPath == "" {
			return nil, fmt.Errorf("agy transcript %s: %d record(s) declare truncated_fields but no transcript_full.jsonl is available",
				compactPath, len(truncated))
		}
		full, err := readTranscriptLines(fullPath)
		if err != nil {
			return nil, err
		}
		byStep := make(map[int]transcriptLine, len(full))
		for _, line := range full {
			byStep[line.record.StepIndex] = line
		}
		for _, index := range truncated {
			replacement, ok := byStep[lines[index].record.StepIndex]
			if !ok {
				return nil, fmt.Errorf("agy transcript %s: line %d (step %d) declares truncated_fields but %s has no record for that step",
					compactPath, lines[index].lineNo, lines[index].record.StepIndex, fullPath)
			}
			lines[index] = replacement
		}
	}

	return buildTurns(lines), nil
}

func readTranscriptLines(path string) ([]transcriptLine, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("agy transcript %s: %w", path, err)
	}
	defer f.Close()

	var lines []transcriptLine
	reader := bufio.NewReader(f)
	lineNo := 0
	for {
		raw, readErr := reader.ReadBytes('\n')
		if len(raw) > 0 {
			lineNo++
			trimmed := strings.TrimSpace(string(raw))
			if trimmed != "" {
				var record transcriptRecord
				if err := json.Unmarshal(raw, &record); err != nil {
					// A well-formed JSON line whose typed field carries the
					// wrong kind of value (e.g. "input_tokens": "15200") is
					// still a damaged transcript: fail closed with the field
					// and line number rather than coercing it to zero.
					var typeErr *json.UnmarshalTypeError
					if errors.As(err, &typeErr) {
						return nil, fmt.Errorf("agy transcript %s: line %d: invalid %q value: %w", path, lineNo, typeErr.Field, err)
					}
					return nil, fmt.Errorf("agy transcript %s: line %d: malformed JSON record: %w", path, lineNo, err)
				}
				if strings.TrimSpace(record.Type) == "" {
					return nil, fmt.Errorf("agy transcript %s: line %d: record has no type field", path, lineNo)
				}
				lines = append(lines, transcriptLine{lineNo: lineNo, raw: append([]byte(nil), raw...), record: record})
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return nil, fmt.Errorf("agy transcript %s: line %d: %w", path, lineNo+1, readErr)
		}
	}
	return lines, nil
}

// buildTurns groups the flat step stream into canonical Turns: a USER_INPUT
// starts a turn; planner/system/generic/error steps attach to it (or start a
// turn themselves when the transcript begins mid-stream). Tool calls from a
// PLANNER_RESPONSE are paired with the following GENERIC result rows.
func buildTurns(lines []transcriptLine) []conversation.Turn {
	var turns []conversation.Turn
	var current *conversation.Turn

	flush := func() {
		if current != nil {
			turns = append(turns, *current)
			current = nil
		}
	}
	open := func(step int, ts time.Time) *conversation.Turn {
		current = &conversation.Turn{
			ID:        fmt.Sprintf("agy-step-%d", step),
			Timestamp: ts,
			Items:     []conversation.Item{},
		}
		return current
	}

	for _, line := range lines {
		record := line.record
		ts := parseAgyTime(record.CreatedAt)

		switch record.Type {
		case "USER_INPUT":
			flush()
			turn := open(record.StepIndex, ts)
			turn.UserText = record.Content
			turn.Items = append(turn.Items, conversation.Item{
				Kind:      conversation.ItemKindUserMessage,
				Role:      "user",
				Text:      record.Content,
				Timestamp: ts,
				Source:    "agy:transcript",
			})

		case "PLANNER_RESPONSE":
			if current == nil {
				open(record.StepIndex, ts)
			}
			// A turn can hold several model steps (e.g. a tool call followed
			// by a final answer), so the turn's usage is the sum of every
			// PLANNER_RESPONSE that lands in it — matching TokenUsage's
			// documented "accumulated across the turn's model calls" meaning.
			// A step that reports no counters contributes nothing, so a
			// missing field is a zero value, never an error.
			if usage := record.tokenUsage(); usage.HasAny() {
				current.TokenUsage.InputTokens += usage.InputTokens
				current.TokenUsage.OutputTokens += usage.OutputTokens
				current.TokenUsage.CacheTokens += usage.CacheTokens
			}
			if record.Thinking != "" {
				current.Items = append(current.Items, conversation.Item{
					Kind:      conversation.ItemKindReasoning,
					Text:      record.Thinking,
					Timestamp: ts,
					Source:    "agy:transcript",
				})
			}
			if record.Content != "" {
				current.AssistantText += record.Content
				current.Items = append(current.Items, conversation.Item{
					Kind:      conversation.ItemKindAgentMessage,
					Role:      "assistant",
					Text:      record.Content,
					Timestamp: ts,
					Source:    "agy:transcript",
				})
			}
			for i, call := range record.ToolCalls {
				id := fmt.Sprintf("agy-step-%d-call-%d", record.StepIndex, i)
				input := normalizeToolArgs(call.Args)
				current.ToolCalls = append(current.ToolCalls, conversation.ToolCall{
					ID:        id,
					Name:      call.Name,
					Input:     input,
					Timestamp: ts,
				})
				current.Items = append(current.Items, conversation.Item{
					Kind:       conversation.ItemKindToolCall,
					Role:       "assistant",
					ID:         id,
					ToolCallID: id,
					ToolName:   call.Name,
					Input:      input,
					Timestamp:  ts,
					Source:     "agy:transcript",
				})
			}

		case "SYSTEM_MESSAGE":
			if current == nil {
				open(record.StepIndex, ts)
			}
			current.Items = append(current.Items, conversation.Item{
				Kind:      conversation.ItemKindAgentMessage,
				Role:      "system",
				Phase:     conversation.PhaseCommentary,
				Text:      record.Content,
				Timestamp: ts,
				Source:    "agy:transcript",
			})

		case "GENERIC":
			if current == nil {
				open(record.StepIndex, ts)
			}
			attachToolResult(current, record.Content, record.Status, ts)

		case "ERROR_MESSAGE":
			if current == nil {
				open(record.StepIndex, ts)
			}
			current.Status = conversation.TurnStatusFailed
			text := record.Error
			if text == "" {
				text = record.Content
			}
			current.Items = append(current.Items, conversation.Item{
				Kind:      conversation.ItemKindAgentMessage,
				Role:      "system",
				Text:      text,
				IsError:   true,
				Timestamp: ts,
				Source:    "agy:transcript",
			})
			markPendingCallFailed(current, text)

		default:
			// Not a shape this provider was verified against: preserve the
			// original line as an unknown item rather than dropping or
			// reinterpreting it.
			if current == nil {
				open(record.StepIndex, ts)
			}
			current.Items = append(current.Items, conversation.NewRawItem(conversation.ItemKindUnknown, ts, line.raw))
		}

		mergeStatus(current, record)
	}

	flush()
	return turns
}

func attachToolResult(turn *conversation.Turn, output, status string, ts time.Time) {
	isError := status == "ERROR"
	call := lastPendingCall(turn)
	if call == nil {
		turn.Items = append(turn.Items, conversation.Item{
			Kind:      conversation.ItemKindToolResult,
			Output:    output,
			IsError:   isError,
			Timestamp: ts,
			Source:    "agy:transcript",
		})
		return
	}
	call.Output = output
	call.IsError = isError
	turn.Items = append(turn.Items, conversation.Item{
		Kind:       conversation.ItemKindToolResult,
		ID:         call.ID,
		ToolCallID: call.ID,
		ToolName:   call.Name,
		Output:     output,
		IsError:    isError,
		Timestamp:  ts,
		Source:     "agy:transcript",
	})
}

func lastPendingCall(turn *conversation.Turn) *conversation.ToolCall {
	for i := len(turn.ToolCalls) - 1; i >= 0; i-- {
		if turn.ToolCalls[i].Output == "" && !turn.ToolCalls[i].IsError {
			return &turn.ToolCalls[i]
		}
	}
	return nil
}

func markPendingCallFailed(turn *conversation.Turn, message string) {
	call := lastPendingCall(turn)
	if call == nil {
		return
	}
	call.Output = message
	call.IsError = true
}

func mergeStatus(turn *conversation.Turn, record transcriptRecord) {
	if turn == nil {
		return
	}
	switch record.Status {
	case "ERROR":
		turn.Status = conversation.TurnStatusFailed
	case "RUNNING":
		if turn.Status != conversation.TurnStatusFailed {
			turn.Status = conversation.TurnStatusInProgress
		}
	case "DONE":
		if turn.Status != conversation.TurnStatusFailed {
			turn.Status = conversation.TurnStatusCompleted
		}
	}
}

// normalizeToolArgs keeps tool arguments JSON-shaped for the canonical
// ToolCall.Input field. The contract notes that string argument values may be
// JSON-quoted, so a quoted JSON object is unwrapped; any other string is
// preserved as a JSON string value rather than dropped.
func normalizeToolArgs(args json.RawMessage) json.RawMessage {
	trimmed := strings.TrimSpace(string(args))
	if trimmed == "" {
		return nil
	}
	var asString string
	if err := json.Unmarshal(args, &asString); err == nil {
		inner := strings.TrimSpace(asString)
		if inner != "" && json.Valid([]byte(inner)) {
			return json.RawMessage(inner)
		}
		encoded, err := json.Marshal(asString)
		if err == nil {
			return json.RawMessage(encoded)
		}
	}
	return append(json.RawMessage(nil), args...)
}
