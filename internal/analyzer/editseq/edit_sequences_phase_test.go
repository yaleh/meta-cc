package editseq

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yaleh/meta-cc/internal/testutil"
	"github.com/yaleh/meta-cc/internal/types"
)

// ─── Phase table tests ───────────────────────────────────────────────────────
//
// BuildEditSequences is split into one helper per phase (setup, per-file
// grouping, cross-session aggregation, signal computation). These table tests
// exercise each phase through its helper, independently of the others.

type phaseCall struct {
	uuid      string
	timestamp string
	tool      string
	input     map[string]interface{}
}

// makePhaseEntries builds tool_use entries (without paired results) so a phase
// test can drive ExtractToolCalls directly.
func makePhaseEntries(sessionID string, calls []phaseCall) []types.SessionEntry {
	entries := make([]types.SessionEntry, 0, len(calls))
	for _, c := range calls {
		entries = append(entries, testutil.MakeFileToolUseEntry(c.uuid, sessionID, c.timestamp, c.tool, c.input))
	}
	return entries
}

func fileCall(uuid, tool, path string) phaseCall {
	return phaseCall{
		uuid:      uuid,
		timestamp: "2025-10-02T10:00:00.000Z",
		tool:      tool,
		input:     map[string]interface{}{"file_path": path},
	}
}

func TestBuildFileSetTable(t *testing.T) {
	cases := []struct {
		name  string
		files []string
		want  map[string]bool
	}{
		{name: "nil files means no filter", files: nil, want: map[string]bool{}},
		{name: "empty slice", files: []string{}, want: map[string]bool{}},
		{name: "single path", files: []string{"/a.go"}, want: map[string]bool{"/a.go": true}},
		{name: "duplicates collapse", files: []string{"/a.go", "/a.go"}, want: map[string]bool{"/a.go": true}},
		{name: "multiple paths", files: []string{"/a.go", "/b.md"}, want: map[string]bool{"/a.go": true, "/b.md": true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := buildFileSet(tc.files)
			if len(got) != len(tc.want) {
				t.Fatalf("buildFileSet(%v) len = %d, want %d (%v)", tc.files, len(got), len(tc.want), got)
			}
			for k, v := range tc.want {
				if got[k] != v {
					t.Errorf("buildFileSet(%v)[%q] = %v, want %v", tc.files, k, got[k], v)
				}
			}
		})
	}
}

func TestGroupFileEventsTable(t *testing.T) {
	calls := []phaseCall{
		fileCall("u1", "Read", "/a.go"),
		fileCall("u2", "Edit", "/a.go"),
		fileCall("u3", "Read", "/b.md"),
		fileCall("u4", "Bash", "/a.go"), // non-file tool is ignored
		fileCall("u5", "Read", ""),      // empty path is ignored
		// NotebookEdit carries notebook_path, not file_path — it must still be
		// attributed to the shared FilePath() implementation.
		{uuid: "u6", timestamp: "2025-10-02T10:00:00.000Z", tool: "NotebookEdit", input: map[string]interface{}{"notebook_path": "/c.ipynb"}},
		// An empty/non-string file_path must fall through to path rather than
		// dropping the event.
		{uuid: "u7", timestamp: "2025-10-02T10:00:00.000Z", tool: "Read", input: map[string]interface{}{"file_path": "", "path": "/d.go"}},
	}
	entries := makePhaseEntries("session-1", calls)
	toolCalls := types.ExtractToolCalls(entries)
	uuidToSession := indexSessionIDs(entries)

	cases := []struct {
		name      string
		files     []string
		wantFiles map[string]int // path -> event count
	}{
		{
			name:      "no filter groups every file action",
			files:     nil,
			wantFiles: map[string]int{"/a.go": 2, "/b.md": 1, "/c.ipynb": 1, "/d.go": 1},
		},
		{
			name:      "filter keeps only queried paths",
			files:     []string{"/a.go"},
			wantFiles: map[string]int{"/a.go": 2},
		},
		{
			name:      "filter may select several paths",
			files:     []string{"/a.go", "/c.ipynb"},
			wantFiles: map[string]int{"/a.go": 2, "/c.ipynb": 1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := groupFileEvents(toolCalls, buildFileSet(tc.files), uuidToSession)
			if len(got) != len(tc.wantFiles) {
				t.Fatalf("groupFileEvents len = %d, want %d (%v)", len(got), len(tc.wantFiles), got)
			}
			for path, wantCount := range tc.wantFiles {
				evs, ok := got[path]
				if !ok {
					t.Errorf("missing path %q in %v", path, got)
					continue
				}
				if len(evs) != wantCount {
					t.Errorf("%q event count = %d, want %d", path, len(evs), wantCount)
				}
				for _, ev := range evs {
					if ev.sessionID != "session-1" {
						t.Errorf("%q sessionID = %q, want session-1", path, ev.sessionID)
					}
				}
			}
			// NotebookEdit must be normalized to the Edit action.
			for _, ev := range got["/c.ipynb"] {
				if ev.tool != "Edit" {
					t.Errorf("NotebookEdit action = %q, want Edit", ev.tool)
				}
			}
		})
	}
}

