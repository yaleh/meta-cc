package locator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yaleh/meta-cc/internal/locator/internal/locatortest"
	"github.com/yaleh/meta-cc/internal/locator/path"
	"github.com/yaleh/meta-cc/internal/locator/session"
)

func TestLocate_WithSessionID(t *testing.T) {
	// 准备测试环境
	// DIR-033: Locate's --session path now goes through FromSessionIDScoped,
	// which enforces the cwd boundary (Locate has no separate working_dir
	// input, so it uses os.Getwd()). The session must therefore live under
	// the *actual* test process cwd's project hash, not an arbitrary one.
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get cwd: %v", err)
	}
	projectsRoot := locatortest.SetupProjectsRoot(t)
	projectHash := path.PathToHash(cwd)
	sessionID := "test-session-123"

	sessionDir := filepath.Join(projectsRoot, projectHash)
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create dir: %v", err)
	}
	sessionFile := filepath.Join(sessionDir, sessionID+".jsonl")
	if err := os.WriteFile(sessionFile, []byte(`{"test":"data"}`), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	locator := session.NewSessionLocator()
	opts := LocateOptions{
		SessionID: sessionID,
	}

	path, err := Locate(locator, opts)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if path != sessionFile {
		t.Errorf("Expected path %s, got %s", sessionFile, path)
	}
}

func TestLocate_SessionIDNotFound(t *testing.T) {
	locatortest.SetupProjectsRoot(t)
	locator := session.NewSessionLocator()
	opts := LocateOptions{
		SessionID: "nonexistent-session-id",
	}

	_, err := Locate(locator, opts)
	if err == nil {
		t.Error("Expected error for nonexistent session ID")
	}
}

func TestLocate_WithProjectPath(t *testing.T) {
	// 准备测试环境
	projectsRoot := locatortest.SetupProjectsRoot(t)
	// Use temp dir for cross-platform compatibility
	tempDir, err := os.MkdirTemp("", "testproject")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	testProjectPath := tempDir
	projectHash := path.PathToHash(testProjectPath)

	sessionDir := filepath.Join(projectsRoot, projectHash)
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create dir: %v", err)
	}
	sessionFile := filepath.Join(sessionDir, "session-abc.jsonl")
	if err := os.WriteFile(sessionFile, []byte(`{"test":"data"}`), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	locator := session.NewSessionLocator()
	opts := LocateOptions{
		ProjectPath: testProjectPath,
	}

	path, err := Locate(locator, opts)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if path != sessionFile {
		t.Errorf("Expected path %s, got %s", sessionFile, path)
	}
}

func TestLocate_ProjectPathNotFound(t *testing.T) {
	locatortest.SetupProjectsRoot(t)
	locator := session.NewSessionLocator()
	opts := LocateOptions{
		ProjectPath: "/nonexistent/project/path",
	}

	_, err := Locate(locator, opts)
	if err == nil {
		t.Error("Expected error for nonexistent project path")
	}
}

func TestLocate_DefaultCWD(t *testing.T) {
	// 准备测试环境：使用当前工作目录
	cwd, _ := os.Getwd()
	projectsRoot := locatortest.SetupProjectsRoot(t)
	projectHash := path.PathToHash(cwd)

	sessionDir := filepath.Join(projectsRoot, projectHash)
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create dir: %v", err)
	}
	sessionFile := filepath.Join(sessionDir, "default-session.jsonl")
	if err := os.WriteFile(sessionFile, []byte(`{"test":"data"}`), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	locator := session.NewSessionLocator()
	opts := LocateOptions{}

	path, err := Locate(locator, opts)
	if err != nil {
		t.Fatalf("Expected no error with default CWD, got: %v", err)
	}

	if path != sessionFile {
		t.Errorf("Expected path %s, got %s", sessionFile, path)
	}
}

func TestLocate_SessionOnlyMode(t *testing.T) {
	locatortest.SetupProjectsRoot(t)
	locator := session.NewSessionLocator()
	opts := LocateOptions{
		SessionOnly: true,
	}

	// 在 session-only 模式下，如果没有环境变量或其他参数，应该失败
	_, err := Locate(locator, opts)
	if err == nil {
		t.Error("Expected error in session-only mode without session ID or env vars")
	}
}

