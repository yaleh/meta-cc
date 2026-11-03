package rollout

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/yaleh/meta-cc/internal/conversation"
)

// agentPhase maps a Harmony-style "channel" value ("commentary"/"final"),
// when a Codex rollout reports one, to the canonical AgentPhase. Absent or
// unrecognized values map to PhaseUnspecified rather than being guessed.
func agentPhase(channel string) conversation.AgentPhase {
	switch channel {
	case "commentary":
		return conversation.PhaseCommentary
	case "final":
		return conversation.PhaseFinal
	default:
		return conversation.PhaseUnspecified
	}
}

func (b *turnBuilder) appendToolCallItem(callID, name string, input json.RawMessage, timestamp string) {
	b.ensureTurn("", timestamp) // DIR-061 defensive guard, see appendTextItem
	ts, _ := time.Parse(time.RFC3339, timestamp)
	b.current.Items = append(b.current.Items, conversation.Item{
		ID:         callID,
		Kind:       conversation.ItemKindToolCall,
		ToolCallID: callID,
		ToolName:   name,
		Input:      input,
		Timestamp:  ts.UTC(),
	})
}

func (b *turnBuilder) appendToolResultItem(callID, output string, isError bool, timestamp string) {
	b.ensureTurn("", timestamp) // DIR-061 defensive guard, see appendTextItem
	ts, _ := time.Parse(time.RFC3339, timestamp)
	b.current.Items = append(b.current.Items, conversation.Item{
		Kind:       conversation.ItemKindToolResult,
		ToolCallID: callID,
		Output:     output,
		IsError:    isError,
		Timestamp:  ts.UTC(),
	})
}

// appendCompactionItem appends a typed ItemKindCompaction item carrying a
// CompactionBoundary (DIR-032). reason/summary are whichever fields the
// triggering event reported (the legacy schema splits them across two
// separate event families — top-level "compacted" reports reason, event_msg
// "context_compacted" reports summary — so each call only ever sets one).
func (b *turnBuilder) appendCompactionItem(reason, summary, timestamp string) {
	b.ensureTurn("", timestamp) // DIR-061 defensive guard, see appendTextItem
	ts := parseTimestamp(timestamp)
	b.current.Items = append(b.current.Items, conversation.Item{
		Kind:      conversation.ItemKindCompaction,
		Timestamp: ts,
		Source:    "compaction_boundary",
		Compaction: &conversation.CompactionBoundary{
			Reason:  reason,
			Summary: summary,
		},
	})
}

// appendToolSearchCallItem appends a typed ItemKindToolSearchCall (DIR-072).
// It mirrors appendToolCallItem's identity convention (ID == ToolCallID so
// call and output join on one key) but emits a distinct kind: searches are
// never folded into the legacy ToolCalls projection, so tool stats and
// tool_use records only ever see shell/function tools.
func (b *turnBuilder) appendToolSearchCallItem(callID, name string, input json.RawMessage, timestamp string) {
	b.ensureTurn("", timestamp) // DIR-061 defensive guard, see appendTextItem
	ts, _ := time.Parse(time.RFC3339, timestamp)
	b.current.Items = append(b.current.Items, conversation.Item{
		ID:         callID,
		Kind:       conversation.ItemKindToolSearchCall,
		ToolCallID: callID,
		ToolName:   name,
		Input:      input,
		Timestamp:  ts.UTC(),
		Source:     "response_item",
	})
}

func (b *turnBuilder) appendToolSearchOutputItem(callID, output string, isError bool, status conversation.ItemStatus, timestamp string) {
	b.ensureTurn("", timestamp) // DIR-061 defensive guard, see appendTextItem
	ts, _ := time.Parse(time.RFC3339, timestamp)
	b.current.Items = append(b.current.Items, conversation.Item{
		Kind:       conversation.ItemKindToolSearchOutput,
		ToolCallID: callID,
		Output:     output,
		IsError:    isError,
		Status:     status,
		Timestamp:  ts.UTC(),
		Source:     "response_item",
	})
}

