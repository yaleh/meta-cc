package locator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

func TestFromProjectPath_Success(t *testing.T) {
	// 准备测试环境
	projectsRoot := setupProjectsRoot(t)
	// Use temp dir for cross-platform compatibility
	tempDir, err := os.MkdirTemp("", "testproject")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	projectPath := tempDir
	projectHash := PathToHash(projectPath)

	sessionDir := filepath.Join(projectsRoot, projectHash)
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create session dir: %v", err)
	}

	// 创建多个会话文件
	oldSession := filepath.Join(sessionDir, "old-session.jsonl")
	newSession := filepath.Join(sessionDir, "new-session.jsonl")
	if err := os.WriteFile(oldSession, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write old session: %v", err)
	}
	if err := os.WriteFile(newSession, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write new session: %v", err)
	}
	if err := os.Chtimes(oldSession, testutil.TimeFromUnix(1000), testutil.TimeFromUnix(1000)); err != nil {
		t.Fatalf("failed to set old session times: %v", err)
	}
	if err := os.Chtimes(newSession, testutil.TimeFromUnix(2000), testutil.TimeFromUnix(2000)); err != nil {
		t.Fatalf("failed to set new session times: %v", err)
	}

	locator := NewSessionLocator()
	path, err := locator.FromProjectPath(projectPath)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if path != newSession {
		t.Errorf("Expected newest session %s, got %s", newSession, path)
	}
}

func TestFromProjectPath_NoSessions(t *testing.T) {
	setupProjectsRoot(t)
	locator := NewSessionLocator()
	_, err := locator.FromProjectPath("/nonexistent/project")

	if err == nil {
		t.Error("Expected error for project with no sessions")
	}
}

func TestFromProjectPath_CodexSessionsFallback(t *testing.T) {
	// The non-hashed Codex sessions content-scan fallback has been removed to prevent
	// O(n×file_size) hangs. Codex project sessions are now looked up via the explicit
	// provider path (provider="codex") rather than content-scanning all JSONL files.
	t.Setenv(projectsRootEnv, "")
	home := t.TempDir()
	codexHome := filepath.Join(t.TempDir(), "codex-home")
	t.Setenv("HOME", home)
	t.Setenv(codexHomeEnv, codexHome)
	projectPath := t.TempDir()

	sessionDir := filepath.Join(codexHome, "sessions", "nested")
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create Codex sessions dir: %v", err)
	}
	oldSession := filepath.Join(sessionDir, "old.jsonl")
	newSession := filepath.Join(sessionDir, "new.jsonl")
	if err := os.WriteFile(oldSession, []byte(`{"cwd":"`+projectPath+`"}`), 0644); err != nil {
		t.Fatalf("failed to write old session: %v", err)
	}
	if err := os.WriteFile(newSession, []byte(`{"cwd":"`+projectPath+`"}`), 0644); err != nil {
		t.Fatalf("failed to write new session: %v", err)
	}
	if err := os.Chtimes(oldSession, testutil.TimeFromUnix(1000), testutil.TimeFromUnix(1000)); err != nil {
		t.Fatalf("failed to set old session times: %v", err)
	}
	if err := os.Chtimes(newSession, testutil.TimeFromUnix(2000), testutil.TimeFromUnix(2000)); err != nil {
		t.Fatalf("failed to set new session times: %v", err)
	}

	locator := NewSessionLocator()
	// The content-scan fallback is removed; without a hashed Claude session dir,
	// FromProjectPath returns an error even if matching Codex JSONL files exist.
	// Use provider="codex" via the analysis service to query Codex sessions.
	_, err := locator.FromProjectPath(projectPath)
	if err == nil {
		t.Fatal("Expected error after content-scan fallback removal, but got success")
	}
}

