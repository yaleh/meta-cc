package resources

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yaleh/meta-cc/internal/types"
)

func toolFixture() []types.ToolCall {
	return []types.ToolCall{
		{UUID: "2", ToolName: "Read", Status: "error", Error: "missing", Timestamp: "2026-01-01T00:02:00Z"},
		{UUID: "1", ToolName: "Bash", Status: "success", Timestamp: "2026-01-01T00:01:00Z"},
		{UUID: "3", ToolName: "Write", Status: "", Timestamp: "2026-01-01T00:03:00Z"},
	}
}

func TestFilterToolCalls(t *testing.T) {
	got, err := FilterToolCalls(toolFixture(), "tool = 'Read'")
	require.NoError(t, err)
	assert.Equal(t, []string{"2"}, toolUUIDs(got))

	// An empty expression is a no-op that preserves the input.
	all, err := FilterToolCalls(toolFixture(), "")
	require.NoError(t, err)
	assert.Equal(t, []string{"2", "1", "3"}, toolUUIDs(all))

	// An invalid expression is reported as ErrFilterInvalid.
	_, err = FilterToolCalls(toolFixture(), "tool =")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrFilterInvalid)
}

func toolUUIDs(calls []types.ToolCall) []string {
	ids := make([]string, 0, len(calls))
	for _, call := range calls {
		ids = append(ids, call.UUID)
	}
	return ids
}