func (b *turnBuilder) appendSettingsAppliedItem(settings map[string]json.RawMessage, timestamp string) {
	b.ensureTurn("", timestamp) // DIR-061 defensive guard, see appendTextItem
	ts, _ := time.Parse(time.RFC3339, timestamp)
	b.current.Items = append(b.current.Items, conversation.Item{
		Kind:      conversation.ItemKindSettingsApplied,
		Settings:  conversation.NewSettingsApplied(settings),
		Timestamp: ts.UTC(),
		Source:    "event_msg",
	})
}

// searchOutputStatus retains a tool_search_output's reported status as a
// stable, filterable ItemStatus: a failure (from is_error, an error string,
// or a failure status) maps to StatusFailed, an affirmative terminal status
// to StatusCompleted, and anything unreported/unrecognized stays
// unspecified rather than guessed (DIR-027 status precedent).
func searchOutputStatus(status string, isError bool) conversation.ItemStatus {
	if isError {
		return conversation.StatusFailed
	}
	switch status {
	case "completed", "success", "ok":
		return conversation.StatusCompleted
	default:
		return conversation.StatusUnspecified
	}
}

type codexTokenUsage struct {
	InputTokens           int `json:"input_tokens"`
	CachedInputTokens     int `json:"cached_input_tokens"`
	OutputTokens          int `json:"output_tokens"`
	ReasoningOutputTokens int `json:"reasoning_output_tokens"`
}

// applyTokenUsage records one token_count event's usage against the current
// turn. Codex emits one token_count event per model API call, and a
// tool-using turn makes multiple calls in sequence — last_token_usage is
// per-call, not cumulative-within-turn (unlike total_token_usage, which is
// cumulative for the whole session). So the turn's TokenUsage accumulates
// each event's last_token_usage rather than being overwritten by it
// (DIR-065); otherwise only the final call's usage survives and every
// earlier call in the turn is silently discarded, undercounting the turn's
// real consumption and disagreeing with the (correct) cumulative total.
func (b *turnBuilder) applyTokenUsage(timestamp string, last, total codexTokenUsage) {
	b.ensureTurn("", timestamp)
	if last.InputTokens != 0 || last.OutputTokens != 0 || last.CachedInputTokens != 0 || last.ReasoningOutputTokens != 0 {
		b.current.TokenUsage.InputTokens += last.InputTokens
		b.current.TokenUsage.OutputTokens += last.OutputTokens
		b.current.TokenUsage.CacheTokens += last.CachedInputTokens
		// DIR-071: reasoning_output_tokens was previously read only as part of
		// the non-zero guard above and then discarded, so a turn's reasoning
		// cost vanished from every query. Accumulate it alongside the other
		// per-call categories so reasoning-inclusive turn totals reconcile.
		b.current.TokenUsage.ReasoningOutputTokens += last.ReasoningOutputTokens
	}
	if total.InputTokens != 0 || total.OutputTokens != 0 || total.CachedInputTokens != 0 || total.ReasoningOutputTokens != 0 {
		b.totalTokenUsage = conversation.TokenUsage{
			InputTokens:           total.InputTokens,
			OutputTokens:          total.OutputTokens,
			CacheTokens:           total.CachedInputTokens,
			ReasoningOutputTokens: total.ReasoningOutputTokens,
		}
	}
}

func parseTimestamp(timestamp string) time.Time {
	t, _ := time.Parse(time.RFC3339, timestamp)
	return t.UTC()
}

func encodeCustomToolInput(input json.RawMessage) json.RawMessage {
	if len(input) == 0 || string(input) == "null" {
		return json.RawMessage(`{}`)
	}
	var decoded interface{}
	if err := json.Unmarshal(input, &decoded); err == nil {
		if _, ok := decoded.(map[string]interface{}); ok {
			return input
		}
	}
	data, err := json.Marshal(map[string]json.RawMessage{"input": input})
	if err != nil {
		return json.RawMessage(`{}`)
	}
	return data
}

func extractResponseItemText(content json.RawMessage) string {
	var items []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if err := json.Unmarshal(content, &items); err != nil {
		return ""
	}
	var parts []string
	for _, item := range items {
		if item.Text != "" {
			parts = append(parts, item.Text)
		}
	}
	return strings.Join(parts, "\n")
}

// firstNonEmpty returns the first non-empty value, used to fall back from
// an explicit call_id to the enclosing item id.
func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
