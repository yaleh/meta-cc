package rollout

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/yaleh/meta-cc/internal/conversation"
)

// Item-stream construction and the legacy-field compatibility projection.
//
// Codex rollouts report user/assistant text through two independent
// channels for the same turn: the legacy "event_msg" notification stream
// (e.g. agent_message / user_message) and the "response_item" transcript
// stream (message records with role user/assistant). Live Codex CLI 0.145
// rollouts record the same logical utterance through BOTH channels, so
// naively appending every occurrence doubles every message.
//
// Precedence rule (see docs/reference/jsonl-schema.md "Duplicate
// Assistant/User Text"): response_item is the richer, canonical
// representation and wins whenever both channels report a segment at the
// same position within the turn; event_msg is used only as a fallback for
// positions response_item never reported (legacy/event-only sessions).
// Observed Codex rollouts always emit the event_msg copy of a segment
// immediately before its response_item counterpart, so this is implemented
// as an in-place upgrade: an event_msg text is appended to the turn's Item
// stream as a placeholder, and the next response_item text for that role
// overwrites the oldest not-yet-upgraded placeholder in place (FIFO)
// instead of appending a duplicate. This keeps the Item stream itself
// already deduped, in true encounter order (interleaved with tool calls
// and everything else), so the legacy UserText/AssistantText/ToolCalls
// fields can be derived from Items by projection rather than by a second,
// independent parse. Matching is positional per role, never content-based,
// so two legitimately repeated messages (the same text sent again in a
// later turn, or two distinct segments in the same turn that happen to
// share text) are both preserved rather than collapsed.
type turnBuilder struct {
	current                  *conversation.Turn
	turns                    []conversation.Turn
	unknown                  []json.RawMessage
	totalTokenUsage          conversation.TokenUsage
	pendingUserEventMsg      []int
	pendingAssistantEventMsg []int

	// truncated is set once, immediately before the final flush() call that
	// follows ParseFile's maxLines-triggered break, so that final (possibly
	// partial) turn is marked HistoryCompletenessTruncated instead of Full —
	// a caller reading the returned turns then knows "content after this
	// point is missing", not merely absent from this particular query
	// (DIR-032).
	truncated bool
}

func newTurnBuilder() *turnBuilder {
	return &turnBuilder{}
}

// addEventMsgText appends a new message Item sourced from the event_msg
// channel and remembers its position as an upgrade candidate for a later
// response_item segment at the same (turn, role) position.
func (b *turnBuilder) addEventMsgText(kind conversation.ItemKind, role, text, timestamp string) {
	idx := b.appendTextItem(kind, role, "", "event_msg", text, timestamp)
	if kind == conversation.ItemKindUserMessage {
		b.pendingUserEventMsg = append(b.pendingUserEventMsg, idx)
	} else {
		b.pendingAssistantEventMsg = append(b.pendingAssistantEventMsg, idx)
	}
}

// addResponseItemText reconciles a response_item text segment: it upgrades
// the oldest pending event_msg placeholder for the same role in place, or
// (when there is no pending placeholder — a response_item-only rollout, or
// more response_item segments than event_msg ones) appends a new Item.
func (b *turnBuilder) addResponseItemText(kind conversation.ItemKind, role, phase, text, timestamp string) {
	pending := &b.pendingAssistantEventMsg
	if kind == conversation.ItemKindUserMessage {
		pending = &b.pendingUserEventMsg
	}
	if len(*pending) > 0 {
		idx := (*pending)[0]
		*pending = (*pending)[1:]
		b.current.Items[idx].Text = text
		b.current.Items[idx].Source = "response_item"
		b.current.Items[idx].Phase = agentPhase(phase)
		return
	}
	b.appendTextItem(kind, role, phase, "response_item", text, timestamp)
}

// The append*Item helpers each begin with a defensive ensureTurn (DIR-061):
// every dispatch case already ensures a turn before appending, but the guard
// here means no future event case can reintroduce a nil-deref panic by
// omitting it. ensureTurn is a no-op when b.current is already set, so
// existing behavior is unchanged.
func (b *turnBuilder) appendTextItem(kind conversation.ItemKind, role, phase, source, text, timestamp string) int {
	b.ensureTurn("", timestamp)
	ts, _ := time.Parse(time.RFC3339, timestamp)
	b.current.Items = append(b.current.Items, conversation.Item{
		Kind:      kind,
		Role:      role,
		Phase:     agentPhase(phase),
		Text:      text,
		Timestamp: ts.UTC(),
		Source:    source,
	})
	return len(b.current.Items) - 1
}