func TestFromProjectPath_CodexSessionsFallbackIgnoresMessageMentions(t *testing.T) {
	// The non-hashed Codex sessions content-scan fallback has been removed.
	// This test verifies that FromProjectPath returns an error without scanning
	// Codex JSONL content when no hashed Claude session directory exists.
	t.Setenv(projectsRootEnv, "")
	home := t.TempDir()
	codexHome := filepath.Join(t.TempDir(), "codex-home")
	t.Setenv("HOME", home)
	t.Setenv(codexHomeEnv, codexHome)
	projectPath := t.TempDir()
	otherProject := t.TempDir()

	sessionDir := filepath.Join(codexHome, "sessions", "nested")
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create Codex sessions dir: %v", err)
	}
	mentionOnly := filepath.Join(sessionDir, "mention-only.jsonl")
	matching := filepath.Join(sessionDir, "matching.jsonl")
	if err := os.WriteFile(mentionOnly, []byte(`{"cwd":"`+otherProject+`","message":{"content":"please inspect `+projectPath+`"}}`), 0644); err != nil {
		t.Fatalf("failed to write mention-only session: %v", err)
	}
	if err := os.WriteFile(matching, []byte(`{"payload":{"cwd":"`+projectPath+`"}}`), 0644); err != nil {
		t.Fatalf("failed to write matching session: %v", err)
	}
	if err := os.Chtimes(mentionOnly, testutil.TimeFromUnix(3000), testutil.TimeFromUnix(3000)); err != nil {
		t.Fatalf("failed to set mention-only times: %v", err)
	}
	if err := os.Chtimes(matching, testutil.TimeFromUnix(1000), testutil.TimeFromUnix(1000)); err != nil {
		t.Fatalf("failed to set matching times: %v", err)
	}

	locator := NewSessionLocator()
	// After removing the content-scan fallback, no Codex session will be found
	// via FromProjectPath; users should use provider="codex" via analysis service.
	_, err := locator.FromProjectPath(projectPath)
	if err == nil {
		t.Fatal("Expected error after content-scan fallback removal, but got success")
	}
}

func TestFromProjectPath_RelativePath(t *testing.T) {
	// Test that relative paths like "." are resolved to absolute paths
	projectsRoot := setupProjectsRoot(t)

	// Get current working directory
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get cwd: %v", err)
	}

	// Create session directory for current working directory
	projectHash := PathToHash(cwd)
	sessionDir := filepath.Join(projectsRoot, projectHash)
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create session dir: %v", err)
	}

	// Create a test session file
	testSession := filepath.Join(sessionDir, "test-session.jsonl")
	if err := os.WriteFile(testSession, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write test session: %v", err)
	}

	locator := NewSessionLocator()

	// Test with relative path "."
	pathFromRelative, err := locator.FromProjectPath(".")
	if err != nil {
		t.Fatalf("Expected no error with relative path '.', got: %v", err)
	}

	// Test with absolute path
	pathFromAbsolute, err := locator.FromProjectPath(cwd)
	if err != nil {
		t.Fatalf("Expected no error with absolute path, got: %v", err)
	}

	// Both should return the same session file
	if pathFromRelative != pathFromAbsolute {
		t.Errorf("Relative path '.' and absolute path should resolve to same session.\nGot: %s\nExpected: %s",
			pathFromRelative, pathFromAbsolute)
	}

	if pathFromRelative != testSession {
		t.Errorf("Expected session %s, got %s", testSession, pathFromRelative)
	}
}

func TestAllSessionsFromProject_Success(t *testing.T) {
	// Test that AllSessionsFromProject returns all session files for a project
	projectsRoot := setupProjectsRoot(t)
	// Use temp dir for cross-platform compatibility
	tempDir, err := os.MkdirTemp("", "testproject")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	projectPath := tempDir
	projectHash := PathToHash(projectPath)

	sessionDir := filepath.Join(projectsRoot, projectHash)
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create session dir: %v", err)
	}

	// Create multiple session files
	session1 := filepath.Join(sessionDir, "session-1.jsonl")
	session2 := filepath.Join(sessionDir, "session-2.jsonl")
	session3 := filepath.Join(sessionDir, "session-3.jsonl")
	if err := os.WriteFile(session1, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write session1: %v", err)
	}
	if err := os.WriteFile(session2, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write session2: %v", err)
	}
	if err := os.WriteFile(session3, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write session3: %v", err)
	}

	locator := NewSessionLocator()
	sessions, err := locator.AllSessionsFromProject(projectPath)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(sessions) != 3 {
		t.Errorf("Expected 3 sessions, got %d", len(sessions))
	}

	// Verify all sessions are returned
	sessionMap := make(map[string]bool)
	for _, s := range sessions {
		sessionMap[s] = true
	}

	if !sessionMap[session1] {
		t.Errorf("Expected to find session1: %s", session1)
	}
	if !sessionMap[session2] {
		t.Errorf("Expected to find session2: %s", session2)
	}
	if !sessionMap[session3] {
		t.Errorf("Expected to find session3: %s", session3)
	}
}

func TestAllSessionsFromProject_NoSessions(t *testing.T) {
	setupProjectsRoot(t)
	locator := NewSessionLocator()
	sessions, err := locator.AllSessionsFromProject("/nonexistent/project")

	if err == nil {
		t.Error("Expected error for project with no sessions")
	}

	if sessions != nil {
		t.Errorf("Expected nil sessions on error, got: %v", sessions)
	}
}