func TestBuildFileSequenceTable(t *testing.T) {
	cases := []struct {
		name         string
		path         string
		evs          []fileEvent
		limit        int
		wantReads    int
		wantEdits    int
		wantSessions int
		wantPattern  string
		wantRatio    float64
		wantDocRole  string
		wantEvents   int
	}{
		{
			name: "pattern A spec doc",
			path: "/SPEC.md",
			evs: []fileEvent{
				{tool: "Read", sessionID: "s1", timestamp: "1"},
				{tool: "Read", sessionID: "s1", timestamp: "2"},
				{tool: "Read", sessionID: "s1", timestamp: "3"},
				{tool: "Read", sessionID: "s1", timestamp: "4"},
				{tool: "Edit", sessionID: "s1", timestamp: "5"},
			},
			limit:        50,
			wantReads:    4,
			wantEdits:    1,
			wantSessions: 1,
			wantPattern:  "A",
			wantRatio:    4.0,
			wantDocRole:  "spec",
			wantEvents:   5,
		},
		{
			name: "pattern B applies per-file limit",
			path: "/f.go",
			evs: []fileEvent{
				{tool: "Read", sessionID: "s1", timestamp: "1"},
				{tool: "Read", sessionID: "s1", timestamp: "2"},
				{tool: "Edit", sessionID: "s1", timestamp: "3"},
				{tool: "Edit", sessionID: "s1", timestamp: "4"},
				{tool: "Edit", sessionID: "s1", timestamp: "5"},
				{tool: "Edit", sessionID: "s1", timestamp: "6"},
				{tool: "Edit", sessionID: "s1", timestamp: "7"},
			},
			limit:        3,
			wantReads:    2,
			wantEdits:    5,
			wantSessions: 1,
			wantPattern:  "B",
			wantRatio:    0.4,
			wantDocRole:  "",
			wantEvents:   3,
		},
		{
			name: "pattern C counts sessions",
			path: "/g.go",
			evs: []fileEvent{
				{tool: "Read", sessionID: "s1", timestamp: "1"},
				{tool: "Read", sessionID: "s1", timestamp: "2"},
				{tool: "Edit", sessionID: "s1", timestamp: "3"},
				{tool: "Edit", sessionID: "s2", timestamp: "4"},
			},
			limit:        50,
			wantReads:    2,
			wantEdits:    2,
			wantSessions: 2,
			wantPattern:  "C",
			wantRatio:    1.0,
			wantDocRole:  "",
			wantEvents:   4,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			seq := buildFileSequence(tc.path, tc.evs, false, tc.limit)
			if seq.TotalReads != tc.wantReads || seq.TotalEdits != tc.wantEdits {
				t.Errorf("reads/edits = %d/%d, want %d/%d", seq.TotalReads, seq.TotalEdits, tc.wantReads, tc.wantEdits)
			}
			if seq.SessionCount != tc.wantSessions {
				t.Errorf("sessionCount = %d, want %d", seq.SessionCount, tc.wantSessions)
			}
			if seq.PatternHint != tc.wantPattern {
				t.Errorf("patternHint = %q, want %q", seq.PatternHint, tc.wantPattern)
			}
			if seq.ReadEditRatio != tc.wantRatio {
				t.Errorf("readEditRatio = %v, want %v", seq.ReadEditRatio, tc.wantRatio)
			}
			if len(seq.Events) != tc.wantEvents {
				t.Errorf("event count = %d, want %d", len(seq.Events), tc.wantEvents)
			}
			gotRole := ""
			if len(seq.Events) > 0 {
				gotRole = seq.Events[0].DocRole
			}
			if gotRole != tc.wantDocRole {
				t.Errorf("event docRole = %q, want %q", gotRole, tc.wantDocRole)
			}
			// Events must be sorted by timestamp after aggregation.
			for i := 1; i < len(seq.Events); i++ {
				if seq.Events[i].Timestamp < seq.Events[i-1].Timestamp {
					t.Errorf("events not sorted at index %d", i)
				}
			}
		})
	}
}

