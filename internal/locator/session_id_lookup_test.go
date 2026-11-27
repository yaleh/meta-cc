package locator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yaleh/meta-cc/internal/testutil"
)

func setupProjectsRoot(t *testing.T) string {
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

func TestFromSessionID_Success(t *testing.T) {
	// 准备测试环境
	projectsRoot := setupProjectsRoot(t)
	projectHash := "-test-project-session-id"
	sessionID := "abc123-def456"

	sessionDir := filepath.Join(projectsRoot, projectHash)
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create session dir: %v", err)
	}
	sessionFile := filepath.Join(sessionDir, sessionID+".jsonl")
	if err := os.WriteFile(sessionFile, []byte(`{"test":"data"}`), 0644); err != nil {
		t.Fatalf("failed to write session file: %v", err)
	}

	locator := NewSessionLocator()
	path, err := locator.FromSessionID(sessionID)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if path != sessionFile {
		t.Errorf("Expected path %s, got %s", sessionFile, path)
	}
}

func TestFromSessionID_NotFound(t *testing.T) {
	setupProjectsRoot(t)
	locator := NewSessionLocator()
	_, err := locator.FromSessionID("nonexistent-session-id")

	if err == nil {
		t.Error("Expected error for nonexistent session ID")
	}
}

func TestFromSessionID_CodexHomeSessions(t *testing.T) {
	t.Setenv(projectsRootEnv, "")
	home := t.TempDir()
	codexHome := filepath.Join(t.TempDir(), "codex-home")
	t.Setenv("HOME", home)
	t.Setenv(codexHomeEnv, codexHome)

	sessionID := "codex-session-123"
	sessionDir := filepath.Join(codexHome, "sessions")
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create Codex sessions dir: %v", err)
	}
	sessionFile := filepath.Join(sessionDir, sessionID+".jsonl")
	if err := os.WriteFile(sessionFile, []byte(`{"type":"codex-test"}`), 0644); err != nil {
		t.Fatalf("failed to write Codex session file: %v", err)
	}

	locator := NewSessionLocator()
	path, err := locator.FromSessionID(sessionID)
	if err != nil {
		t.Fatalf("Expected Codex session lookup to succeed, got: %v", err)
	}
	if path != sessionFile {
		t.Errorf("Expected Codex session %s, got %s", sessionFile, path)
	}
}

func TestFromSessionID_DefaultCodexSessions(t *testing.T) {
	t.Setenv(projectsRootEnv, "")
	t.Setenv(codexHomeEnv, "")
	home := t.TempDir()
	t.Setenv("HOME", home)

	sessionID := "default-codex-session"
	sessionDir := filepath.Join(home, ".codex", "sessions")
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create default Codex sessions dir: %v", err)
	}
	sessionFile := filepath.Join(sessionDir, sessionID+".jsonl")
	if err := os.WriteFile(sessionFile, []byte(`{"type":"codex-test"}`), 0644); err != nil {
		t.Fatalf("failed to write Codex session file: %v", err)
	}

	locator := NewSessionLocator()
	path, err := locator.FromSessionID(sessionID)
	if err != nil {
		t.Fatalf("Expected default Codex session lookup to succeed, got: %v", err)
	}
	if path != sessionFile {
		t.Errorf("Expected Codex session %s, got %s", sessionFile, path)
	}
}

func TestFromSessionID_MissingErrorNamesHosts(t *testing.T) {
	t.Setenv(projectsRootEnv, "")
	t.Setenv(codexHomeEnv, "")
	home := t.TempDir()
	t.Setenv("HOME", home)

	locator := NewSessionLocator()
	_, err := locator.FromSessionID("missing-session")
	if err == nil {
		t.Fatal("Expected error for missing session")
	}
	msg := err.Error()
	for _, want := range []string{HostClaudeCode, HostCodex, ".claude", ".codex"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("missing-session error %q should mention %q", msg, want)
		}
	}
}