func TestSessionsFromProject_NoHashedSessions_ReturnsImmediately(t *testing.T) {
	// Set META_CC_PROJECTS_ROOT to a temp dir with no hashed subdir matching the probe path
	projectsRoot := t.TempDir()
	t.Setenv(projectsRootEnv, projectsRoot)
	t.Setenv("HOME", t.TempDir())

	// Set Codex root to a temp dir with 50 synthetic .jsonl files x 10 lines each
	// so findProjectJSONLFilesRecursive would take noticeable time if called
	codexHome := t.TempDir()
	t.Setenv(codexHomeEnv, codexHome)
	codexSessionsDir := filepath.Join(codexHome, "sessions")
	if err := os.MkdirAll(codexSessionsDir, 0755); err != nil {
		t.Fatalf("failed to create codex sessions dir: %v", err)
	}
	// Create 50 synthetic .jsonl files x 10 lines each
	syntheticContent := []byte(`{"cwd":"/some/other/project","type":"user"}` + "\n" +
		`{"cwd":"/some/other/project","type":"assistant"}` + "\n" +
		`{"cwd":"/some/other/project","type":"user"}` + "\n" +
		`{"cwd":"/some/other/project","type":"assistant"}` + "\n" +
		`{"cwd":"/some/other/project","type":"user"}` + "\n" +
		`{"cwd":"/some/other/project","type":"assistant"}` + "\n" +
		`{"cwd":"/some/other/project","type":"user"}` + "\n" +
		`{"cwd":"/some/other/project","type":"assistant"}` + "\n" +
		`{"cwd":"/some/other/project","type":"user"}` + "\n" +
		`{"cwd":"/some/other/project","type":"assistant"}` + "\n")
	for i := 0; i < 50; i++ {
		fname := filepath.Join(codexSessionsDir, fmt.Sprintf("synthetic-%d.jsonl", i))
		if err := os.WriteFile(fname, syntheticContent, 0644); err != nil {
			t.Fatalf("failed to write synthetic file: %v", err)
		}
	}

	// Use a project path that is not in any JSONL file and not in projectsRoot
	noSessionPath := t.TempDir()

	locator := NewSessionLocator()

	start := time.Now()
	_, err := locator.AllSessionsFromProject(noSessionPath)
	elapsed := time.Since(start)

	// Must return an error (no sessions found)
	if err == nil {
		t.Error("Expected error for project with no sessions")
	}
	// Must complete in under 200ms (fallback not called)
	if elapsed >= 200*time.Millisecond {
		t.Errorf("AllSessionsFromProject took %v, expected < 200ms (fallback must not be called)", elapsed)
	}
}

func TestAllSessionsFromProject_RelativePath(t *testing.T) {
	// Test that relative paths are resolved to absolute paths
	projectsRoot := setupProjectsRoot(t)
	cwd, _ := os.Getwd()

	projectHash := PathToHash(cwd)
	sessionDir := filepath.Join(projectsRoot, projectHash)
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create session dir: %v", err)
	}

	// Create test sessions
	session1 := filepath.Join(sessionDir, "test1.jsonl")
	session2 := filepath.Join(sessionDir, "test2.jsonl")
	if err := os.WriteFile(session1, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write session1: %v", err)
	}
	if err := os.WriteFile(session2, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write session2: %v", err)
	}

	locator := NewSessionLocator()

	// Test with relative path "."
	sessionsFromRelative, err := locator.AllSessionsFromProject(".")
	if err != nil {
		t.Fatalf("Expected no error with relative path, got: %v", err)
	}

	// Test with absolute path
	sessionsFromAbsolute, err := locator.AllSessionsFromProject(cwd)
	if err != nil {
		t.Fatalf("Expected no error with absolute path, got: %v", err)
	}

	// Both should return the same sessions
	if len(sessionsFromRelative) != len(sessionsFromAbsolute) {
		t.Errorf("Relative and absolute paths should return same number of sessions. Got %d vs %d",
			len(sessionsFromRelative), len(sessionsFromAbsolute))
	}

	if len(sessionsFromRelative) != 2 {
		t.Errorf("Expected 2 sessions, got %d", len(sessionsFromRelative))
	}
}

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

func requireSameSet(t *testing.T, label string, got, want []string) {
	t.Helper()
	gotSet := make(map[string]bool, len(got))
	for _, f := range got {
		gotSet[f] = true
	}
	wantSet := make(map[string]bool, len(want))
	for _, f := range want {
		wantSet[f] = true
	}
	for f := range wantSet {
		if !gotSet[f] {
			t.Errorf("%s: missing %s (got %v)", label, f, got)
		}
	}
	for f := range gotSet {
		if !wantSet[f] {
			t.Errorf("%s: unexpected %s (got %v)", label, f, got)
		}
	}
}

