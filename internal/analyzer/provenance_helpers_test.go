package analyzer

import "github.com/yaleh/meta-cc/internal/types"

// buildEntries creates assistant entries with tool_use blocks for each tool call
// plus a paired result entry. It mirrors the fixture used by the editseq
// subpackage tests; the facade-level provenance tests need it to build
// BuildEditSequences inputs from this package.
func buildEntries(sessionID string, calls []struct {
	uuid      string
	timestamp string
	tool      string
	input     map[string]interface{}
}) []types.SessionEntry {
	var entries []types.SessionEntry
	for _, c := range calls {
		entries = append(entries, makeFileToolUseEntry(c.uuid, sessionID, c.timestamp, c.tool, c.input))
		entries = append(entries, makeFileToolResultEntry("res-"+c.uuid, sessionID, c.timestamp, "tu-"+c.uuid))
	}
	return entries
}

func makeFileToolUseEntry(uuid, sessionID, timestamp, tool string, input map[string]interface{}) types.SessionEntry {
	toolUseID := "tu-" + uuid
	return types.SessionEntry{
		Type:      "assistant",
		UUID:      uuid,
		SessionID: sessionID,
		Timestamp: timestamp,
		Message: &types.Message{
			Role: "assistant",
			Content: []types.ContentBlock{
				{
					Type: "tool_use",
					ToolUse: &types.ToolUse{
						ID:    toolUseID,
						Name:  tool,
						Input: input,
					},
				},
			},
		},
	}
}

func makeFileToolResultEntry(uuid, sessionID, timestamp, toolUseID string) types.SessionEntry {
	return types.SessionEntry{
		Type:      "user",
		UUID:      uuid,
		SessionID: sessionID,
		Timestamp: timestamp,
		Message: &types.Message{
			Role: "user",
			Content: []types.ContentBlock{
				{
					Type: "tool_result",
					ToolResult: &types.ToolResult{
						ToolUseID: toolUseID,
						Content:   "ok",
					},
				},
			},
		},
	}
}

// itoa is the decimal formatter the moved quality domain uses for RawValue
// strings; the facade-level provenance tests build the same fixtures.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	buf := make([]byte, 0, 10)
	for n > 0 {
		buf = append([]byte{byte('0' + n%10)}, buf...)
		n /= 10
	}
	return string(buf)
}
