package locator

import (
	"fmt"
	"path/filepath"

	"github.com/yaleh/meta-cc/internal/locator/session"
)

// SessionDirectoryForScope returns the Claude session directory for the given
// query scope. workingDir overrides the server's current working directory when
// non-empty.
//
// scope == "session" resolves the single current session's directory; any other
// scope resolves the project's session directory (the directory holding the
// project's first/newest session file).
//
// This is the single derivation behind both discovery's GetDirectoryForScope
// and engine's GetQueryBaseDir. Those were token-identical 31-line copies that
// had drifted only in their empty-corpus error text, so the same failure
// reported two different messages depending on which path reached it
// (gap-routine-architecture-analysis-dup-directory-scope-resolver). Keeping the
// body here — in the locator root alongside ResolveWorkingDir — leaves both
// callers as thin delegates and adds no new coupling between the discovery and
// engine packages.
func SessionDirectoryForScope(scope, workingDir string) (string, error) {
	projectPath, err := ResolveWorkingDir(workingDir)
	if err != nil {
		return "", err
	}

	loc := session.NewSessionLocator()

	if scope == "session" {
		sessionFile, err := loc.FromProjectPath(projectPath)
		if err != nil {
			return "", fmt.Errorf("failed to locate current session: %w", err)
		}
		return filepath.Dir(sessionFile), nil
	}

	sessionFiles, err := loc.AllSessionsFromProject(projectPath)
	if err != nil {
		return "", fmt.Errorf("failed to locate project sessions: %w", err)
	}

	if len(sessionFiles) == 0 {
		return "", fmt.Errorf("no sessions found for project: %s", projectPath)
	}

	return filepath.Dir(sessionFiles[0]), nil
}
