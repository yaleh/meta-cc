package locator

import (
	"fmt"
	"os"
	"path/filepath"
)

// ResolveWorkingDir returns the effective project directory for a request:
// the caller-supplied workingDir when non-empty, otherwise the process's
// current working directory, in absolute (filepath.Abs) form.
//
// This is the single implementation of the working_dir -> os.Getwd -> Abs
// fallback that used to be copy-pasted across the MCP query, analysis and
// provider entry points (providerquery's four call sites,
// engine.GetQueryFiles, discovery/paths.ResolveProjectPath,
// pipeline.expandProviderContext, the Claude provider's ListSessions and
// findSessionFile, querysessions, analysis.loader and the template catalog).
// Those copies had already drifted: on an os.Getwd failure most propagated
// the error, but GetQueryFiles and analysis.loader silently substituted ".",
// so the same host failure changed which project was queried depending on
// which tool handled the request. Every caller now shares this one behavior
// and this one error.
//
// It deliberately does NOT resolve symlinks. Callers that need the physical
// form (Codex raw-cwd matching, session-corpus hashing) still run their
// existing filepath.EvalSymlinks step on top of the returned path.
func ResolveWorkingDir(workingDir string) (string, error) {
	projectPath := workingDir
	if projectPath == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("failed to determine working directory: %w", err)
		}
		projectPath = cwd
	}

	abs, err := filepath.Abs(projectPath)
	if err != nil {
		return "", fmt.Errorf("failed to resolve working directory %q: %w", projectPath, err)
	}
	return abs, nil
}
