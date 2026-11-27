package types

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTimestampLayouts(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  time.Time
	}{
		{
			name:  "session-file millisecond layout",
			input: "2026-01-01T00:30:00.123Z",
			want:  time.Date(2026, 1, 1, 0, 30, 0, 123000000, time.UTC),
		},
		{
			name:  "RFC3339 with nanosecond fraction",
			input: "2026-01-01T00:30:00.123456789Z",
			want:  time.Date(2026, 1, 1, 0, 30, 0, 123456789, time.UTC),
		},
		{
			name:  "plain RFC3339",
			input: "2026-01-01T00:30:00Z",
			want:  time.Date(2026, 1, 1, 0, 30, 0, 0, time.UTC),
		},
		{
			name:  "RFC3339 with numeric offset",
			input: "2026-01-01T08:30:00+08:00",
			want:  time.Date(2026, 1, 1, 0, 30, 0, 0, time.UTC),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseTimestamp(tc.input)
			require.NoError(t, err)
			assert.True(t, tc.want.Equal(got), "want %s, got %s", tc.want, got)
		})
	}
}

func TestParseTimestampRejectsUnknownFormat(t *testing.T) {
	_, err := ParseTimestamp("not-a-time")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unrecognized timestamp format")
}

// TestTimestampLayoutsCoverTheDivergentSets pins the union of the two format
// sets the five pre-refactor parsers encoded: the 3-layout list used by
// analysis/timeline and analyzer/timeline and the 2-layout list used by
// errs/errors_analysis and query/stats. Shrinking the shared list below that
// union fails here.
func TestTimestampLayoutsCoverTheDivergentSets(t *testing.T) {
	require.Len(t, TimestampLayouts, 3)
	assert.Equal(t, "2006-01-02T15:04:05.000Z", TimestampLayouts[0])
	assert.Equal(t, time.RFC3339Nano, TimestampLayouts[1])
	assert.Equal(t, time.RFC3339, TimestampLayouts[2])

	// The explicit Nano layout: 9 fractional digits.
	_, err := ParseTimestamp("2026-01-01T00:00:00.123456789Z")
	require.NoError(t, err)
}

// TestSessionTimestampLayoutIsDeclaredOnce is the "one format list" half of
// the task's AC. types.ParseTimestamp only removes the duplication hazard if
// no other production file reintroduces a session-timestamp layout list, so
// this walks the module for the fixed-millisecond session layout literal and
// fails on any declaration outside internal/types/timestamp.go. Test files are
// exempt: they may legitimately spell the layout out to prove it parses.
func TestSessionTimestampLayoutIsDeclaredOnce(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	require.True(t, ok)
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", ".."))

	canonical := filepath.Join(repoRoot, "internal", "types", "timestamp.go")
	const layoutLiteral = `"2006-01-02T15:04:05.000Z"`

	var offenders []string
	err := filepath.WalkDir(repoRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			name := d.Name()
			if path != repoRoot && (strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor") {
				return filepath.SkipDir
			}
			return nil
		}
		if path == canonical || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if bytes.Contains(data, []byte(layoutLiteral)) {
			rel, relErr := filepath.Rel(repoRoot, path)
			if relErr != nil {
				rel = path
			}
			offenders = append(offenders, rel)
		}
		return nil
	})
	require.NoError(t, err)
	assert.Empty(t, offenders,
		"session timestamp layouts must be declared only in internal/types/timestamp.go; these production files declare their own: %v",
		offenders)
}
