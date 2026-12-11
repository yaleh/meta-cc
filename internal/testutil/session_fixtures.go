package testutil

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yaleh/meta-cc/internal/types"
)

// ToolCallSpec describes one tool call to be materialized as a paired
// tool_use / tool_result SessionEntry pair by BuildEntries.
type ToolCallSpec struct {
	UUID      string
	Timestamp string
	Tool      string
	Input     map[string]interface{}
}

// MakeToolCalls creates a single ToolCall fixture directly.
func MakeToolCalls(toolName string, status string, errMsg string) []types.ToolCall {
	return []types.ToolCall{
		{
			UUID:      "test-uuid-1",
			ToolName:  toolName,
			Status:    status,
			Error:     errMsg,
			Timestamp: "2025-10-02T10:00:00.000Z",
		},
	}
}

// MakeFileToolUseEntry creates an assistant SessionEntry carrying one tool_use
// block. The tool-use id is derived from uuid as "tu-"+uuid.
func MakeFileToolUseEntry(uuid, sessionID, timestamp, tool string, input map[string]interface{}) types.SessionEntry {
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

// MakeFileToolResultEntry creates a user SessionEntry carrying one tool_result
// block paired to toolUseID.
func MakeFileToolResultEntry(uuid, sessionID, timestamp, toolUseID string) types.SessionEntry {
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

// BuildEntries creates assistant entries with tool_use blocks for each call,
// each paired with a tool_result entry.
func BuildEntries(sessionID string, calls []ToolCallSpec) []types.SessionEntry {
	var entries []types.SessionEntry
	for _, c := range calls {
		entries = append(entries, MakeFileToolUseEntry(c.UUID, sessionID, c.Timestamp, c.Tool, c.Input))
		entries = append(entries, MakeFileToolResultEntry("res-"+c.UUID, sessionID, c.Timestamp, "tu-"+c.UUID))
	}
	return entries
}

// WriteFile writes content to path, creating parent directories as needed and
// failing the test on error.
func WriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
