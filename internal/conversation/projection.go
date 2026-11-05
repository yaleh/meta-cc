package conversation

import "strings"

// ProjectLegacyFields derives a Turn's backward-compatible
// UserText/AssistantText/ToolCalls fields from its ordered Item stream,
// rather than re-parsing the provider source. Message items are joined per
// role in encounter order (matching the historical dedupSegments.merge()
// join behavior); tool call/result items are paired by ToolCallID.
//
// This is the single implementation shared by every provider backend that
// populates Items (currently the Codex rollout/files adapter and the Codex
// app_server adapter): each backend maps its raw events onto the canonical
// Item model and calls this function, so the legacy projection cannot drift
// between backends. Search-shaped and typed-metadata item kinds
// (tool_search_call/tool_search_output, world_state, settings_applied,
// web_search, …) are deliberately ignored — only user/agent messages and
// tool_call/tool_result items contribute to the legacy fields (DIR-072).
//
// The projection only overwrites UserText/AssistantText when the Item
// stream actually carries a message of that role, preserving any text a
// backend populated from a non-Item channel.
func ProjectLegacyFields(t *Turn) {
	var userParts, assistantParts []string
	var calls []ToolCall
	callIndex := make(map[string]int)
	for _, item := range t.Items {
		switch item.Kind {
		case ItemKindUserMessage:
			userParts = append(userParts, item.Text)
		case ItemKindAgentMessage:
			assistantParts = append(assistantParts, item.Text)
		case ItemKindToolCall:
			callIndex[item.ToolCallID] = len(calls)
			calls = append(calls, ToolCall{
				ID: item.ToolCallID, Name: item.ToolName, Input: item.Input, Timestamp: item.Timestamp,
			})
		case ItemKindToolResult:
			if idx, ok := callIndex[item.ToolCallID]; ok {
				calls[idx].Output = item.Output
				calls[idx].IsError = item.IsError
			}
		}
	}
	if len(userParts) > 0 {
		t.UserText = strings.Join(userParts, "\n")
	}
	if len(assistantParts) > 0 {
		t.AssistantText = strings.Join(assistantParts, "\n")
	}
	t.ToolCalls = calls
}
