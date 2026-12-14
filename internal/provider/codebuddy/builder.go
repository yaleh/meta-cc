package codebuddy

import (
	"fmt"
	"time"

	"github.com/yaleh/meta-cc/internal/conversation"
)

// --- turn assembly ----------------------------------------------------------
//
// The builder state machine routes already-decoded transcript records into
// turns and Items, applies the callId pairing rules, and closes out a session
// (unmatched-call warnings plus the legacy projection). Decoding lives in
// transcript.go; token accounting lives in usage.go.

// callRef locates a tool-call Item inside the turn slice. Indexes are used
// instead of pointers because appending to a turn's Items can reallocate.
type callRef struct {
	turn    int
	item    int
	name    string
	line    int
	matched bool
}

type builder struct {
	path  string
	turns []conversation.Turn
	cur   int // index into turns; -1 when no turn is open
	calls map[string]*callRef
	order []*callRef // call registration order, for deterministic warnings

	cwd       string
	createdAt time.Time
	updatedAt time.Time
	warnings  []string

	// Session metadata and token accounting (CODEBUDDY-003).
	aiTitle       string
	summaryTitle  string
	embeddedTitle string
	model         string
	tokenUsage    conversation.TokenUsage
	// steps records the providerData.messageId of every model step whose
	// usage has already been counted, so the same call's usage is never
	// summed twice (history model "Usage is shared across all records of
	// one model step").
	steps map[string]bool
}

func newBuilder(path string) *builder {
	return &builder{path: path, cur: -1, calls: make(map[string]*callRef), steps: make(map[string]bool)}
}

// title resolves the documented title priority: ai-title > summary >
// session-meta embedded title. An absent title stays empty rather than being
// invented.
func (b *builder) title() string {
	for _, candidate := range []string{b.aiTitle, b.summaryTitle, b.embeddedTitle} {
		if candidate != "" {
			return candidate
		}
	}
	return ""
}

func timestamp(ms int64) time.Time {
	if ms <= 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms).UTC()
}

func (b *builder) observeMetadata(rr rawRecord) {
	rec := rr.rec
	if b.cwd == "" && rec.CWD != "" {
		b.cwd = rec.CWD
	}
	if b.model == "" && rec.ProviderData.Model != "" {
		b.model = rec.ProviderData.Model
	}
	// Each title surface keeps its first non-empty value; title() then
	// applies the documented priority so a later summary cannot displace an
	// earlier generated title.
	if b.aiTitle == "" && rec.AITitle != "" {
		b.aiTitle = rec.AITitle
	}
	if b.summaryTitle == "" && rec.Summary != "" {
		b.summaryTitle = rec.Summary
	}
	if b.embeddedTitle == "" && rec.Meta != nil {
		for _, event := range rec.Meta.SessionTitle {
			if event.AITitle != "" {
				b.embeddedTitle = event.AITitle
				break
			}
		}
	}
	ts := timestamp(rec.Timestamp)
	if ts.IsZero() {
		return
	}
	if b.createdAt.IsZero() || ts.Before(b.createdAt) {
		b.createdAt = ts
	}
	if b.updatedAt.IsZero() || ts.After(b.updatedAt) {
		b.updatedAt = ts
	}
}

func (b *builder) ensureTurn(id string, ts time.Time) int {
	if b.cur < 0 {
		if id == "" {
			id = fmt.Sprintf("codebuddy-turn-%d", len(b.turns)+1)
		}
		b.turns = append(b.turns, conversation.Turn{ID: id, Timestamp: ts})
		b.cur = len(b.turns) - 1
	}
	return b.cur
}

func (b *builder) appendItem(item conversation.Item) int {
	turn := b.ensureTurn("", item.Timestamp)
	b.turns[turn].Items = append(b.turns[turn].Items, item)
	return len(b.turns[turn].Items) - 1
}

