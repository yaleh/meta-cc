package filters

import (
	"fmt"
	"reflect"
	"testing"
)

// mkRec builds a minimal provider-normalized record with the (session_id,
// seq) canonical identity DIR-036 introduced.
func mkRec(sessionID string, seq int, extra map[string]interface{}) map[string]interface{} {
	rec := map[string]interface{}{
		"session_id": sessionID,
		"sessionId":  sessionID,
		"seq":        seq,
	}
	for k, v := range extra {
		rec[k] = v
	}
	return rec
}

// staticLoader returns a SessionRecordLoader backed by an in-memory session->records map.
func staticLoader(sessions map[string][]interface{}) SessionRecordLoader {
	return func(sessionID string) ([]interface{}, error) {
		recs, ok := sessions[sessionID]
		if !ok {
			return nil, fmt.Errorf("session %q not found", sessionID)
		}
		return recs, nil
	}
}

func TestExpandContextTurnsCanonical_EmptyInput(t *testing.T) {
	result, warnings, err := ExpandContextTurnsCanonical([]interface{}{}, 2, staticLoader(nil), false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("expected no warnings, got %v", warnings)
	}
	if len(result) != 0 {
		t.Fatalf("expected empty result, got %d", len(result))
	}
}

func TestExpandContextTurnsCanonical_ZeroN(t *testing.T) {
	rawData := []interface{}{mkRec("s1", 2, nil)}
	result, _, err := ExpandContextTurnsCanonical(rawData, 0, staticLoader(nil), false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 {
		t.Errorf("expected passthrough of 1 record, got %d", len(result))
	}
}

func TestExpandContextTurnsCanonical_Basic(t *testing.T) {
	sessionID := "sess-1"
	var full []interface{}
	for i := 0; i < 5; i++ {
		full = append(full, mkRec(sessionID, i, nil))
	}
	rawData := []interface{}{mkRec(sessionID, 2, nil)} // matched: seq=2

	result, warnings, err := ExpandContextTurnsCanonical(rawData, 1, staticLoader(map[string][]interface{}{sessionID: full}), false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("expected no warnings, got %v", warnings)
	}
	if len(result) != 3 {
		t.Fatalf("expected 3 results (seq 1,2,3), got %d: %#v", len(result), result)
	}
	for _, entry := range result {
		obj := entry.(map[string]interface{})
		seq := obj["seq"].(int)
		ctx := obj["context"].(bool)
		if seq == 2 && ctx != false {
			t.Errorf("matched seq=2 should have context=false, got %v", ctx)
		}
		if (seq == 1 || seq == 3) && ctx != true {
			t.Errorf("context seq=%d should have context=true, got %v", seq, ctx)
		}
	}
}

func TestExpandContextTurnsCanonical_WindowClampAtStartAndEnd(t *testing.T) {
	sessionID := "sess-clamp"
	var full []interface{}
	for i := 0; i < 3; i++ {
		full = append(full, mkRec(sessionID, i, nil))
	}
	loader := staticLoader(map[string][]interface{}{sessionID: full})

	// Match first record: window should clamp to [0,1].
	result, _, err := ExpandContextTurnsCanonical([]interface{}{mkRec(sessionID, 0, nil)}, 2, loader, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 3 {
		t.Fatalf("expected all 3 (clamped at start), got %d", len(result))
	}

	// Match last record: window should clamp to [1,2].
	result, _, err = ExpandContextTurnsCanonical([]interface{}{mkRec(sessionID, 2, nil)}, 2, loader, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 3 {
		t.Fatalf("expected all 3 (clamped at end), got %d", len(result))
	}
}

func TestExpandContextTurnsCanonical_OverlappingWindowsDeduplicated(t *testing.T) {
	sessionID := "sess-overlap"
	var full []interface{}
	for i := 0; i < 5; i++ {
		full = append(full, mkRec(sessionID, i, nil))
	}
	rawData := []interface{}{mkRec(sessionID, 1, nil), mkRec(sessionID, 3, nil)}

	result, _, err := ExpandContextTurnsCanonical(rawData, 1, staticLoader(map[string][]interface{}{sessionID: full}), false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 5 {
		t.Fatalf("expected 5 (no duplicates), got %d", len(result))
	}
	seen := map[int]int{}
	for _, entry := range result {
		obj := entry.(map[string]interface{})
		seen[obj["seq"].(int)]++
	}
	for seq, count := range seen {
		if count != 1 {
			t.Errorf("seq %d appeared %d times, expected 1", seq, count)
		}
	}
}

func TestExpandContextTurnsCanonical_NeverCrossesSessionBoundary(t *testing.T) {
	sessA, sessB := "sess-a", "sess-b"
	var fullA, fullB []interface{}
	for i := 0; i < 3; i++ {
		fullA = append(fullA, mkRec(sessA, i, nil))
	}
	for i := 0; i < 2; i++ {
		fullB = append(fullB, mkRec(sessB, i, nil))
	}
	rawData := []interface{}{mkRec(sessA, 1, nil), mkRec(sessB, 0, nil)}

	result, _, err := ExpandContextTurnsCanonical(rawData, 1, staticLoader(map[string][]interface{}{sessA: fullA, sessB: fullB}), false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// sessA: seq1 matched -> window [0,1,2] = 3
	// sessB: seq0 matched -> window [0,1] (clamped) = 2
	if len(result) != 5 {
		t.Fatalf("expected 5 results, got %d: %#v", len(result), result)
	}
	for _, entry := range result {
		obj := entry.(map[string]interface{})
		sid := obj["session_id"].(string)
		if sid != sessA && sid != sessB {
			t.Fatalf("unexpected session_id %q", sid)
		}
	}
}

func TestExpandContextTurnsCanonical_ExcludesCompactSummaries(t *testing.T) {
	sessionID := "sess-compact"
	full := []interface{}{
		mkRec(sessionID, 0, nil),
		mkRec(sessionID, 1, map[string]interface{}{"isCompactSummary": true}),
		mkRec(sessionID, 2, nil),
		mkRec(sessionID, 3, nil),
		mkRec(sessionID, 4, nil),
	}
	rawData := []interface{}{mkRec(sessionID, 2, nil)}

	result, _, err := ExpandContextTurnsCanonical(rawData, 2, staticLoader(map[string][]interface{}{sessionID: full}), true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, entry := range result {
		obj := entry.(map[string]interface{})
		if isCompact, _ := obj["isCompactSummary"].(bool); isCompact {
			t.Errorf("result must not contain compact summary entries: %#v", obj)
		}
	}
}

// TestExpandContextTurnsCanonical_LoadFailureRetainsMatches is the DIR-036
// contract check: when loadSession fails for a session that had real
// matches, those matches must be retained (context:false) and a warning
// returned — never a silent, unqualified empty result for that session.
func TestExpandContextTurnsCanonical_LoadFailureRetainsMatches(t *testing.T) {
	sessionID := "sess-broken"
	rawData := []interface{}{mkRec(sessionID, 5, map[string]interface{}{"marker": "keep-me"})}

	loader := func(string) ([]interface{}, error) {
		return nil, fmt.Errorf("simulated backend failure")
	}

	result, warnings, err := ExpandContextTurnsCanonical(rawData, 2, loader, false)
	if err != nil {
		t.Fatalf("expected no hard error (failure should be reported as a warning), got: %v", err)
	}
	if len(warnings) == 0 {
		t.Fatal("expected a warning describing the load failure")
	}
	if len(result) != 1 {
		t.Fatalf("expected the original match to be retained, got %d results: %#v", len(result), result)
	}
	obj := result[0].(map[string]interface{})
	if obj["marker"] != "keep-me" {
		t.Errorf("retained record lost its original fields: %#v", obj)
	}
	if ctx, ok := obj["context"].(bool); !ok || ctx != false {
		t.Errorf("retained match should have context=false, got %#v", obj["context"])
	}
}

// TestExpandContextTurnsCanonical_AcceptsFloat64Seq verifies that a "seq"
// value round-tripped through JSON/jq as float64 is still recognized (see
// runProviderJQ in internal/mcp/executor).
func TestExpandContextTurnsCanonical_AcceptsFloat64Seq(t *testing.T) {
	sessionID := "sess-float"
	var full []interface{}
	for i := 0; i < 3; i++ {
		full = append(full, mkRec(sessionID, i, nil))
	}
	rawData := []interface{}{
		map[string]interface{}{"session_id": sessionID, "sessionId": sessionID, "seq": float64(1)},
	}

	result, _, err := ExpandContextTurnsCanonical(rawData, 1, staticLoader(map[string][]interface{}{sessionID: full}), false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 3 {
		t.Fatalf("expected 3 results, got %d", len(result))
	}
}

// TestExpandContextTurnsCanonical_ClaudeUUIDAndCanonicalSeqParity feeds the
// same logical five-record history through the two identity forms the two
// provider arguments produce — raw Claude records (uuid identity) and
// normalized records (session_id+seq identity) — and proves the single shared
// implementation yields the same ordered window membership and context flags
// for both. This is the drift regression the dedup fixes: window semantics can
// no longer diverge between provider=claude and provider=codex/all.
func TestExpandContextTurnsCanonical_ClaudeUUIDAndCanonicalSeqParity(t *testing.T) {
	const sessionID = "parity-sess"
	labels := []string{"turn-0", "turn-1", "turn-2", "turn-3", "turn-4"}

	claudeStream := make([]interface{}, 0, len(labels))
	canonicalStream := make([]interface{}, 0, len(labels))
	for i, label := range labels {
		claudeStream = append(claudeStream, map[string]interface{}{
			"uuid": fmt.Sprintf("u%d", i), "sessionId": sessionID, "label": label,
		})
		canonicalStream = append(canonicalStream, mkRec(sessionID, i, map[string]interface{}{"label": label}))
	}

	// The middle record is matched in both projections.
	claudeRaw := []interface{}{
		map[string]interface{}{"uuid": "u2", "sessionId": sessionID, "label": labels[2]},
	}
	canonicalRaw := []interface{}{
		mkRec(sessionID, 2, map[string]interface{}{"label": labels[2]}),
	}

	claudeResult, claudeWarnings, err := ExpandContextTurnsCanonical(
		claudeRaw, 1, staticLoader(map[string][]interface{}{sessionID: claudeStream}), false)
	if err != nil {
		t.Fatalf("claude identity: unexpected error: %v", err)
	}
	canonicalResult, canonicalWarnings, err := ExpandContextTurnsCanonical(
		canonicalRaw, 1, staticLoader(map[string][]interface{}{sessionID: canonicalStream}), false)
	if err != nil {
		t.Fatalf("canonical identity: unexpected error: %v", err)
	}
	if len(claudeWarnings) != 0 || len(canonicalWarnings) != 0 {
		t.Fatalf("unexpected warnings: claude=%v canonical=%v", claudeWarnings, canonicalWarnings)
	}

	type observed struct {
		label   string
		context bool
	}
	observe := func(records []interface{}) []observed {
		out := make([]observed, 0, len(records))
		for _, rec := range records {
			m, ok := rec.(map[string]interface{})
			if !ok {
				t.Fatalf("non-map record: %#v", rec)
			}
			label, _ := m["label"].(string)
			ctx, _ := m["context"].(bool)
			out = append(out, observed{label: label, context: ctx})
		}
		return out
	}

	gotClaude := observe(claudeResult)
	gotCanonical := observe(canonicalResult)
	want := []observed{
		{label: labels[1], context: true},
		{label: labels[2], context: false},
		{label: labels[3], context: true},
	}
	if !reflect.DeepEqual(gotClaude, want) {
		t.Errorf("claude/uuid window = %#v, want %#v", gotClaude, want)
	}
	if !reflect.DeepEqual(gotCanonical, want) {
		t.Errorf("canonical/seq window = %#v, want %#v", gotCanonical, want)
	}
	if !reflect.DeepEqual(gotClaude, gotCanonical) {
		t.Errorf("provider arms disagree: claude=%#v canonical=%#v", gotClaude, gotCanonical)
	}
}

// TestMarkWindow pins the clamp-and-mark boundary contract that both
// context-expansion paths now share: the window is inclusive of idx, is
// clamped to the stream bounds, and an out-of-range index marks nothing.
func TestMarkWindow(t *testing.T) {
	tests := []struct {
		name    string
		idx     int
		radius  int
		size    int
		want    []int
		wantLen int
	}{
		{
			name:   "start boundary clamps left",
			idx:    0,
			radius: 2,
			size:   5,
			want:   []int{0, 1, 2},
		},
		{
			name:   "end boundary clamps right",
			idx:    4,
			radius: 2,
			size:   5,
			want:   []int{2, 3, 4},
		},
		{
			name:   "interior index marks both sides",
			idx:    2,
			radius: 1,
			size:   5,
			want:   []int{1, 2, 3},
		},
		{
			name:   "radius spanning the whole stream marks all",
			idx:    2,
			radius: 10,
			size:   5,
			want:   []int{0, 1, 2, 3, 4},
		},
		{
			name:   "zero radius marks only the index itself",
			idx:    3,
			radius: 0,
			size:   5,
			want:   []int{3},
		},
		{
			name:   "negative index is out of range",
			idx:    -1,
			radius: 2,
			size:   5,
			want:   nil,
		},
		{
			name:   "index equal to size is out of range",
			idx:    5,
			radius: 2,
			size:   5,
			want:   nil,
		},
		{
			name:   "index past the end is out of range",
			idx:    99,
			radius: 2,
			size:   5,
			want:   nil,
		},
		{
			name:   "empty stream marks nothing",
			idx:    0,
			radius: 2,
			size:   0,
			want:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			windowSet := make(map[int]bool)
			markWindow(windowSet, tt.idx, tt.radius, tt.size)

			want := make(map[int]bool, len(tt.want))
			for _, i := range tt.want {
				want[i] = true
			}
			if !reflect.DeepEqual(windowSet, want) {
				t.Fatalf("markWindow(idx=%d, radius=%d, size=%d) = %v, want %v",
					tt.idx, tt.radius, tt.size, windowSet, want)
			}
		})
	}
}

// TestMarkWindowAccumulates verifies that repeated calls union into the same
// windowSet, which is how overlapping matched windows are merged without
// duplicate records.
func TestMarkWindowAccumulates(t *testing.T) {
	windowSet := make(map[int]bool)
	markWindow(windowSet, 0, 1, 6)
	markWindow(windowSet, 2, 1, 6)
	markWindow(windowSet, 4, 1, 6)

	want := map[int]bool{0: true, 1: true, 2: true, 3: true, 4: true, 5: true}
	if !reflect.DeepEqual(windowSet, want) {
		t.Fatalf("accumulated window = %v, want %v", windowSet, want)
	}
}
