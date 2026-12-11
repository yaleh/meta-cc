package analyzer

import "github.com/yaleh/meta-cc/internal/types"

// makeEntry creates a single SessionEntry fixture for testing
func makeEntry(uuid string, timestamp string) types.SessionEntry {
	return types.SessionEntry{
		Type:      "assistant",
		UUID:      uuid,
		Timestamp: timestamp,
	}
}