func TestFromSessionID_MultipleProjects(t *testing.T) {
	// 准备：在多个项目目录中创建同名会话文件
	projectsRoot := setupProjectsRoot(t)
	sessionID := "shared-session-id"

	// 项目1（旧）
	project1 := filepath.Join(projectsRoot, "-project1")
	if err := os.MkdirAll(project1, 0755); err != nil {
		t.Fatalf("failed to create project1 dir: %v", err)
	}
	file1 := filepath.Join(project1, sessionID+".jsonl")
	if err := os.WriteFile(file1, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write file1: %v", err)
	}
	if err := os.Chtimes(file1, testutil.TimeFromUnix(1000), testutil.TimeFromUnix(1000)); err != nil {
		t.Fatalf("failed to set file1 times: %v", err)
	}
	// 项目2（新）
	project2 := filepath.Join(projectsRoot, "-project2")
	if err := os.MkdirAll(project2, 0755); err != nil {
		t.Fatalf("failed to create project2 dir: %v", err)
	}
	file2 := filepath.Join(project2, sessionID+".jsonl")
	if err := os.WriteFile(file2, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write file2: %v", err)
	}
	if err := os.Chtimes(file2, testutil.TimeFromUnix(2000), testutil.TimeFromUnix(2000)); err != nil {
		t.Fatalf("failed to set file2 times: %v", err)
	}

	locator := NewSessionLocator()
	path, err := locator.FromSessionID(sessionID)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// 应该返回最新的文件（project2）
	if path != file2 {
		t.Errorf("Expected newest file %s, got %s", file2, path)
	}
}

// TestFromSessionIDScoped_SameProject is the DIR-033 same-project
// regression proof: a session_id that legitimately belongs to the caller's
// working_dir must resolve exactly as FromSessionID would, unaffected by
// the added boundary check.
func TestFromSessionIDScoped_SameProject(t *testing.T) {
	projectsRoot := setupProjectsRoot(t)

	tempDir, err := os.MkdirTemp("", "testproject-scoped")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	sessionID := "scoped-same-project-session"
	projectHash := PathToHash(tempDir)
	sessionDir := filepath.Join(projectsRoot, projectHash)
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create session dir: %v", err)
	}
	sessionFile := filepath.Join(sessionDir, sessionID+".jsonl")
	if err := os.WriteFile(sessionFile, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write session file: %v", err)
	}

	locator := NewSessionLocator()
	path, err := locator.FromSessionIDScoped(sessionID, tempDir)
	if err != nil {
		t.Fatalf("expected no error for same-project session, got: %v", err)
	}
	if path != sessionFile {
		t.Errorf("expected path %s, got %s", sessionFile, path)
	}
}

// TestFromSessionIDScoped_CrossProjectRejected is the DIR-033 regression
// proof for the bug class this task crystallizes a fix for: a session_id
// that resolves to a *different* project's directory than the caller's
// working_dir must be rejected, not silently returned. This is the shape
// of defect independently found and fixed three times (DIR-030's
// provider_query.go, the DIR-032 build's provider.go, and the DIR-032
// audit's analysis/service.go) before this helper existed to prevent it
// structurally.
func TestFromSessionIDScoped_CrossProjectRejected(t *testing.T) {
	projectsRoot := setupProjectsRoot(t)

	otherProjectDir, err := os.MkdirTemp("", "testproject-other")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(otherProjectDir)

	callerProjectDir, err := os.MkdirTemp("", "testproject-caller")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(callerProjectDir)

	sessionID := "scoped-cross-project-session"
	otherProjectHash := PathToHash(otherProjectDir)
	sessionDir := filepath.Join(projectsRoot, otherProjectHash)
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create session dir: %v", err)
	}
	sessionFile := filepath.Join(sessionDir, sessionID+".jsonl")
	if err := os.WriteFile(sessionFile, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write session file: %v", err)
	}

	locator := NewSessionLocator()

	// Sanity check: the unscoped primitive does find it (that's the leak).
	if _, err := locator.FromSessionID(sessionID); err != nil {
		t.Fatalf("expected unscoped FromSessionID to find the session, got: %v", err)
	}

	// The scoped helper, given a *different* project's working_dir, must
	// reject the match instead of returning otherProjectDir's session file.
	_, err = locator.FromSessionIDScoped(sessionID, callerProjectDir)
	if err == nil {
		t.Fatal("expected FromSessionIDScoped to reject a cross-project session_id, got no error")
	}
	if !strings.Contains(err.Error(), sessionID) {
		t.Errorf("expected error to mention session_id %q, got: %v", sessionID, err)
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected error to say \"not found\", got: %v", err)
	}
}