// projectLegacyFields derives the backward-compatible
// UserText/AssistantText/ToolCalls fields from the turn's Items, rather
// than re-parsing the rollout. Message items are joined per role in
// encounter order (matching the historical dedupSegments.merge() join
// behavior); tool call/result items are paired by ToolCallID.
func (b *turnBuilder) projectLegacyFields() {
	var userParts, assistantParts []string
	var calls []conversation.ToolCall
	callIndex := make(map[string]int)
	for _, item := range b.current.Items {
		switch item.Kind {
		case conversation.ItemKindUserMessage:
			userParts = append(userParts, item.Text)
		case conversation.ItemKindAgentMessage:
			assistantParts = append(assistantParts, item.Text)
		case conversation.ItemKindToolCall:
			callIndex[item.ToolCallID] = len(calls)
			calls = append(calls, conversation.ToolCall{
				ID:        item.ToolCallID,
				Name:      item.ToolName,
				Input:     item.Input,
				Timestamp: item.Timestamp,
			})
		case conversation.ItemKindToolResult:
			if idx, ok := callIndex[item.ToolCallID]; ok {
				calls[idx].Output = item.Output
				calls[idx].IsError = item.IsError
			}
		}
	}
	if len(userParts) > 0 {
		b.current.UserText = strings.Join(userParts, "\n")
	}
	if len(assistantParts) > 0 {
		b.current.AssistantText = strings.Join(assistantParts, "\n")
	}
	b.current.ToolCalls = calls
}

func (b *turnBuilder) flush() {
	if b.current != nil {
		b.projectLegacyFields()
	}
	if b.current != nil && len(b.unknown) > 0 {
		ext, _ := json.Marshal(map[string][]json.RawMessage{
			"codex_events": b.unknown,
		})
		b.current.Extensions = ext
	}
	// DIR-050: a turn is retained whenever it carries ANY content at all —
	// not just the legacy-projected UserText/AssistantText/ToolCalls/
	// TokenUsage/Extensions fields. DIR-032 added lifecycle-only item kinds
	// (ItemKindSessionEnd, ItemKindCompaction) and a status-only signal
	// (TurnStatusAborted, set with no accompanying Item) that none of those
	// five checks can see, so a turn whose ONLY content is e.g. a bare
	// session_end or turn_aborted event was silently discarded. Checking
	// len(b.current.Items) > 0 (rather than enumerating specific item
	// kinds) also covers any future item kind added to the Items stream
	// without another handler-specific carve-out here.
	hasContent := b.current != nil && (b.current.UserText != "" || b.current.AssistantText != "" || len(b.current.ToolCalls) > 0 || b.current.TokenUsage.HasAny() || len(b.current.Extensions) > 0 || len(b.current.Items) > 0 || b.current.Status != conversation.TurnStatusUnspecified)
	if hasContent {
		if b.truncated {
			b.current.Completeness = conversation.HistoryCompletenessTruncated
		} else {
			b.current.Completeness = conversation.HistoryCompletenessFull
		}
		b.turns = append(b.turns, *b.current)
	}
	b.current = nil
	b.unknown = nil
	b.pendingUserEventMsg = nil
	b.pendingAssistantEventMsg = nil
}

func (b *turnBuilder) ensureTurn(id, timestamp string) {
	if b.current == nil {
		ts, _ := time.Parse(time.RFC3339, timestamp)
		b.current = &conversation.Turn{ID: id, Timestamp: ts.UTC()}
	}
}

// appendUnknown preserves an unrecognized event both in the legacy
// Extensions.codex_events bag (unchanged, for backward compatibility) and
// as a capped ItemKindUnknown Item in the ordered item stream, so
// unrecognized event families are round-trippable at the item level too
// without embedding unbounded raw payloads.
//
// DIR-064: the turn this event opens is stamped with the EVENT's own
// timestamp, parsed once and shared by both the Turn (via ensureTurn) and the
// Item so the two always agree. time.Now() is used only as a documented last
// resort when the event carries no parseable timestamp. Previously the turn
// was stamped with the query-time wall clock and the event time was parsed
// only for the Item; because ensureTurn is a no-op once a turn is open, every
// later event in the turn inherited that now(), and Normalize emitted it as
// the record timestamp — so historical sessions carried today's date, skewing
// since/until filtering and recency sorting.
func (b *turnBuilder) appendUnknown(line []byte) {
	var stamped struct {
		Timestamp string `json:"timestamp"`
	}
	_ = json.Unmarshal(line, &stamped)
	ts := parseTimestamp(stamped.Timestamp)

	turnTs := ts
	if turnTs.IsZero() {
		turnTs = time.Now().UTC() // last resort: event has no usable timestamp
	}
	b.ensureTurn("", turnTs.Format(time.RFC3339))
	b.unknown = append(b.unknown, append(json.RawMessage(nil), line...))

	itemTs := ts
	if itemTs.IsZero() {
		itemTs = turnTs // inherit the turn time (event time, or now() if none)
	}
	b.current.Items = append(b.current.Items, conversation.NewRawItem(conversation.ItemKindUnknown, itemTs, line))
}
