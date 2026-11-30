package testutil

import "github.com/yaleh/meta-cc/internal/types"

// TextEntry builds a SessionEntry carrying a single text content block.
//
// It is the shared fixture behind the session query tests: internal/query
// (reexport_test.go) and internal/query/resources (resources_test.go) each
// carried a byte-identical local copy before this helper existed.
func TextEntry(uuid, role, text, timestamp string) types.SessionEntry {
	return types.SessionEntry{
		Type:      role,
		UUID:      uuid,
		Timestamp: timestamp,
		Message: &types.Message{
			Role:    role,
			Content: []types.ContentBlock{{Type: "text", Text: text}},
		},
	}
}