func TestLocate_WithEnvVars(t *testing.T) {
	// Test that environment variables are no longer used
	// 准备测试环境
	projectsRoot := locatortest.SetupProjectsRoot(t)
	sessionID := "env-session-123"
	projectHash := "-test-env-project"

	sessionDir := filepath.Join(projectsRoot, projectHash)
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create dir: %v", err)
	}
	sessionFile := filepath.Join(sessionDir, sessionID+".jsonl")
	if err := os.WriteFile(sessionFile, []byte(`{"test":"data"}`), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	// 设置环境变量（应该被忽略）
	os.Setenv("CC_SESSION_ID", sessionID)
	os.Setenv("CC_PROJECT_HASH", projectHash)
	defer os.Unsetenv("CC_SESSION_ID")
	defer os.Unsetenv("CC_PROJECT_HASH")

	locator := session.NewSessionLocator()
	opts := LocateOptions{
		SessionOnly: true,
	}

	// Environment variables should no longer work
	_, err := Locate(locator, opts)
	if err == nil {
		t.Error("Expected error when env vars set but not used (session-only mode without explicit session ID)")
	}
}

func TestLocate_EnvVarsIgnoredInProjectMode(t *testing.T) {
	// 设置环境变量（应该被忽略）
	os.Setenv("CC_SESSION_ID", "should-be-ignored")
	defer os.Unsetenv("CC_SESSION_ID")

	// 准备项目路径的会话
	projectsRoot := locatortest.SetupProjectsRoot(t)
	// Use temp dir for cross-platform compatibility
	tempDir, err := os.MkdirTemp("", "testproject")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	testProjectPath := tempDir
	projectHash := path.PathToHash(testProjectPath)

	sessionDir := filepath.Join(projectsRoot, projectHash)
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create dir: %v", err)
	}
	sessionFile := filepath.Join(sessionDir, "project-session.jsonl")
	if err := os.WriteFile(sessionFile, []byte(`{"test":"data"}`), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}
	defer os.RemoveAll(sessionDir)

	locator := session.NewSessionLocator()
	opts := LocateOptions{
		ProjectPath: testProjectPath,
		SessionOnly: false, // 项目模式
	}

	path, err := Locate(locator, opts)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// 应该使用项目路径的会话，而不是环境变量
	if path != sessionFile {
		t.Errorf("Expected path %s (from project), got %s", sessionFile, path)
	}
}

func TestLocate_SessionIDPriority(t *testing.T) {
	// 准备多个选项，验证 SessionID 优先级最高
	// DIR-033: as above, the session must live under the actual test
	// process cwd's project hash for FromSessionIDScoped's boundary check
	// to accept it.
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get cwd: %v", err)
	}
	projectsRoot := locatortest.SetupProjectsRoot(t)
	sessionID := "priority-test-session"
	projectHash := path.PathToHash(cwd)

	sessionDir := filepath.Join(projectsRoot, projectHash)
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatalf("failed to create dir: %v", err)
	}
	sessionFile := filepath.Join(sessionDir, sessionID+".jsonl")
	if err := os.WriteFile(sessionFile, []byte(`{"test":"data"}`), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}
	defer os.RemoveAll(sessionDir)

	// 设置环境变量（优先级更低）
	os.Setenv("CC_SESSION_ID", "env-session")
	defer os.Unsetenv("CC_SESSION_ID")

	locator := session.NewSessionLocator()
	opts := LocateOptions{
		SessionID:   sessionID,
		ProjectPath: "/some/other/path",
	}

	path, err := Locate(locator, opts)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// 应该使用 SessionID，而不是 ProjectPath 或环境变量
	if path != sessionFile {
		t.Errorf("Expected path from SessionID: %s, got %s", sessionFile, path)
	}
}

func TestLocate_Priority(t *testing.T) {
	// 测试定位策略的优先级
	// 这是一个集成测试，验证 Locate() 方法按正确顺序尝试各种策略

	// 测试1: 环境变量优先
	// 测试2: --session 参数
	// 测试3: --project 参数
	// 测试4: 自动检测（当前目录）

	// 由于需要复杂的环境准备，此测试将在集成测试中验证
	// 这里提供占位符测试，验证方法存在且签名正确
	locatortest.SetupProjectsRoot(t)
	locator := session.NewSessionLocator()

	_, err := Locate(locator, LocateOptions{SessionOnly: true})
	if err == nil {
		t.Log("Locate method exists and is callable")
	}
}
