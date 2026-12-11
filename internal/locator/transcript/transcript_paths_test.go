package transcript_test

import (
	"path/filepath"
	"testing"

	"github.com/yaleh/meta-cc/internal/locator/internal/locatortest"
	"github.com/yaleh/meta-cc/internal/locator/session"
	"github.com/yaleh/meta-cc/internal/locator/transcript"
)

// TestAllTranscriptsFromProject_IncludesSubagentsExcludesToolResults is the
// enumeration half of gap-claude-listsessions-misses-subagents: the session
// LISTING's corpus must contain subagent transcripts (<hash>/<uuid>/subagents/
// agent-*.jsonl) and must NOT start listing the non-session siblings that sit
// beside them (tool-results/result.jsonl).
//
// It asserts the narrower meaning of AllSessionsFromProject at the same time,
// because that function's top-level-only result is what GetQueryBaseDir and
// stage.go use to derive the project's session directory via filepath.Dir of
// the first entry — widening it in place would silently relocate them into
// <uuid>/subagents.
func TestAllTranscriptsFromProject_IncludesSubagentsExcludesToolResults(t *testing.T) {
	projectsRoot := locatortest.SetupProjectsRoot(t)
	projectPath, sessionDir, subagentFile, toolResultsFile := locatortest.SeedSubagentProject(t, projectsRoot)

	loc := session.NewSessionLocator()

	topLevel, err := loc.AllSessionsFromProject(projectPath)
	if err != nil {
		t.Fatalf("AllSessionsFromProject: %v", err)
	}
	if len(topLevel) != 2 {
		t.Errorf("AllSessionsFromProject should stay top-level-only: expected 2 files, got %d (%v)",
			len(topLevel), topLevel)
	}
	for _, f := range topLevel {
		if f == subagentFile || f == toolResultsFile {
			t.Errorf("AllSessionsFromProject must not return %s", f)
		}
		if filepath.Dir(f) != sessionDir {
			t.Errorf("AllSessionsFromProject returned %s, which is not directly in %s", f, sessionDir)
		}
	}

	all, err := loc.AllTranscriptsFromProject(projectPath)
	if err != nil {
		t.Fatalf("AllTranscriptsFromProject: %v", err)
	}
	if len(all) != 3 {
		t.Errorf("expected 2 top-level + 1 subagent transcript, got %d (%v)", len(all), all)
	}

	found := make(map[string]bool, len(all))
	for _, f := range all {
		found[f] = true
	}
	if !found[subagentFile] {
		t.Errorf("subagent transcript %s missing from AllTranscriptsFromProject", subagentFile)
	}
	if found[toolResultsFile] {
		t.Errorf("tool-results file %s must NOT be enumerated as a transcript", toolResultsFile)
	}
	if !found[filepath.Join(sessionDir, "top-1.jsonl")] || !found[filepath.Join(sessionDir, "top-2.jsonl")] {
		t.Errorf("top-level sessions missing from AllTranscriptsFromProject: %v", all)
	}
}

