package rollout

import (
	"encoding/json"

	"github.com/yaleh/meta-cc/internal/conversation"
)

// applyNew routes one dot-schema rollout line to its per-event-type handler.
func (b *turnBuilder) applyNew(line []byte) {
	var event rolloutEvent
	if err := json.Unmarshal(line, &event); err != nil {
		return
	}
	switch event.Type {
	case "thread.started":
		// Thread metadata carries no turn content.
	case "turn.started":
		b.applyNewTurnStarted(event)
	case "item.message":
		b.applyNewItemMessage(event)
	case "item.tool_call":
		b.applyNewToolCall(event)
	case "item.tool_result":
		b.applyNewToolResult(event)
	case "turn.completed":
		if b.current != nil {
			b.current.Status = conversation.TurnStatusCompleted
		}
		b.flush()
	case "turn.failed", "error":
		b.appendUnknown(line)
		b.current.Status = conversation.TurnStatusFailed
	default:
		b.appendUnknown(line)
	}
}

func (b *turnBuilder) applyNewTurnStarted(event rolloutEvent) {
	var payload struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(event.Payload, &payload)
	b.flush()
	b.ensureTurn(payload.ID, event.Timestamp)
}

// applyNewItemMessage appends directly (no dedup upgrade needed). Unlike the
// legacy schema's dual event_msg/response_item channels, the dot schema
// reports each message exactly once; messages are still appended rather than
// overwritten, so multiple commentary/final messages in one turn are all
// preserved in order instead of only the last one surviving.
func (b *turnBuilder) applyNewItemMessage(event rolloutEvent) {
	var payload struct {
		Role    string `json:"role"`
		Content string `json:"content"`
		Channel string `json:"channel"`
	}
	_ = json.Unmarshal(event.Payload, &payload)
	b.ensureTurn("", event.Timestamp)
	switch payload.Role {
	case "user":
		b.appendTextItem(conversation.ItemKindUserMessage, "user", payload.Channel, "item.message", payload.Content, event.Timestamp)
	case "assistant":
		b.appendTextItem(conversation.ItemKindAgentMessage, "assistant", payload.Channel, "item.message", payload.Content, event.Timestamp)
	}
}

func (b *turnBuilder) applyNewToolCall(event rolloutEvent) {
	var payload struct {
		ID    string          `json:"id"`
		Name  string          `json:"name"`
		Input json.RawMessage `json:"input"`
	}
	_ = json.Unmarshal(event.Payload, &payload)
	b.ensureTurn("", event.Timestamp)
	b.appendToolCallItem(payload.ID, payload.Name, payload.Input, event.Timestamp)
}

// applyNewToolResult guards like the item.message/item.tool_call siblings
// (DIR-061): an item.tool_result can be the first record of a head-truncated
// rollout or arrive after turn.completed (which flushes, setting b.current =
// nil); without the guard appendToolResultItem nil-derefs instead of
// degrading gracefully.
func (b *turnBuilder) applyNewToolResult(event rolloutEvent) {
	var payload struct {
		ID      string `json:"id"`
		Output  string `json:"output"`
		IsError bool   `json:"is_error"`
	}
	_ = json.Unmarshal(event.Payload, &payload)
	b.ensureTurn("", event.Timestamp)
	b.appendToolResultItem(payload.ID, payload.Output, payload.IsError, event.Timestamp)
}
