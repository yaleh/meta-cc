package querysessions

import (
	"time"

	"github.com/yaleh/meta-cc/internal/conversation"
)

// SessionToEntry renders a conversation.Session as the query_sessions result
// entry.
func SessionToEntry(s conversation.Session) map[string]interface{} {
	entry := map[string]interface{}{
		"session_id": s.ID,
		"provider":   string(s.Provider),
		"cwd":        s.CWD,
		"title":      s.Title,
		"model":      s.Model,
		"status":     s.Status,
		"archived":   s.Archived,
		"created_at": s.CreatedAt.Format(time.RFC3339),
	}
	if s.ModelProvider != "" {
		entry["model_provider"] = s.ModelProvider
	}
	if s.SourceKind != "" {
		entry["source_kind"] = s.SourceKind
	}
	if s.ParentThreadID != "" {
		entry["parent_thread_id"] = s.ParentThreadID
	}
	if s.Lineage != "" {
		entry["lineage"] = string(s.Lineage)
	}
	// Emitted only when true, on purpose. This shared emitter serves every
	// provider, and an explicit `false` would launder a genuinely unknown
	// classification into a positive one (Codex can leave IsSubagent false
	// because no source kind was recorded — see codex/sqlite.go). Absence is
	// not ambiguous where it matters: the Claude producer derives IsSubagent
	// from the transcript path for EVERY record it emits, so on that path an
	// absent field already means "not a subagent", and a caller never has to
	// tell false apart from unknown. Inventing a per-provider emit shape for
	// the same field would be a third convention for it.
	if s.IsSubagent {
		entry["is_subagent"] = true
	}
	if !s.UpdatedAt.IsZero() {
		entry["updated_at"] = s.UpdatedAt.Format(time.RFC3339)
	}
	// DIR-071: surface an opaque provider aggregate (e.g. Codex SQLite
	// threads.tokens_used) as explicitly-labeled fields with provenance, never
	// as input_tokens — so a session-level total is attributable and can be
	// reconciled against per-turn counts instead of being mistaken for input
	// usage. Absent when the source reports no aggregate.
	if s.TokenUsage.AggregateTokens != 0 {
		entry["aggregate_tokens"] = s.TokenUsage.AggregateTokens
		if s.TokenUsage.AggregateSource != "" {
			entry["aggregate_source"] = s.TokenUsage.AggregateSource
		}
	}
	return entry
}
