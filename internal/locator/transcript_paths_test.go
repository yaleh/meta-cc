package locator

import (
	"os"
	"path/filepath"
	"testing"
)

// seedSubagentProject builds the on-disk layout a project with subagents has:
//
//	<hash>/{top-1,top-2}.jsonl        top-level sessions
//	<hash>/<uuid>/subagents/agent-<id>.jsonl   a subagent transcript
//	<hash>/<uuid>/tool-results/result.jsonl    a NON-session sibling directory
//
// and returns (projectPath, sessionDir, subagentFile, toolResultsFile).
//
// tool-results/ is seeded deliberately: it sits at the same depth as
// subagents/ and is the exact directory the two-levels-deep walk exists to
// avoid, so a rule that merely "scans one level deeper" would list it.
func seedSubagentProject(t *testing.T, projectsRoot string) (projectPath, sessionDir, subagentFile, toolResultsFile string) {
	t.Helper()

	projectPath, err := os.MkdirTemp("", "testproject-subagents")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(projectPath) })

	resolved, err := filepath.EvalSymlinks(projectPath)
	if err != nil {
		resolved = projectPath
	}

	sessionDir = filepath.Join(projectsRoot, PathToHash(resolved))
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create session dir: %v", err)
	}

	for _, name := range []string{"top-1.jsonl", "top-2.jsonl"} {
		if err := os.WriteFile(filepath.Join(sessionDir, name), []byte("{}"), 0644); err != nil {
			t.Fatalf("failed to write %s: %v", name, err)
		}
	}

	const parentUUID = "11111111-2222-3333-4444-555555555555"

	subagentsDir := filepath.Join(sessionDir, parentUUID, SubagentDirName)
	if err := os.MkdirAll(subagentsDir, 0755); err != nil {
		t.Fatalf("failed to create subagents dir: %v", err)
	}
	subagentFile = filepath.Join(subagentsDir, "agent-abc123def456.jsonl")
	if err := os.WriteFile(subagentFile, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write subagent file: %v", err)
	}

	toolResultsDir := filepath.Join(sessionDir, parentUUID, "tool-results")
	if err := os.MkdirAll(toolResultsDir, 0755); err != nil {
		t.Fatalf("failed to create tool-results dir: %v", err)
	}
	toolResultsFile = filepath.Join(toolResultsDir, "result.jsonl")
	if err := os.WriteFile(toolResultsFile, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write tool-results file: %v", err)
	}

	return projectPath, sessionDir, subagentFile, toolResultsFile
}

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
	projectsRoot := setupProjectsRoot(t)
	projectPath, sessionDir, subagentFile, toolResultsFile := seedSubagentProject(t, projectsRoot)

	loc := NewSessionLocator()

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
		if got := SubagentIDFromPath(tc.path); got != tc.want {
			t.Errorf("SubagentIDFromPath(%s) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

// seedWorkflowSubagentProject builds the on-disk layout a session that ran a
// workflow has, including the two non-transcript kinds that sit beside the
// workflow agents on a real host:
//
//	<hash>/top.jsonl                                              top-level session
//	<hash>/<uuid>/subagents/agent-<direct>.jsonl                  direct subagent transcript
//	<hash>/<uuid>/subagents/agent-<direct>.meta.json              its metadata (NOT a transcript)
//	<hash>/<uuid>/subagents/workflows/<run>/agent-<wf>.jsonl      workflow agent transcript
//	<hash>/<uuid>/subagents/workflows/<run>/agent-<wf>.meta.json  its metadata (NOT a transcript)
//	<hash>/<uuid>/subagents/workflows/<run>/journal.jsonl         per-agent result INDEX (NOT a transcript)
//	<hash>/<uuid>/tool-results/result.jsonl                       non-session sibling
//
// journal.jsonl is seeded deliberately: unlike .meta.json it is a .jsonl, so an
// enumerator that descends into workflows/ and filters on the extension alone
// would count a result index as an agent transcript.
func seedWorkflowSubagentProject(t *testing.T, projectsRoot string) (projectPath, sessionDir, directFile, workflowFile, journalFile, toolResultsFile string) {
	t.Helper()

	projectPath, err := os.MkdirTemp("", "testproject-workflow-subagents")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(projectPath) })

	resolved, err := filepath.EvalSymlinks(projectPath)
	if err != nil {
		resolved = projectPath
	}

	sessionDir = filepath.Join(projectsRoot, PathToHash(resolved))
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create session dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sessionDir, "top.jsonl"), []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write top-level session: %v", err)
	}

	const parentUUID = "99999999-8888-7777-6666-555555555555"

	subagentsDir := filepath.Join(sessionDir, parentUUID, SubagentDirName)
	if err := os.MkdirAll(subagentsDir, 0755); err != nil {
		t.Fatalf("failed to create subagents dir: %v", err)
	}
	directFile = filepath.Join(subagentsDir, "agent-direct0001.jsonl")
	if err := os.WriteFile(directFile, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write direct subagent: %v", err)
	}
	if err := os.WriteFile(filepath.Join(subagentsDir, "agent-direct0001"+metaSuffix), []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write direct metadata: %v", err)
	}

	runDir := filepath.Join(subagentsDir, "workflows", "wf_0000000000-1")
	if err := os.MkdirAll(runDir, 0755); err != nil {
		t.Fatalf("failed to create workflow run dir: %v", err)
	}
	workflowFile = filepath.Join(runDir, "agent-wf0000000001.jsonl")
	if err := os.WriteFile(workflowFile, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write workflow agent: %v", err)
	}
	if err := os.WriteFile(filepath.Join(runDir, "agent-wf0000000001"+metaSuffix), []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write workflow agent metadata: %v", err)
	}
	journalFile = filepath.Join(runDir, "journal.jsonl")
	if err := os.WriteFile(journalFile, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write journal: %v", err)
	}

	toolResultsDir := filepath.Join(sessionDir, parentUUID, "tool-results")
	if err := os.MkdirAll(toolResultsDir, 0755); err != nil {
		t.Fatalf("failed to create tool-results dir: %v", err)
	}
	toolResultsFile = filepath.Join(toolResultsDir, "result.jsonl")
	if err := os.WriteFile(toolResultsFile, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write tool-results file: %v", err)
	}

	return projectPath, sessionDir, directFile, workflowFile, journalFile, toolResultsFile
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
	projectsRoot := setupProjectsRoot(t)
	_, sessionDir, directFile, workflowFile, journalFile, toolResultsFile := seedWorkflowSubagentProject(t, projectsRoot)
	sessionUUIDDir := filepath.Dir(filepath.Dir(directFile))

	cases := []struct {
		name string
		path string
		want bool
	}{
		{"direct subagent transcript", directFile, true},
		{"workflow agent transcript", workflowFile, true},
		{"workflow journal (not a transcript)", journalFile, false},
		{"direct metadata (not a transcript)", filepath.Join(sessionUUIDDir, SubagentDirName, "agent-direct0001"+metaSuffix), false},
		{"workflow metadata (not a transcript)", filepath.Join(filepath.Dir(workflowFile), "agent-wf0000000001"+metaSuffix), false},
		{"tool-results sibling", toolResultsFile, false},
		{"top-level session", filepath.Join(sessionDir, "top.jsonl"), false},
	}
	for _, tc := range cases {
		if got := IsSubagentTranscript(tc.path); got != tc.want {
			t.Errorf("IsSubagentTranscript(%s) [%s] = %v, want %v", tc.path, tc.name, got, tc.want)
		}
	}

	// The predicate alone is not enough: a file the predicate accepts must also
	// survive the boundary check DIR-033 runs on everything FromSessionID
	// resolves. projectHashDirName is the function that check compares against
	// PathToHash(workingDir); a workflow file that returned its <run> directory
	// here would be rejected as "not in this project" after having been
	// enumerated and accepted — the silent-undo failure the docs predict.
	wantHash := filepath.Base(sessionDir)
	if got := projectHashDirName(workflowFile); got != wantHash {
		t.Errorf("projectHashDirName(%s) = %q, want the project-hash dir %q", workflowFile, got, wantHash)
	}
	if got := projectHashDirName(directFile); got != wantHash {
		t.Errorf("projectHashDirName(%s) = %q, want the project-hash dir %q", directFile, got, wantHash)
	}
	if got := projectHashDirName(filepath.Join(sessionDir, "top.jsonl")); got != wantHash {
		t.Errorf("projectHashDirName(%s) = %q, want the project-hash dir %q",
			filepath.Join(sessionDir, "top.jsonl"), got, wantHash)
	}
}

// TestSubagentParentSessionDir pins the single rule that answers "which session
// did this transcript come from?", for both layouts. The Claude provider's
// attribution derives its parent from this rather than re-counting segments, so
// a workflow agent gets a ParentThreadID instead of a silently empty one.
func TestSubagentParentSessionDir(t *testing.T) {
	projectsRoot := setupProjectsRoot(t)
	_, sessionDir, directFile, workflowFile, journalFile, _ := seedWorkflowSubagentProject(t, projectsRoot)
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
		if got := SubagentParentSessionDir(tc.path); got != tc.want {
			t.Errorf("SubagentParentSessionDir(%s) [%s] = %q, want %q", tc.path, tc.name, got, tc.want)
		}
	}
}
