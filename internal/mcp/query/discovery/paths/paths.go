// Package paths owns provider-aware path and scope resolution for the Stage-1
// discovery tools: resolving the effective project path (including symlink
// resolution for Codex's raw-cwd matching), locating the Claude session
// directory for a scope, and collapsing a file list to a shared parent.
package paths

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/yaleh/meta-cc/internal/locator"
)

// ResolveProjectPath resolves the effective project path for provider-aware
// discovery: an explicit working_dir argument, absolutized, or the server's
// current working directory when none was supplied.
//
// It also resolves symlinks, because the Codex discovery path does NOT funnel
// this value through locator.PathToHash: rawfiles.SelectCodexFiles matches
// sessions with a RAW cwd comparison (providerrecords.FilterSessionsForScope).
// A symlinked alias working_dir would therefore filter every Codex session out
// and surface "no codex sessions found for project <alias>" while the physical
// path returns the corpus. Resolving to the physical form makes the two forms
// equivalent; on resolution failure the Abs'd path is kept, so a genuinely
// nonexistent path stays the existing loud, named miss.
func ResolveProjectPath(workingDir string) (string, error) {
	projectPath := workingDir
	if projectPath == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("failed to determine working directory: %w", err)
		}
		projectPath = cwd
	}
	if abs, err := filepath.Abs(projectPath); err == nil {
		projectPath = abs
	}
	if resolved, err := filepath.EvalSymlinks(projectPath); err == nil {
		return resolved, nil
	}
	return projectPath, nil
}

// GetDirectoryForScope returns the Claude session directory path for the
// given scope. workingDir overrides the server's current working directory
// when non-empty.
//
// The implementation lives in locator.SessionDirectoryForScope so this and
// engine.GetQueryBaseDir cannot drift apart (they were identical copies whose
// empty-corpus error text had already diverged).
func GetDirectoryForScope(scope, workingDir string) (string, error) {
	return locator.SessionDirectoryForScope(scope, workingDir)
}

// CommonDirectory returns the shared parent directory of paths when every
// path lives in the same directory, or nil when they diverge (Codex rollout
// files may be scattered across multiple directories, e.g. one per day).
func CommonDirectory(list []string) interface{} {
	if len(list) == 0 {
		return nil
	}
	dir := filepath.Dir(list[0])
	for _, p := range list[1:] {
		if filepath.Dir(p) != dir {
			return nil
		}
	}
	return dir
}
