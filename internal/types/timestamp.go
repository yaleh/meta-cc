package types

import (
	"fmt"
	"time"
)

// TimestampLayouts is the single format list every session-entry timestamp
// parser in meta-cc uses. Session files written by Claude Code use the
// millisecond-precision layout, while hand-written fixtures, provider
// transcripts and callers passing ISO 8601 bounds may use RFC3339 or RFC3339
// with fractional seconds. Keeping the list in one place means a timestamp
// either parses for every tool path (analysis/time clipping, timeline,
// error analysis, session stats) or for none of them -- never only the paths
// that happened to copy a longer list.
var TimestampLayouts = []string{
	"2006-01-02T15:04:05.000Z",
	time.RFC3339Nano,
	time.RFC3339,
}

// ParseTimestamp parses a session-entry timestamp string into time.Time using
// TimestampLayouts, returning an error when no layout matches.
func ParseTimestamp(ts string) (time.Time, error) {
	for _, layout := range TimestampLayouts {
		if t, err := time.Parse(layout, ts); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized timestamp format: %s", ts)
}
