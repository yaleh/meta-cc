package pipeline

import (
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/yaleh/meta-cc/internal/config"
)

// TestGenerateStatsFailurePropagates verifies that an injected stats failure is
// returned by BOTH the stats_only and stats_first builders. The pre-refactor
// stats_first copy discarded every stats error (`stats, _ =`), so this is the
// drift the extraction closes.
func TestGenerateStatsFailurePropagates(t *testing.T) {
	injected := errors.New("injected stats failure")
	original := generateStats
	t.Cleanup(func() { generateStats = original })
	generateStats = func(string, bool, string) (string, error) {
		return "", injected
	}

	data := []interface{}{map[string]interface{}{"tool_name": "Bash"}}

	if _, err := BuildStatsOnlyResponse(data, false, "turn"); !errors.Is(err, injected) {
		t.Fatalf("stats_only: expected injected error, got %v", err)
	}

	// stats_first must propagate as well. A nil error here would mean the stats
	// section was silently dropped.
	_, err := BuildStatsFirstResponse(
		&config.Config{}, data, data, map[string]interface{}{},
		"query_session_signals", false, "turn", nil, "jsonl",
	)
	if !errors.Is(err, injected) {
		t.Fatalf("stats_first: expected injected error, got %v", err)
	}
}

// TestSingleStatsDispatchAndRenderBlock guards the structure this task created:
// exactly one stats dispatch (generateStats) and one adapt/serialize block
// (renderResponse) remain in pipeline.go, and the error-discarding
// `stats, _ =` pattern is gone.
func TestSingleStatsDispatchAndRenderBlock(t *testing.T) {
	src, err := os.ReadFile("pipeline.go")
	if err != nil {
		t.Fatalf("read pipeline.go: %v", err)
	}
	text := string(src)

	count := func(pattern string) int {
		return len(regexp.MustCompile(pattern).FindAllStringIndex(text, -1))
	}

	for _, tc := range []struct {
		pattern string
		want    int
		label   string
	}{
		{`querypkg\.GenerateStats\(`, 1, "GenerateStats dispatch"},
		{`querypkg\.GenerateTimestampStats\(`, 1, "GenerateTimestampStats dispatch"},
		{`querypkg\.GenerateSessionStats\(`, 1, "GenerateSessionStats dispatch"},
		{`responsepkg\.AdaptResponse\(`, 1, "AdaptResponse render block"},
		{`responsepkg\.SerializeResponse\(`, 1, "SerializeResponse render block"},
		{`responsepkg\.SerializeResponseTSV\(`, 1, "SerializeResponseTSV render block"},
	} {
		if n := count(tc.pattern); n != tc.want {
			t.Errorf("%s: %d call site(s), want %d", tc.label, n, tc.want)
		}
	}

	if strings.Contains(text, "stats, _ =") {
		t.Error("found error-discarding `stats, _ =` pattern; stats errors must propagate")
	}
}