// TestSubagentIDFromPath pins the single rule that maps a subagent transcript
// to the id callers address it by. Claude Code encodes the agent id in the
// filename and writes the PARENT session's uuid into the entries' sessionId
// field, so this is the only place the two can be told apart.
func TestSubagentIDFromPath(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{filepath.Join("/p", "-hash", "uuid", "subagents", "agent-abc123.jsonl"), "abc123"},
		{filepath.Join("/p", "-hash", "uuid", "subagents", "workflows", "wf_1", "agent-wf999.jsonl"), "wf999"},
		{filepath.Join("/p", "-hash", "uuid", "subagents", "workflows", "wf_1", "journal.jsonl"), ""},
		{filepath.Join("/p", "-hash", "uuid", "subagents", "agent-abc123.meta.json"), ""},
		{filepath.Join("/p", "-hash", "top-level.jsonl"), ""},
		{filepath.Join("/p", "-hash", "uuid", "tool-results", "agent-abc123.jsonl"), ""},
	}
	for _, tc := range cases {
		if got := transcript.SubagentIDFromPath(tc.path); got != tc.want {
			t.Errorf("transcript.SubagentIDFromPath(%s) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

// metaSuffix is the extension Claude Code gives a subagent transcript's
// metadata sibling. It is spelled with filepath.Ext == ".json", which is the
// property the enumerator relies on to exclude it.
const metaSuffix = ".meta.json"

// TestSubagentTranscriptPredicate_WorkflowLayout is the recognition half: the
// enumerator returning a workflow file is worthless if the predicate that every
// consumer filters on rejects it — that is exactly the "enumerated but rejected
// by the predicate" failure mode this task's Plan step 2 exists to prevent.
func TestSubagentTranscriptPredicate_WorkflowLayout(t *testing.T) {
	projectsRoot := locatortest.SetupProjectsRoot(t)
	_, sessionDir, directFile, workflowFile, journalFile, toolResultsFile := locatortest.SeedWorkflowSubagentProject(t, projectsRoot)
	sessionUUIDDir := filepath.Dir(filepath.Dir(directFile))

	cases := []struct {
		name string
		path string
		want bool
	}{
		{"direct subagent transcript", directFile, true},
		{"workflow agent transcript", workflowFile, true},
		{"workflow journal (not a transcript)", journalFile, false},
		{"direct metadata (not a transcript)", filepath.Join(sessionUUIDDir, transcript.SubagentDirName, "agent-direct0001"+metaSuffix), false},
		{"workflow metadata (not a transcript)", filepath.Join(filepath.Dir(workflowFile), "agent-wf0000000001"+metaSuffix), false},
		{"tool-results sibling", toolResultsFile, false},
		{"top-level session", filepath.Join(sessionDir, "top.jsonl"), false},
	}
	for _, tc := range cases {
		if got := transcript.IsSubagentTranscript(tc.path); got != tc.want {
			t.Errorf("transcript.IsSubagentTranscript(%s) [%s] = %v, want %v", tc.path, tc.name, got, tc.want)
		}
	}

	// The predicate alone is not enough: a file the predicate accepts must also
	// survive the boundary check DIR-033 runs on everything FromSessionID
	// resolves. projectHashDirName is the function that check compares against
	// path.PathToHash(workingDir); a workflow file that returned its <run> directory
	// here would be rejected as "not in this project" after having been
	// enumerated and accepted — the silent-undo failure the docs predict.
	wantHash := filepath.Base(sessionDir)
	if got := transcript.ProjectHashDirName(workflowFile); got != wantHash {
		t.Errorf("transcript.ProjectHashDirName(%s) = %q, want the project-hash dir %q", workflowFile, got, wantHash)
	}
	if got := transcript.ProjectHashDirName(directFile); got != wantHash {
		t.Errorf("transcript.ProjectHashDirName(%s) = %q, want the project-hash dir %q", directFile, got, wantHash)
	}
	if got := transcript.ProjectHashDirName(filepath.Join(sessionDir, "top.jsonl")); got != wantHash {
		t.Errorf("transcript.ProjectHashDirName(%s) = %q, want the project-hash dir %q",
			filepath.Join(sessionDir, "top.jsonl"), got, wantHash)
	}
}

// TestSubagentParentSessionDir pins the single rule that answers "which session
// did this transcript come from?", for both layouts. The Claude provider's
// attribution derives its parent from this rather than re-counting segments, so
// a workflow agent gets a ParentThreadID instead of a silently empty one.
func TestSubagentParentSessionDir(t *testing.T) {
	projectsRoot := locatortest.SetupProjectsRoot(t)
	_, sessionDir, directFile, workflowFile, journalFile, _ := locatortest.SeedWorkflowSubagentProject(t, projectsRoot)
	sessionUUIDDir := filepath.Dir(filepath.Dir(directFile))

	cases := []struct {
		name string
		path string
		want string
	}{
		{"direct", directFile, sessionUUIDDir},
		{"workflow", workflowFile, sessionUUIDDir},
		{"journal", journalFile, ""},
		{"top-level", filepath.Join(sessionDir, "top.jsonl"), ""},
	}
	for _, tc := range cases {
		if got := transcript.SubagentParentSessionDir(tc.path); got != tc.want {
			t.Errorf("transcript.SubagentParentSessionDir(%s) [%s] = %q, want %q", tc.path, tc.name, got, tc.want)
		}
	}
}
