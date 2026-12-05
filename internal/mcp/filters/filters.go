package filters

import (
	"encoding/json"

	"github.com/yaleh/meta-cc/internal/query/corpus"
)

const (
	// DefaultMaxMessageLength is the default for max_message_length parameter.
	// Set to 0 to disable truncation (use hybrid output mode for large results).
	DefaultMaxMessageLength = 0

	DefaultPreviewLength = 100
)

// TruncateMessageContent truncates the 'content' field in user messages
// to prevent context overflow from large session summaries.
//
// Use hybrid output mode instead of truncation for complete data preservation.
//
// Parameters:
//   - messages: Array of message objects (maps)
//   - maxLen: Maximum length for content field (0 or negative = no truncation)
//
// Returns:
//   - New array with truncated messages (originals unchanged)
//
// Truncated messages include:
//   - content_truncated: true
//   - original_length: original content length
func TruncateMessageContent(messages []interface{}, maxLen int) []interface{} {
	if maxLen <= 0 {
		return messages
	}

	truncated := make([]interface{}, len(messages))

	for i, msg := range messages {
		// Convert to map for manipulation
		msgMap, ok := msg.(map[string]interface{})
		if !ok {
			// Not a map, return as-is
			truncated[i] = msg
			continue
		}

		// Create shallow copy to avoid mutating original
		newMap := make(map[string]interface{})
		for k, v := range msgMap {
			newMap[k] = v
		}

		// Try nested message.content first
		if msgObj, ok := newMap["message"].(map[string]interface{}); ok {
			if content, ok := msgObj["content"].(string); ok && len(content) > maxLen {
				// Deep copy the message map to avoid mutating original
				newMsg := make(map[string]interface{})
				for k, v := range msgObj {
					newMsg[k] = v
				}
				newMsg["content"] = content[:maxLen] + "... [TRUNCATED]"
				newMap["message"] = newMsg
				newMap["content_truncated"] = true
				newMap["original_length"] = len(content)
			}
		} else if content, ok := newMap["content"].(string); ok {
			// Fallback: flat content
			if len(content) > maxLen {
				newMap["content"] = content[:maxLen] + "... [TRUNCATED]"
				newMap["content_truncated"] = true
				newMap["original_length"] = len(content)
			}
		}

		truncated[i] = newMap
	}

	return truncated
}

// ApplyContentSummary returns only message metadata (no full content).
// Useful for pattern matching without needing full message text.
//
// Use hybrid output mode instead for complete data preservation.
//
// Parameters:
//   - messages: Array of message objects (maps)
//   - previewLength: Max runes for content_preview (0 or negative = DefaultPreviewLength)
//
// Returns:
//   - New array with summary objects containing:
//   - turn_sequence: message turn number
//   - timestamp: message timestamp
//   - content_preview: first previewLength characters of content
//
// All other fields are removed to reduce output size.
func ApplyContentSummary(messages []interface{}, previewLength int) []interface{} {
	if previewLength <= 0 {
		previewLength = DefaultPreviewLength
	}

	summary := make([]interface{}, len(messages))

	for i, msg := range messages {
		msgMap, ok := msg.(map[string]interface{})
		if !ok {
			// Not a map, return as-is
			summary[i] = msg
			continue
		}

		// Extract preview from nested or flat content using rune-safe truncation
		preview := ""
		if msgType, _ := msgMap["type"].(string); msgType == "tool_use" {
			preview = buildToolUsePreview(msgMap, previewLength)
		} else {
			content := extractContentString(msgMap)
			if content != "" {
				runes := []rune(content)
				if len(runes) > previewLength {
					preview = string(runes[:previewLength]) + "..."
				} else {
					preview = content
				}
			}
		}

		// Create summary object. "uuid" (Claude) and "seq" (provider-normalized
		// records, see internal/provider/records.Normalize) are both preserved
		// even though this is a summary projection: context-window expansion
		// (ExpandContextTurnsCanonical) needs one of them to locate the matched
		// record inside a freshly reloaded session stream, so content_summary
		// must not erase whichever identity the record actually carries
		// (DIR-036).
		summary[i] = map[string]interface{}{
			"session_id":      msgMap["sessionId"],
			"turn_sequence":   i,
			"uuid":            msgMap["uuid"],
			"seq":             msgMap["seq"],
			"timestamp":       msgMap["timestamp"],
			"content_preview": preview,
		}
	}

	return summary
}

// extractContentString extracts content string from a message map.
// Handles both nested (message.content) and flat (content) structures.
func extractContentString(msgMap map[string]interface{}) string {
	// Try nested: message.content
	if msg, ok := msgMap["message"].(map[string]interface{}); ok {
		if content, ok := msg["content"].(string); ok {
			return content
		}
	}
	// Fallback: flat content
	if content, ok := msgMap["content"].(string); ok {
		return content
	}
	return ""
}

// buildToolUsePreview constructs a content preview for tool_use records.
// Format: "<name> <input_json_truncated>", truncated to previewLength runes with "..." appended if truncated.
// Returns empty string if name is missing or json.Marshal fails.
func buildToolUsePreview(msgMap map[string]interface{}, previewLength int) string {
	name, _ := msgMap["name"].(string)
	if name == "" {
		return ""
	}
	inputJSON, err := json.Marshal(msgMap["input"])
	if err != nil {
		return ""
	}
	full := name + " " + string(inputJSON)
	runes := []rune(full)
	if len(runes) > previewLength {
		return string(runes[:previewLength]) + "..."
	}
	return full
}

// ApplyMessageFiltersToData applies content truncation or summary mode to user messages (data array)
func ApplyMessageFiltersToData(messages []interface{}, maxMessageLength int, contentSummary bool, previewLength int) []interface{} {
	if contentSummary {
		return ApplyContentSummary(messages, previewLength)
	}
	return TruncateMessageContent(messages, maxMessageLength)
}

// loadTurnsForSession reads all JSONL files in baseDir and returns the turns
// (entries) that belong to sessionID. Returns nil, nil if no entries are found.
//
// It backs ClaudeSessionRecordLoader (the provider=claude context-expansion
// loader) and delegates to the query corpus package rather than keeping a
// private copy, so the filters and query code paths apply the same file
// ordering and Codex record normalization (session.Normalizer) instead of
// drifting apart.
func loadTurnsForSession(baseDir, sessionID string) ([]interface{}, error) {
	return corpus.LoadTurnsForSession(baseDir, sessionID)
}