func TestResolveQueriedPathsTable(t *testing.T) {
	dir := t.TempDir()
	readable := filepath.Join(dir, "empty.go")
	if err := os.WriteFile(readable, []byte("package empty"), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}
	missing := filepath.Join(dir, "missing.go")

	withEvents := "/path/with/events.go"
	fileEvents := map[string][]fileEvent{withEvents: {{tool: "Read", sessionID: "s1"}}}

	cases := []struct {
		name      string
		files     []string
		wantRes   map[string]FileResolution
		wantUnres []string
	}{
		{
			name:      "events win over stat",
			files:     []string{withEvents},
			wantRes:   map[string]FileResolution{withEvents: ResolutionWithEvents},
			wantUnres: []string{},
		},
		{
			name:      "readable without events",
			files:     []string{readable},
			wantRes:   map[string]FileResolution{readable: ResolutionNoEvents},
			wantUnres: []string{},
		},
		{
			name:      "missing path is unresolved",
			files:     []string{missing},
			wantRes:   map[string]FileResolution{missing: ResolutionUnresolved},
			wantUnres: []string{missing},
		},
		{
			name:  "unresolved paths are sorted",
			files: []string{filepath.Join(dir, "z.go"), filepath.Join(dir, "a.go")},
			wantRes: map[string]FileResolution{
				filepath.Join(dir, "z.go"): ResolutionUnresolved,
				filepath.Join(dir, "a.go"): ResolutionUnresolved,
			},
			wantUnres: []string{filepath.Join(dir, "a.go"), filepath.Join(dir, "z.go")},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := newEditSequencesResult(len(tc.files))
			resolveQueriedPaths(&result, tc.files, fileEvents)

			if len(result.Resolution) != len(tc.wantRes) {
				t.Fatalf("resolution len = %d, want %d (%v)", len(result.Resolution), len(tc.wantRes), result.Resolution)
			}
			for path, want := range tc.wantRes {
				if got := result.Resolution[path]; got != want {
					t.Errorf("resolution[%q] = %q, want %q", path, got, want)
				}
			}
			if len(result.Unresolved) != len(tc.wantUnres) {
				t.Fatalf("unresolved = %v, want %v", result.Unresolved, tc.wantUnres)
			}
			for i := range tc.wantUnres {
				if result.Unresolved[i] != tc.wantUnres[i] {
					t.Errorf("unresolved[%d] = %q, want %q", i, result.Unresolved[i], tc.wantUnres[i])
				}
			}
		})
	}
}

func TestBuildDocAggregatesTable(t *testing.T) {
	calls := []phaseCall{
		fileCall("u1", "Read", "/SPEC.md"),
		{uuid: "u2", timestamp: "2025-10-02T10:01:00.000Z", tool: "Read", input: map[string]interface{}{"file_path": "/SPEC.md"}},
		fileCall("u3", "Edit", "/f.go"),
		fileCall("u4", "Write", "/OUT.md"),
		fileCall("u5", "Bash", "/SPEC.md"), // non-file tool ignored everywhere
	}
	entries := makePhaseEntries("session-1", calls)
	toolCalls := types.ExtractToolCalls(entries)
	agg := buildDocAggregates(toolCalls, indexSessionIDs(entries))

	cases := []struct {
		name       string
		doc        string
		wantReads  int
		wantEdits  int
		wantInStat bool
	}{
		{name: "reads counted per doc", doc: "/SPEC.md", wantReads: 2, wantEdits: 0, wantInStat: true},
		{name: "writes counted per doc", doc: "/OUT.md", wantReads: 0, wantEdits: 1, wantInStat: true},
		{name: "source file absent from doc stats", doc: "/f.go", wantInStat: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stats, ok := agg.globalDocStats[tc.doc]
			if ok != tc.wantInStat {
				t.Fatalf("globalDocStats[%q] present = %v, want %v", tc.doc, ok, tc.wantInStat)
			}
			if !ok {
				return
			}
			if stats.reads != tc.wantReads || stats.edits != tc.wantEdits {
				t.Errorf("stats = %d reads/%d edits, want %d/%d", stats.reads, stats.edits, tc.wantReads, tc.wantEdits)
			}
		})
	}

	// sessionToFiles sees every file action; sessionToDocReads only doc reads.
	files := agg.sessionToFiles["session-1"]
	for _, want := range []string{"/SPEC.md", "/f.go", "/OUT.md"} {
		if !files[want] {
			t.Errorf("sessionToFiles missing %q: %v", want, files)
		}
	}
	if got := agg.sessionToDocReads["session-1"]["/SPEC.md"]; got != 2 {
		t.Errorf("sessionToDocReads[/SPEC.md] = %d, want 2", got)
	}
	if got := agg.sessionToDocReads["session-1"]["/f.go"]; got != 0 {
		t.Errorf("sessionToDocReads[/f.go] = %d, want 0 (source file)", got)
	}
}

