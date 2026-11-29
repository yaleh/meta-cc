package rollout

import (
	"encoding/json"

	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/provider/codex/store"
	"github.com/yaleh/meta-cc/internal/types"
)

// applyLegacy routes one legacy-schema rollout line to its per-event-type
// handler. Unrecognized event families are preserved losslessly.
func (b *turnBuilder) applyLegacy(line []byte) {
	var event rolloutEvent
	if err := json.Unmarshal(line, &event); err != nil {
		return
	}
	switch event.Type {
	case "session_meta":
		// Session metadata carries no turn content.
	case "turn_context":
		b.applyLegacyTurnContext(event)
	case "event_msg":
		b.applyLegacyEventMsg(line, event)
	case "response_item":
		b.applyLegacyResponseItem(line, event)
	case "compacted":
		b.applyLegacyCompacted(event)
	case "world_state":
		b.applyLegacyWorldState(event)
	case "turn_aborted":
		b.applyLegacyTurnAborted(event)
	case "session_end":
		b.applyLegacySessionEnd(event)
	default:
		b.appendUnknown(line)
	}
}

func (b *turnBuilder) applyLegacyTurnContext(event rolloutEvent) {
	var payload struct {
		TurnID string `json:"turn_id"`
	}
	_ = json.Unmarshal(event.Payload, &payload)
	if b.current != nil && payload.TurnID != "" && b.current.ID != payload.TurnID {
		b.flush()
	}
	b.ensureTurn(payload.TurnID, event.Timestamp)
}

func (b *turnBuilder) applyLegacyEventMsg(line []byte, event rolloutEvent) {
	var payload struct {
		Type    string `json:"type"`
		Message string `json:"message"`
		TurnID  string `json:"turn_id"`
		Summary string `json:"summary"`
		Info    struct {
			LastTokenUsage  codexTokenUsage `json:"last_token_usage"`
			TotalTokenUsage codexTokenUsage `json:"total_token_usage"`
		} `json:"info"`
	}
	_ = json.Unmarshal(event.Payload, &payload)
	if payload.Type == "task_started" {
		b.flush()
		b.ensureTurn(payload.TurnID, event.Timestamp)
		return
	}
	b.ensureTurn(payload.TurnID, event.Timestamp)
	switch payload.Type {
	case "user_message":
		b.addEventMsgText(conversation.ItemKindUserMessage, "user", payload.Message, event.Timestamp)
	case "agent_message":
		b.addEventMsgText(conversation.ItemKindAgentMessage, "assistant", payload.Message, event.Timestamp)
	case "token_count":
		b.applyTokenUsage(event.Timestamp, payload.Info.LastTokenUsage, payload.Info.TotalTokenUsage)
	case "context_compacted":
		// DIR-032: typed compaction boundary rather than raw passthrough
		// (see CompactionBoundary's doc comment) — the summary is boundary
		// metadata, never folded into UserText/AssistantText.
		b.appendCompactionItem("", payload.Summary, event.Timestamp)
	case "thread_settings_applied":
		b.applyLegacySettingsApplied(event)
	default:
		b.appendUnknown(line)
	}
}

// applyLegacySettingsApplied retains only the applied setting keys (sorted
// and capped); values are never embedded because they may carry credentials
// or unbounded configuration (DIR-072, see conversation.SettingsApplied).
func (b *turnBuilder) applyLegacySettingsApplied(event rolloutEvent) {
	var payload struct {
		Settings map[string]json.RawMessage `json:"settings"`
	}
	_ = json.Unmarshal(event.Payload, &payload)
	b.appendSettingsAppliedItem(payload.Settings, event.Timestamp)
}

// legacyResponseItem is the response_item payload envelope. Its fields are
// a superset of the message/call/result variants, so one decode serves all
// sub-types.
type legacyResponseItem struct {
	Type      string          `json:"type"`
	Name      string          `json:"name"`
	Arguments string          `json:"arguments"`
	Input     json.RawMessage `json:"input"`
	CallID    string          `json:"call_id"`
	ID        string          `json:"id"`
	Output    string          `json:"output"`
	Status    string          `json:"status"`
	IsError   bool            `json:"is_error"`
	Error     string          `json:"error"`
	Role      string          `json:"role"`
	Channel   string          `json:"channel"`
	Content   json.RawMessage `json:"content"`
	Info      struct {
		LastTokenUsage  codexTokenUsage `json:"last_token_usage"`
		TotalTokenUsage codexTokenUsage `json:"total_token_usage"`
	} `json:"info"`
}

