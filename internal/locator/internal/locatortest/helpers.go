// Package locatortest holds the on-disk fixtures shared by the locator
// subpackage tests. It is a normal (non-_test) package under internal/ so every
// locator test package can import the same seed helpers instead of each
// re-spelling the session-store layout. It deliberately does NOT import the
// session or transcript packages: it is imported by their internal test files,
// so doing so would create an import cycle. Only the leaf path package is used.
package locatortest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yaleh/meta-cc/internal/locator/path"
)

// metaSuffix is the extension Claude Code gives a subagent transcript's
// metadata sibling. Kept here as a literal so this package does not depend on
// the transcript package.
const metaSuffix = ".meta.json"

// subagentDirName mirrors transcript.SubagentDirName as a literal for the same
// cycle-avoiding reason.
const subagentDirName = "subagents"

// Setenv helper values, mirrored from the session/codex packages as literals.
const (
	projectsRootEnv = "META_CC_PROJECTS_ROOT"
	codexHomeEnv    = "CODEX_HOME"
)

// SetupProjectsRoot points the session locator at a fresh temporary projects
// root and gives HOME/CODEX_HOME isolated values, returning the projects root.
func SetupProjectsRoot(t *testing.T) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv(codexHomeEnv, filepath.Join(t.TempDir(), "codex-home"))

	dir, err := os.MkdirTemp("", "meta-cc-projects-*")
	if err != nil {
		t.Fatalf("failed to create temp projects dir: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	t.Setenv(projectsRootEnv, dir)
	return dir
}

// SeedSubagentProject builds the on-disk layout a project with subagents has:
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
func SeedSubagentProject(t *testing.T, projectsRoot string) (projectPath, sessionDir, subagentFile, toolResultsFile string) {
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

	sessionDir = filepath.Join(projectsRoot, path.PathToHash(resolved))
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create session dir: %v", err)
	}

	for _, name := range []string{"top-1.jsonl", "top-2.jsonl"} {
		if err := os.WriteFile(filepath.Join(sessionDir, name), []byte("{}"), 0644); err != nil {
			t.Fatalf("failed to write %s: %v", name, err)
		}
	}

	const parentUUID = "11111111-2222-3333-4444-555555555555"

	subagentsDir := filepath.Join(sessionDir, parentUUID, subagentDirName)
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

// SeedWorkflowSubagentProject builds the on-disk layout a session that ran a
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
func SeedWorkflowSubagentProject(t *testing.T, projectsRoot string) (projectPath, sessionDir, directFile, workflowFile, journalFile, toolResultsFile string) {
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

	sessionDir = filepath.Join(projectsRoot, path.PathToHash(resolved))
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create session dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sessionDir, "top.jsonl"), []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write top-level session: %v", err)
	}

	const parentUUID = "99999999-8888-7777-6666-555555555555"

	subagentsDir := filepath.Join(sessionDir, parentUUID, subagentDirName)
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