// TestFromSessionIDScoped_NotFound mirrors TestFromSessionID_NotFound: an
// unresolvable session_id must still fail even before the boundary check
// runs.
func TestFromSessionIDScoped_NotFound(t *testing.T) {
	setupProjectsRoot(t)
	locator := NewSessionLocator()
	_, err := locator.FromSessionIDScoped("nonexistent-session-id", "/some/project")
	if err == nil {
		t.Error("expected error for nonexistent session ID")
	}
}

// TestFromSessionID_ResolvesSubagentTranscript is the id-resolution half of
// gap-claude-listsessions-misses-subagents: an id the listing produced for a
// subagent must be resolvable by the same lookup every session_id-taking tool
// uses, both unscoped and through DIR-033's project boundary check.
//
// The boundary half matters independently: a subagent transcript's parent
// directory is literally "subagents", which never equals a project hash, so a
// parent-only boundary comparison would reject every subagent FromSessionID
// had just resolved.
func TestFromSessionID_ResolvesSubagentTranscript(t *testing.T) {
	projectsRoot := setupProjectsRoot(t)
	projectPath, _, subagentFile, _ := seedSubagentProject(t, projectsRoot)

	loc := NewSessionLocator()

	got, err := loc.FromSessionID("abc123def456")
	if err != nil {
		t.Fatalf("FromSessionID did not resolve the subagent id: %v", err)
	}
	if got != subagentFile {
		t.Errorf("FromSessionID = %s, want %s", got, subagentFile)
	}

	scoped, err := loc.FromSessionIDScoped("abc123def456", projectPath)
	if err != nil {
		t.Fatalf("FromSessionIDScoped rejected a subagent in the caller's own project: %v", err)
	}
	if scoped != subagentFile {
		t.Errorf("FromSessionIDScoped = %s, want %s", scoped, subagentFile)
	}

	// The boundary check must still reject a subagent that belongs to a
	// DIFFERENT project: the subagent depth is a reason to look three levels
	// up for the hash, not a reason to skip the comparison.
	otherProject, err := os.MkdirTemp("", "testproject-subagents-other")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(otherProject) })

	if _, err := loc.FromSessionIDScoped("abc123def456", otherProject); err == nil {
		t.Error("expected FromSessionIDScoped to reject a subagent belonging to another project")
	}
}

// TestFromSessionID_ResolvesWorkflowAgentTranscript covers the two things that
// have to hold together for a workflow agent to be ADDRESSABLE: its id resolves
// through the same lookup every session_id-taking tool uses, and DIR-033's
// project boundary check resolves the project hash from a path that sits two
// levels deeper than a direct subagent's. The boundary half matters
// independently — a workflow file's parent directory is <run>, which never
// equals a project hash, so a boundary check that only knew the direct depth
// would reject exactly what FromSessionID had just resolved.
func TestFromSessionID_ResolvesWorkflowAgentTranscript(t *testing.T) {
	projectsRoot := setupProjectsRoot(t)
	projectPath, _, _, workflowFile, _, _ := seedWorkflowSubagentProject(t, projectsRoot)

	loc := NewSessionLocator()

	got, err := loc.FromSessionID("wf0000000001")
	if err != nil {
		t.Fatalf("FromSessionID did not resolve the workflow agent id: %v", err)
	}
	if got != workflowFile {
		t.Errorf("FromSessionID = %s, want %s", got, workflowFile)
	}

	scoped, err := loc.FromSessionIDScoped("wf0000000001", projectPath)
	if err != nil {
		t.Fatalf("FromSessionIDScoped rejected a workflow agent in the caller's own project: %v", err)
	}
	if scoped != workflowFile {
		t.Errorf("FromSessionIDScoped = %s, want %s", scoped, workflowFile)
	}

	otherProject, err := os.MkdirTemp("", "testproject-workflow-other")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(otherProject) })

	if _, err := loc.FromSessionIDScoped("wf0000000001", otherProject); err == nil {
		t.Error("expected FromSessionIDScoped to reject a workflow agent belonging to another project")
	}
}