func (b *turnBuilder) applyLegacyResponseItem(line []byte, event rolloutEvent) {
	var envelope legacyResponseItem
	_ = json.Unmarshal(event.Payload, &envelope)
	b.ensureTurn("", event.Timestamp)
	switch envelope.Type {
	case "function_call", "custom_tool_call":
		b.applyResponseItemToolCall(envelope, event.Timestamp)
	case "function_call_output", "custom_tool_call_output":
		callID, output, isError := envelope.toolOutput()
		b.appendToolResultItem(callID, output, isError, event.Timestamp)
	case "tool_search_call":
		// DIR-072: typed search-tool call, deliberately a distinct kind
		// from function/custom tool calls so searches never pollute the
		// legacy ToolCalls projection or tool stats. Correlates with its
		// tool_search_output via ToolCallID.
		b.appendToolSearchCallItem(store.FirstNonEmpty(envelope.CallID, envelope.ID), envelope.Name, json.RawMessage(envelope.Arguments), event.Timestamp)
	case "tool_search_output":
		// DIR-072: typed search-tool result linked to its call via
		// ToolCallID, retaining status/error information (error text
		// surfaces as Output when no regular output is present).
		callID, output, isError := envelope.toolOutput()
		b.appendToolSearchOutputItem(callID, output, isError, searchOutputStatus(envelope.Status, isError), event.Timestamp)
	case "message":
		b.applyResponseItemMessage(line, envelope, event.Timestamp)
	case "reasoning":
		b.current.Items = append(b.current.Items, conversation.NewRawItem(conversation.ItemKindReasoning, parseTimestamp(event.Timestamp), line))
	case "token_count":
		b.applyTokenUsage(event.Timestamp, envelope.Info.LastTokenUsage, envelope.Info.TotalTokenUsage)
	default:
		b.appendUnknown(line)
	}
}

func (b *turnBuilder) applyResponseItemToolCall(envelope legacyResponseItem, timestamp string) {
	callID := store.FirstNonEmpty(envelope.CallID, envelope.ID)
	input := json.RawMessage(envelope.Arguments)
	if envelope.Type == "custom_tool_call" {
		input = encodeCustomToolInput(envelope.Input)
	}
	b.appendToolCallItem(callID, envelope.Name, input, timestamp)
}

// toolOutput normalizes the two output-bearing response_item variants:
// either an explicit error flag/status/error string marks failure, and the
// error text stands in for absent output.
func (e legacyResponseItem) toolOutput() (callID, output string, isError bool) {
	isError = e.IsError || types.IsErrorStatus(e.Status) || e.Error != ""
	output = e.Output
	if output == "" {
		output = e.Error
	}
	return store.FirstNonEmpty(e.CallID, e.ID), output, isError
}

func (b *turnBuilder) applyResponseItemMessage(line []byte, envelope legacyResponseItem, timestamp string) {
	text := extractResponseItemText(envelope.Content)
	switch envelope.Role {
	case "user":
		b.addResponseItemText(conversation.ItemKindUserMessage, "user", envelope.Channel, text, timestamp)
	case "assistant":
		b.addResponseItemText(conversation.ItemKindAgentMessage, "assistant", envelope.Channel, text, timestamp)
	case "developer", "system":
		// System/developer instructions are not conversation turns.
	default:
		b.appendUnknown(line)
	}
}

// applyLegacyCompacted handles the top-level "compacted" event family,
// distinct from the event_msg "context_compacted" notification — Codex 0.145
// rollouts emit both for the same logical boundary, so each becomes its own
// typed compaction Item rather than being merged (DIR-032).
func (b *turnBuilder) applyLegacyCompacted(event rolloutEvent) {
	var payload struct {
		TurnID string `json:"turn_id"`
		Reason string `json:"reason"`
	}
	_ = json.Unmarshal(event.Payload, &payload)
	b.ensureTurn("", event.Timestamp)
	b.appendCompactionItem(payload.Reason, "", event.Timestamp)
}

// applyLegacyWorldState retains only known short scalar fields (each capped
// by conversation.NewWorldState); anything larger or unrecognized in the
// payload is omitted and remains available only through explicit raw access
// to the source rollout (DIR-072).
func (b *turnBuilder) applyLegacyWorldState(event rolloutEvent) {
	var payload struct {
		CWD            string `json:"cwd"`
		ApprovalPolicy string `json:"approval_policy"`
		SandboxPolicy  string `json:"sandbox_policy"`
	}
	_ = json.Unmarshal(event.Payload, &payload)
	b.ensureTurn("", event.Timestamp)
	b.current.Items = append(b.current.Items, conversation.Item{
		Kind:       conversation.ItemKindWorldState,
		WorldState: conversation.NewWorldState(payload.CWD, payload.ApprovalPolicy, payload.SandboxPolicy),
		Timestamp:  parseTimestamp(event.Timestamp),
		Source:     "world_state",
	})
}

// applyLegacyTurnAborted records a typed turn lifecycle status rather than
// raw passthrough (DIR-032, see docs/reference/codex-history-model.md).
func (b *turnBuilder) applyLegacyTurnAborted(event rolloutEvent) {
	var payload struct {
		TurnID string `json:"turn_id"`
	}
	_ = json.Unmarshal(event.Payload, &payload)
	b.ensureTurn(payload.TurnID, event.Timestamp)
	b.current.Status = conversation.TurnStatusAborted
}

// applyLegacySessionEnd records a typed session-lifecycle item (DIR-032).
func (b *turnBuilder) applyLegacySessionEnd(event rolloutEvent) {
	var payload struct {
		Reason string `json:"reason"`
	}
	_ = json.Unmarshal(event.Payload, &payload)
	b.ensureTurn("", event.Timestamp)
	b.current.Items = append(b.current.Items, conversation.Item{
		Kind:      conversation.ItemKindSessionEnd,
		Text:      payload.Reason,
		Timestamp: parseTimestamp(event.Timestamp),
		Source:    "session_end",
	})
}