func TestComputeCoAccessedDocsTable(t *testing.T) {
	agg := docAggregates{
		globalDocStats: map[string]*docStats{
			"/SPEC.md": {reads: 3, edits: 0},
		},
		sessionToFiles: map[string]map[string]bool{
			"s1": {"/src.go": true, "/SPEC.md": true, "/OUT.md": true},
			"s2": {"/src.go": true, "/SPEC.md": true},
		},
		sessionToDocReads: map[string]map[string]int{
			"s1": {"/SPEC.md": 2, "/OUT.md": 1},
			"s2": {"/SPEC.md": 1},
		},
	}
	result := &EditSequencesResult{
		Files: map[string]FileEditSequence{
			// /OUT.md was queried, so its role comes from its own sequence.
			"/OUT.md": {TotalReads: 0, TotalEdits: 3},
		},
	}
	sessions := map[string]bool{"s1": true, "s2": true}

	cases := []struct {
		name      string
		docPath   string
		wantCount int
		wantReads int
		wantRole  string
	}{
		{name: "queried doc uses its own sequence", docPath: "/OUT.md", wantCount: 1, wantReads: 1, wantRole: "output"},
		{name: "non-queried doc falls back to global stats", docPath: "/SPEC.md", wantCount: 2, wantReads: 3, wantRole: "spec"},
	}

	docs := computeCoAccessedDocs("/src.go", sessions, result, agg)
	if len(docs) != 2 {
		t.Fatalf("co-accessed docs = %d, want 2: %+v", len(docs), docs)
	}
	// Higher co-access count sorts first.
	if docs[0].FilePath != "/SPEC.md" {
		t.Errorf("first doc = %q, want /SPEC.md", docs[0].FilePath)
	}
	byPath := map[string]CoAccessedDoc{}
	for _, d := range docs {
		byPath[d.FilePath] = d
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := byPath[tc.docPath]
			if !ok {
				t.Fatalf("missing %q in %+v", tc.docPath, docs)
			}
			if got.CoAccessCount != tc.wantCount || got.TotalDocReads != tc.wantReads || got.DocRole != tc.wantRole {
				t.Errorf("got %+v, want count=%d reads=%d role=%q", got, tc.wantCount, tc.wantReads, tc.wantRole)
			}
		})
	}
}

func TestComputeDocVoidTable(t *testing.T) {
	cases := []struct {
		name string
		seq  FileEditSequence
		docs []CoAccessedDoc
		want bool
	}{
		{
			name: "pattern B with no docs and reads below 80% of edits",
			seq:  FileEditSequence{PatternHint: "B", TotalReads: 0, TotalEdits: 5},
			want: true,
		},
		{
			name: "pattern B with enough reads",
			seq:  FileEditSequence{PatternHint: "B", TotalReads: 4, TotalEdits: 5},
			want: false,
		},
		{
			name: "pattern B with a co-accessed doc",
			seq:  FileEditSequence{PatternHint: "B", TotalReads: 0, TotalEdits: 5},
			docs: []CoAccessedDoc{{FilePath: "/SPEC.md"}},
			want: false,
		},
		{
			name: "pattern A is never doc-void",
			seq:  FileEditSequence{PatternHint: "A", TotalReads: 0, TotalEdits: 5},
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := computeDocVoid(tc.seq, tc.docs); got != tc.want {
				t.Errorf("computeDocVoid = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestComputeSpecPrecisionGapTable(t *testing.T) {
	cases := []struct {
		name string
		seq  FileEditSequence
		docs []CoAccessedDoc
		want bool
	}{
		{
			name: "pattern B with spec doc read three times",
			seq:  FileEditSequence{PatternHint: "B"},
			docs: []CoAccessedDoc{{DocRole: "spec", TotalDocReads: 3}},
			want: true,
		},
		{
			name: "pattern B with spec doc read twice",
			seq:  FileEditSequence{PatternHint: "B"},
			docs: []CoAccessedDoc{{DocRole: "spec", TotalDocReads: 2}},
			want: false,
		},
		{
			name: "pattern B with non-spec doc",
			seq:  FileEditSequence{PatternHint: "B"},
			docs: []CoAccessedDoc{{DocRole: "mixed", TotalDocReads: 9}},
			want: false,
		},
		{
			name: "pattern A is never a spec-precision gap",
			seq:  FileEditSequence{PatternHint: "A"},
			docs: []CoAccessedDoc{{DocRole: "spec", TotalDocReads: 9}},
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := computeSpecPrecisionGap(tc.seq, tc.docs); got != tc.want {
				t.Errorf("computeSpecPrecisionGap = %v, want %v", got, tc.want)
			}
		})
	}
}