// apply routes one transcript record to its Item, preserving turn order.
func (b *builder) apply(rr rawRecord) error {
	rec := rr.rec
	ts := timestamp(rec.Timestamp)

	switch rec.Type {
	case "session-meta", "ai-title", "summary", "context-usage",
		"model-usage", "turn-metrics", "file-history-snapshot":
		// Envelope/metadata/derived records: not part of the turn Item
		// stream (see the history-model reference). They are consumed for
		// listing metadata by observeMetadata and never presented as a
		// message or tool event.
		return nil

	case "message":
		role := rec.Role
		if role == "user" {
			// A user message is the turn boundary (the agy parser's rule).
			b.cur = -1
			b.ensureTurn(rec.ID, ts)
			b.appendItem(conversation.Item{
				ID:        rec.ID,
				Kind:      conversation.ItemKindUserMessage,
				Role:      "user",
				Text:      joinBlocks(rec.Content, "input_text"),
				Timestamp: ts,
				Source:    "codebuddy:transcript",
			})
			return nil
		}
		kind := conversation.ItemKindAgentMessage
		if role != "assistant" {
			// A role the contract does not model is preserved raw rather
			// than mislabeled as assistant.
			b.appendItem(conversation.NewRawItem(conversation.ItemKindUnknown, ts, rr.raw))
			return nil
		}
		b.appendItem(conversation.Item{
			ID:        rec.ID,
			Kind:      kind,
			Role:      role,
			Text:      joinBlocks(rec.Content, "output_text"),
			Timestamp: ts,
			Source:    "codebuddy:transcript",
		})
		return nil

	case "reasoning":
		b.appendItem(conversation.Item{
			ID:        rec.ID,
			Kind:      conversation.ItemKindReasoning,
			Text:      joinBlocks(rec.RawContent, "reasoning_text"),
			Timestamp: ts,
			Source:    "codebuddy:reasoning",
		})
		return nil

	case "function_call":
		input, err := decodeArguments(rec.Arguments)
		if err != nil {
			return fmt.Errorf("codebuddy transcript %s: line %d: function_call arguments: %w", b.path, rr.line, err)
		}
		idx := b.appendItem(conversation.Item{
			ID:         rec.CallID,
			Kind:       conversation.ItemKindToolCall,
			ToolCallID: rec.CallID,
			ToolName:   rec.Name,
			Input:      input,
			Timestamp:  ts,
			Source:     "codebuddy:function_call",
		})
		ref := &callRef{turn: b.cur, item: idx, name: rec.Name, line: rr.line}
		if rec.CallID == "" {
			b.warnings = append(b.warnings, fmt.Sprintf("codebuddy transcript %s: line %d: function_call has no callId; it cannot be paired", b.path, rr.line))
		} else if _, dup := b.calls[rec.CallID]; dup {
			b.warnings = append(b.warnings, fmt.Sprintf("codebuddy transcript %s: line %d: duplicate callId %q; the first call keeps the pairing", b.path, rr.line, rec.CallID))
		} else {
			b.calls[rec.CallID] = ref
			b.order = append(b.order, ref)
		}
		return nil

	case "function_call_result":
		output := ""
		if rec.Output != nil {
			output = rec.Output.Text
		}
		b.appendItem(conversation.Item{
			ID:         rec.ID,
			Kind:       conversation.ItemKindToolResult,
			ToolCallID: rec.CallID,
			ToolName:   rec.Name,
			Output:     output,
			Status:     itemStatus(rec.Status),
			Timestamp:  ts,
			Source:     "codebuddy:function_call_result",
		})
		ref, ok := b.calls[rec.CallID]
		if !ok {
			b.warnings = append(b.warnings, fmt.Sprintf("codebuddy transcript %s: line %d: unmatched function_call_result callId=%q (no matching function_call); result preserved", b.path, rr.line, rec.CallID))
			return nil
		}
		ref.matched = true
		if ref.name != "" && rec.Name != "" && ref.name != rec.Name {
			b.warnings = append(b.warnings, fmt.Sprintf("codebuddy transcript %s: line %d: tool name mismatch for callId=%q: call=%q result=%q", b.path, rr.line, rec.CallID, ref.name, rec.Name))
		}
		return nil

	default:
		// Contract-unknown record type: retain it (capped) so nothing is
		// silently dropped while memory stays bounded.
		b.appendItem(conversation.NewRawItem(conversation.ItemKindUnknown, ts, rr.raw))
		return nil
	}
}

// finish emits unmatched-call warnings and derives the legacy projection
// (UserText/AssistantText/ToolCalls) from Items, which is also where
// callId-paired tool outputs are joined.
func (b *builder) finish() {
	for _, ref := range b.order {
		if ref.matched {
			continue
		}
		call := b.turns[ref.turn].Items[ref.item]
		b.warnings = append(b.warnings, fmt.Sprintf("codebuddy transcript %s: line %d: unmatched function_call callId=%q (no matching function_call_result); call preserved", b.path, ref.line, call.ToolCallID))
	}
	for i := range b.turns {
		conversation.ProjectLegacyFields(&b.turns[i])
	}
}