// TestSubagentEnumeration_IncludesWorkflowAgentsExcludesJournalAndMeta is the
// enumeration half of gap-workflow-subagent-transcripts-unenumerated-and-
// unrecognized: subagents/workflows/<run>/agent-*.jsonl is part of the corpus,
// while journal.jsonl (a .jsonl result index in the very same directory) and
// agent-*.meta.json (metadata, at both depths) are not.
func TestSubagentEnumeration_IncludesWorkflowAgentsExcludesJournalAndMeta(t *testing.T) {
	projectsRoot := setupProjectsRoot(t)
	projectPath, sessionDir, directFile, workflowFile, journalFile, toolResultsFile := seedWorkflowSubagentProject(t, projectsRoot)

	sessionUUIDDir := filepath.Dir(filepath.Dir(directFile))

	subagentsDir := filepath.Join(sessionUUIDDir, SubagentDirName)
	got, err := SubagentTranscripts(subagentsDir)
	if err != nil {
		t.Fatalf("SubagentTranscripts(%s): %v", subagentsDir, err)
	}
	requireSameSet(t, "SubagentTranscripts", got, []string{directFile, workflowFile})

	under, err := SubagentTranscriptsUnder(sessionDir)
	if err != nil {
		t.Fatalf("SubagentTranscriptsUnder(%s): %v", sessionDir, err)
	}
	requireSameSet(t, "SubagentTranscriptsUnder", under, []string{directFile, workflowFile})

	for _, excluded := range []string{journalFile, toolResultsFile} {
		for _, f := range under {
			if f == excluded {
				t.Errorf("%s must not be enumerated as a subagent transcript (got %v)", excluded, under)
			}
		}
	}

	loc := NewSessionLocator()
	all, err := loc.AllTranscriptsFromProject(projectPath)
	if err != nil {
		t.Fatalf("AllTranscriptsFromProject: %v", err)
	}
	found := make(map[string]bool, len(all))
	for _, f := range all {
		found[f] = true
	}
	if !found[workflowFile] {
		t.Errorf("workflow agent %s missing from AllTranscriptsFromProject (%v)", workflowFile, all)
	}
	if found[journalFile] {
		t.Errorf("journal %s must NOT be enumerated as a transcript (%v)", journalFile, all)
	}
}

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

// TestSubagentEnumeration_UnreadableTreeIsNotZero closes the second half of AC5:
// a tree that could not be read must not produce the same value as a tree that
// was read and held nothing. The three cases are asserted together so the
// distinction itself is the thing under test, not any one branch.
func TestSubagentEnumeration_UnreadableTreeIsNotZero(t *testing.T) {
	base := t.TempDir()

	t.Run("missing directory is zero, not an error", func(t *testing.T) {
		got, err := SubagentTranscripts(filepath.Join(base, "does-not-exist"))
		if err != nil {
			t.Fatalf("a directory that does not exist must not be an error: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("expected no transcripts, got %v", got)
		}
	})

	t.Run("empty directory is zero, not an error", func(t *testing.T) {
		empty := filepath.Join(base, "empty")
		if err := os.MkdirAll(empty, 0755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		got, err := SubagentTranscripts(empty)
		if err != nil {
			t.Fatalf("an empty directory must not be an error: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("expected no transcripts, got %v", got)
		}
	})

	// A regular file where a directory was expected makes ReadDir fail
	// deterministically — including when the test runs as root, where a
	// permission-bit fixture would be silently readable.
	t.Run("unreadable tree is an error, not a zero", func(t *testing.T) {
		notADir := filepath.Join(base, "not-a-dir")
		if err := os.WriteFile(notADir, []byte("x"), 0644); err != nil {
			t.Fatalf("write: %v", err)
		}
		if _, err := SubagentTranscripts(notADir); err == nil {
			t.Error("reading a non-directory must be reported as an error, not collapsed into zero transcripts")
		}
		if _, err := SubagentTranscriptsUnder(notADir); err == nil {
			t.Error("SubagentTranscriptsUnder must report an unreadable tree, not return zero")
		}
	})

	t.Run("permission-denied directory is an error", func(t *testing.T) {
		denied := filepath.Join(base, "denied")
		if err := os.MkdirAll(filepath.Join(denied, "run"), 0755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.Chmod(denied, 0000); err != nil {
			t.Fatalf("chmod: %v", err)
		}
		t.Cleanup(func() { _ = os.Chmod(denied, 0755) })

		if _, err := os.ReadDir(denied); err == nil {
			t.Skip("permission bits do not deny reads here (running as root); covered by the non-directory case above")
		}
		if _, err := SubagentTranscripts(denied); err == nil {
			t.Error("a permission-denied directory must be reported as an error, not as zero transcripts")
		}
	})
}
