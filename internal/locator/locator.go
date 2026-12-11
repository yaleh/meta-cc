package locator

import (
	"fmt"

	"github.com/yaleh/meta-cc/internal/locator/session"
)

// LocateOptions 定位选项
type LocateOptions struct {
	SessionID   string // 命令行参数 --session
	ProjectPath string // 命令行参数 --project
	SessionOnly bool   // Phase 13: 强制仅分析当前会话（禁用项目级默认行为）
}

// Locate 统一的会话文件定位入口
// Phase 13: 默认使用项目级分析（--project .），除非设置 --session-only
// 按优先级尝试以下策略：
//
//  1. 命令行参数 --session
//  2. 命令行参数 --project
//  3. 默认：当前工作目录（Phase 13: 项目级默认）
//
// It is a free function rather than a SessionLocator method because the
// SessionLocator type lives in the session subpackage, which cannot import
// this package (this package imports it). It has no production callers; keeping
// it here preserves the dead API without pulling the shared working-directory
// primitive into the session package.
func Locate(l *session.SessionLocator, opts LocateOptions) (string, error) {
	// 策略1: --session 参数
	if opts.SessionID != "" {
		// DIR-033: route through FromSessionIDScoped rather than calling the
		// raw, unscoped FromSessionID directly. This code path has zero
		// production callers today (a repo-wide grep for `.Locate(` /
		// `LocateOptions{` outside tests found none — it predates the
		// current MCP-only surface), but keeping it live and unscoped would
		// leave it as a landmine for any future CLI-flag reintroduction. The
		// current working directory is used as the project boundary, since
		// Locate has no separate working_dir input of its own.
		cwd, cwdErr := ResolveWorkingDir("")
		if cwdErr != nil {
			return "", fmt.Errorf("session ID %q not found: %w", opts.SessionID, cwdErr)
		}
		path, err := l.FromSessionIDScoped(opts.SessionID, cwd)
		if err == nil {
			return path, nil
		}
		// 明确指定了 session 但找不到，直接返回错误
		return "", fmt.Errorf("session ID %q not found: %w", opts.SessionID, err)
	}

	// Phase 13: 默认使用当前工作目录作为项目路径（除非明确指定 --project）
	projectPath := opts.ProjectPath
	if projectPath == "" && !opts.SessionOnly {
		cwd, err := ResolveWorkingDir("")
		if err != nil {
			return "", fmt.Errorf("failed to get current directory: %w", err)
		}
		projectPath = cwd
	}

	if projectPath != "" {
		path, err := l.FromProjectPath(projectPath)
		if err == nil {
			return path, nil
		}
		// 明确指定了 project 但找不到，直接返回错误
		return "", fmt.Errorf("no sessions found for project %q: %w", projectPath, err)
	}

	return "", fmt.Errorf("failed to locate session file: no session specified")
}
