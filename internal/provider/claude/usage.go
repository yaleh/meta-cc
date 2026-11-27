package claude

import (
	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/types"
)

func extractClaudeUsage(usage map[string]interface{}) conversation.TokenUsage {
	return conversation.TokenUsage{
		InputTokens:  intFromMap(usage, "input_tokens"),
		OutputTokens: intFromMap(usage, "output_tokens"),
		CacheTokens:  intFromMap(usage, "cache_creation_input_tokens") + intFromMap(usage, "cache_read_input_tokens"),
	}
}

func intFromMap(values map[string]interface{}, key string) int {
	if values == nil {
		return 0
	}
	switch v := values[key].(type) {
	case int:
		return v
	case float64:
		return int(v)
	default:
		return 0
	}
}

func messageModel(msg *types.Message) string {
	if msg == nil {
		return ""
	}
	return msg.Model
}
