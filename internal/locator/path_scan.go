package locator

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func findSessionFilesRecursive(rootPath, filename string) ([]string, error) {
	var matches []string
	err := filepath.WalkDir(rootPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if d.Name() == filename {
			matches = append(matches, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(matches) == 0 {
		return nil, errors.New("no matching session files")
	}
	return matches, nil
}

func formatRoot(root SessionRoot) string {
	if root.ProjectHashed {
		return fmt.Sprintf("%s=%s (project-hash)", root.Host, root.Path)
	}
	return fmt.Sprintf("%s=%s", root.Host, root.Path)
}

// PathToHash converts a project path to the hashed directory name used by Claude Code.
// Example: /home/yale/work/myproject → -home-yale-work-myproject
// Windows: C:/Users/yale/work/myproject → C--Users-yale-work-myproject
//
// Resolves symlinks for consistent hashing across platforms
// (e.g., /var → /private/var on macOS).
func PathToHash(path string) string {
	// Handle empty path edge case
	if path == "" {
		return ""
	}

	// Resolve symlinks for consistent hashing (e.g., /var -> /private/var on macOS)
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		// If resolution fails (e.g., path doesn't exist), use original path
		resolved = path
	}

	// Normalize path separators (both forward slash and backslash) to -
	// First replace backslashes (Windows paths)
	hash := strings.ReplaceAll(resolved, "\\", "-")
	// Then replace forward slashes (Unix paths and normalized Windows paths)
	hash = strings.ReplaceAll(hash, "/", "-")
	// Finally replace colons (Windows drive letters like C:)
	hash = strings.ReplaceAll(hash, ":", "-")
	return hash
}
