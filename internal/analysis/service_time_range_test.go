package analysis

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yaleh/meta-cc/internal/params"
	"github.com/yaleh/meta-cc/internal/types"
)

func TestFilterEntriesByTimeRange(t *testing.T) {
	entries := []types.SessionEntry{
		{UUID: "before", Timestamp: "2025-12-31T23:59:59Z"},
		{UUID: "since", Timestamp: "2026-01-01T00:00:00Z"},
		{UUID: "inside", Timestamp: "2026-01-01T00:30:00.123456789Z"},
		{UUID: "until", Timestamp: "2026-01-01T01:00:00Z"},
		{UUID: "empty"},
		{UUID: "invalid", Timestamp: "not-a-time"},
	}

	got, err := filterEntriesByTimeRange(entries, "2026-01-01T00:00:00Z", "2026-01-01T01:00:00Z")
	require.NoError(t, err)
	assert.Equal(t, []string{"since", "inside", "empty", "invalid"}, entryUUIDs(got))

	got, err = filterEntriesByTimeRange(entries, "", "2026-01-01T00:00:00Z")
	require.NoError(t, err)
	assert.Equal(t, []string{"before", "empty", "invalid"}, entryUUIDs(got))

	got, err = filterEntriesByTimeRange(entries, "2026-01-01T01:00:00Z", "")
	require.NoError(t, err)
	assert.Equal(t, []string{"until", "empty", "invalid"}, entryUUIDs(got))
}

func TestFilterEntriesByTimeRangeRejectsInvalidBounds(t *testing.T) {
	_, err := filterEntriesByTimeRange(nil, "bad", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid since value")

	_, err = filterEntriesByTimeRange(nil, "", "bad")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid until value")
}

// TestTimeClippingAcceptsSharedFormats pins that analysis time clipping reads
// timestamps through the same shared list as the analyzers: the
// millisecond-precision session layout, RFC3339 with a nanosecond fraction, and
// plain RFC3339 with an offset all parse, and garbage is rejected.
func TestTimeClippingAcceptsSharedFormats(t *testing.T) {
	for _, input := range []string{
		"2026-01-01T00:00:00.000Z",
		"2026-01-01T00:00:00.123456789Z",
		"2026-01-01T08:00:00+08:00",
	} {
		t.Run(input, func(t *testing.T) {
			got, err := types.ParseTimestamp(input)
			require.NoError(t, err)
			assert.Equal(t, time.Date(2026, 1, 1, 0, 0, 0, got.Nanosecond(), time.UTC), got.UTC())
		})
	}

	_, err := types.ParseTimestamp("not-a-time")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unrecognized timestamp format")
}

// TestSharedParamCoercion pins the contract internal/analysis now shares with
// the other MCP layers through internal/params. It covers the three input
// shapes JSON/callers produce -- int, float64, and absent -- and the
// absent-vs-explicit-zero distinction the old intArgDefault had to preserve:
// an explicit 0 must come back as 0, never as the caller's default.
func TestSharedParamCoercion(t *testing.T) {
	args := map[string]interface{}{
		"int":    int(7),
		"float":  float64(42),
		"zero":   float64(0),
		"string": "value",
		"bool":   true,
	}
	assert.Equal(t, 7, params.GetIntParam(args, "int", -1))
	assert.Equal(t, 42, params.GetIntParam(args, "float", -1))
	assert.Equal(t, 0, params.GetIntParam(args, "zero", -1))
	assert.Equal(t, -1, params.GetIntParam(args, "absent", -1))
	assert.Equal(t, "value", params.GetStringParam(args, "string", ""))
	assert.Empty(t, params.GetStringParam(args, "missing", ""))
	assert.True(t, params.GetBoolParam(args, "bool", false))
	assert.False(t, params.GetBoolParam(args, "wrong", false))
}

func TestResolveFilePaths(t *testing.T) {
	files := []string{"relative.go", "/absolute.go"}
	assert.Equal(t, files, resolveFilePaths(files, ""))
	assert.Equal(t, []string{"/project/relative.go", "/absolute.go"}, resolveFilePaths(files, "/project"))
}

func entryUUIDs(entries []types.SessionEntry) []string {
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		ids = append(ids, entry.UUID)
	}
	return ids
}
