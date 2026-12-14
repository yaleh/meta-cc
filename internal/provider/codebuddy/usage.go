package codebuddy

import (
	"github.com/yaleh/meta-cc/internal/conversation"
)

// --- token usage ------------------------------------------------------------
//
// The three documented usage surfaces (providerData.rawUsage preferred,
// providerData.usage, function_call.message.usage) are renderings of the same
// model call: exactly one is selected, never summed. This file owns their
// decode shapes, the per-turn/session aggregation, and the messageId step
// dedupe; transcript.go owns the surrounding record shapes.

type messageEnvelope struct {
	Usage *messageUsage `json:"usage"`
}

// providerData is the model/usage envelope every content record may carry.
type providerData struct {
	Model     string         `json:"model"`
	MessageID string         `json:"messageId"`
	RawUsage  *rawUsage      `json:"rawUsage"`
	Usage     *providerUsage `json:"usage"`
}

// rawUsage is the preferred usage surface (providerData.rawUsage). Every
// count is a pointer so an absent field stays at the zero value while a
// non-numeric value fails closed in readRecords with its field name and line
// number (history model "Model and token usage").
type rawUsage struct {
	PromptTokens             *int64             `json:"prompt_tokens"`
	CompletionTokens         *int64             `json:"completion_tokens"`
	TotalTokens              *int64             `json:"total_tokens"`
	PromptTokensDetails      *promptDetails     `json:"prompt_tokens_details"`
	CompletionTokensDetails  *completionDetails `json:"completion_tokens_details"`
	PromptCacheHitTokens     *int64             `json:"prompt_cache_hit_tokens"`
	CompletionThinkingTokens *int64             `json:"completion_thinking_tokens"`
}

type promptDetails struct {
	CachedTokens *int64 `json:"cached_tokens"`
}

type completionDetails struct {
	ReasoningTokens *int64 `json:"reasoning_tokens"`
}

// providerUsage is the alternate rendering of the same model call
// (providerData.usage). It is consulted only when rawUsage is absent; the
// two must never be summed.
type providerUsage struct {
	InputTokens         *int64        `json:"inputTokens"`
	OutputTokens        *int64        `json:"outputTokens"`
	TotalTokens         *int64        `json:"totalTokens"`
	InputTokensDetails  []tokenDetail `json:"inputTokensDetails"`
	OutputTokensDetails []tokenDetail `json:"outputTokensDetails"`
}

type tokenDetail struct {
	CachedTokens    *int64 `json:"cached_tokens"`
	ReasoningTokens *int64 `json:"reasoning_tokens"`
}

// messageUsage is the compact {input_tokens, output_tokens, total_tokens}
// surface on function_call.message.usage.
type messageUsage struct {
	InputTokens  *int64 `json:"input_tokens"`
	OutputTokens *int64 `json:"output_tokens"`
	TotalTokens  *int64 `json:"total_tokens"`
}

// usage returns the record's model-call token reading.
//
// The history model documents three usage surfaces — providerData.rawUsage
// (preferred), providerData.usage and function_call.message.usage — as
// renderings of the SAME call, so exactly one is selected and they are never
// summed. Missing fields stay at the zero value; a non-numeric field never
// reaches this method because readRecords fails closed first.
func (rr rawRecord) usage() (conversation.TokenUsage, bool) {
	pd := rr.rec.ProviderData
	if u := pd.RawUsage; u != nil {
		usage := conversation.TokenUsage{
			InputTokens:           intValue(u.PromptTokens),
			OutputTokens:          intValue(u.CompletionTokens),
			CacheTokens:           firstIntValue(cachedTokensOf(u.PromptTokensDetails), u.PromptCacheHitTokens),
			ReasoningOutputTokens: firstIntValue(reasoningTokensOf(u.CompletionTokensDetails), u.CompletionThinkingTokens),
		}
		if u.TotalTokens != nil {
			usage.AggregateTokens = int(*u.TotalTokens)
			usage.AggregateSource = "codebuddy:providerData.rawUsage.total_tokens"
		}
		return usage, true
	}
	if u := pd.Usage; u != nil {
		usage := conversation.TokenUsage{
			InputTokens:           intValue(u.InputTokens),
			OutputTokens:          intValue(u.OutputTokens),
			CacheTokens:           sumCachedTokens(u.InputTokensDetails),
			ReasoningOutputTokens: sumReasoningTokens(u.OutputTokensDetails),
		}
		if u.TotalTokens != nil {
			usage.AggregateTokens = int(*u.TotalTokens)
			usage.AggregateSource = "codebuddy:providerData.usage.totalTokens"
		}
		return usage, true
	}
	if rr.rec.Message != nil && rr.rec.Message.Usage != nil {
		u := rr.rec.Message.Usage
		usage := conversation.TokenUsage{
			InputTokens:  intValue(u.InputTokens),
			OutputTokens: intValue(u.OutputTokens),
		}
		if u.TotalTokens != nil {
			usage.AggregateTokens = int(*u.TotalTokens)
			usage.AggregateSource = "codebuddy:message.usage.total_tokens"
		}
		return usage, true
	}
	return conversation.TokenUsage{}, false
}

// addUsage returns dst+src, preserving the first non-empty aggregate
// provenance. Aggregate totals are the provider's opaque sum across model
// calls, so they add within a session even though their composition is not
// reinterpreted as input usage.
func addUsage(dst, src conversation.TokenUsage) conversation.TokenUsage {
	dst.InputTokens += src.InputTokens
	dst.OutputTokens += src.OutputTokens
	dst.CacheTokens += src.CacheTokens
	dst.ReasoningOutputTokens += src.ReasoningOutputTokens
	dst.AggregateTokens += src.AggregateTokens
	if dst.AggregateSource == "" {
		dst.AggregateSource = src.AggregateSource
	}
	return dst
}

func intValue(v *int64) int {
	if v == nil {
		return 0
	}
	return int(*v)
}

// firstIntValue returns the first present count, or 0 when none is present.
func firstIntValue(values ...*int64) int {
	for _, v := range values {
		if v != nil {
			return int(*v)
		}
	}
	return 0
}

func cachedTokensOf(details *promptDetails) *int64 {
	if details == nil {
		return nil
	}
	return details.CachedTokens
}

func reasoningTokensOf(details *completionDetails) *int64 {
	if details == nil {
		return nil
	}
	return details.ReasoningTokens
}

func sumCachedTokens(details []tokenDetail) int {
	total := 0
	for _, d := range details {
		if d.CachedTokens != nil {
			total += int(*d.CachedTokens)
		}
	}
	return total
}

func sumReasoningTokens(details []tokenDetail) int {
	total := 0
	for _, d := range details {
		if d.ReasoningTokens != nil {
			total += int(*d.ReasoningTokens)
		}
	}
	return total
}

// observeUsage attributes one record's model-call usage to its turn (when one
// is open) and to the session total, deduped by providerData.messageId.
func (b *builder) observeUsage(rr rawRecord) {
	usage, ok := rr.usage()
	if !ok {
		return
	}
	if id := rr.rec.ProviderData.MessageID; id != "" {
		if b.steps[id] {
			return
		}
		b.steps[id] = true
	}
	b.tokenUsage = addUsage(b.tokenUsage, usage)
	if b.cur >= 0 {
		b.turns[b.cur].TokenUsage = addUsage(b.turns[b.cur].TokenUsage, usage)
	}
}
