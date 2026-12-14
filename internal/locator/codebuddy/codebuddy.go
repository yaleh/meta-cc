// Package codebuddy resolves the contract-confirmed on-disk locations of the
// CodeBuddy CLI session store.
//
// The store was measured in CODEBUDDY-001 and is documented in
// docs/reference/codebuddy-history-model.md and
// tests/fixtures/codebuddy/conversation-schema.json:
//
//	$HOME/.codebuddy/                       (root, overridable)
//	  projects/<encoded-cwd>/<sessionId>.jsonl
//
// There is no metadata database, so a session id alone does not name a path:
// the project directory is encoded from the session's working directory.
// This package therefore owns both spellings — ProjectDir(cwd) for a caller
// that already knows the project, and FindTranscript(id) for an exact
// session lookup that scans the projects tree.
//
// It performs path work only: it never parses transcripts. Every
// session-id-taking method validates the id first, so "../..", an absolute
// path, or any value containing a separator fails closed instead of being
// joined onto a path.
package codebuddy

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/yaleh/meta-cc/internal/locator/path"
)

// CodebuddyRootEnv overrides the CodeBuddy app-data root for tests and for
// hosts that keep the CLI state outside $HOME. It is a meta-cc convention,
// not a CodeBuddy feature (see the history-model reference).
const CodebuddyRootEnv = "META_CC_CODEBUDDY_ROOT"

const (
	codebuddyAppDataDir = ".codebuddy"
	projectsDir         = "projects"
	transcriptExt       = ".jsonl"
)

// ErrSessionNotFound reports that a lexically valid session id has no
// <id>.jsonl anywhere under projects/.
var ErrSessionNotFound = errors.New("codebuddy session not found")

// SessionIDPattern is the accepted session-id alphabet. Verified ids are
// UUID-shaped, but the pattern accepts any [A-Za-z0-9_-] identifier so a
// future id scheme does not require a locator change. It rejects path
// separators, ".", "..", spaces and every other character that could make a
// caller-supplied id address something outside projects/<project>/.
var SessionIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,127}$`)

// Locator resolves the CodeBuddy store root and the per-session transcript
// path. It carries the resolved root only.
type Locator struct {
	root string
}

// NewLocator builds a locator rooted at META_CC_CODEBUDDY_ROOT when set,
// otherwise at the measured default $HOME/.codebuddy.
func NewLocator() *Locator {
	return &Locator{root: resolveRoot()}
}

// NewLocatorAt builds a locator rooted at an explicit path. Tests use it;
// production code should prefer NewLocator so the environment override and
// the default stay in one place.
func NewLocatorAt(root string) *Locator {
	if root == "" {
		return &Locator{}
	}
	return &Locator{root: filepath.Clean(root)}
}

func resolveRoot() string {
	if root := strings.TrimSpace(os.Getenv(CodebuddyRootEnv)); root != "" {
		return filepath.Clean(root)
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(homeDir, codebuddyAppDataDir)
}

// Root returns the resolved app-data root ("" when no home directory could be
// determined).
func (l *Locator) Root() string {
	if l == nil {
		return ""
	}
	return l.root
}

// ProjectsDir returns <root>/projects, the directory holding one encoded-cwd
// subdirectory per project.
func (l *Locator) ProjectsDir() string {
	if l == nil || l.root == "" {
		return ""
	}
	return filepath.Join(l.root, projectsDir)
}

// EncodeProjectDir returns the projects/<encoded-cwd> directory NAME
// CodeBuddy uses for cwd: PathToHash's separator/colon rule with the leading
// "-" stripped (/work/example-project -> work-example-project, /tmp -> tmp).
//
// PathToHash also resolves symlinks before hashing; the history model records
// that CodeBuddy derives the name from the cwd it recorded. Callers that care
// about a symlinked corpus should pass the recorded cwd verbatim (this
// function does, through PathToHash's fallback) rather than a resolved alias.
func EncodeProjectDir(cwd string) string {
	return strings.TrimPrefix(path.PathToHash(cwd), "-")
}

// ProjectDir returns the absolute projects/<encoded-cwd> directory for cwd.
// An empty root or cwd yields "" rather than a path relative to the process
// working directory.
func (l *Locator) ProjectDir(cwd string) string {
	if l == nil || l.root == "" || cwd == "" {
		return ""
	}
	return filepath.Join(l.ProjectsDir(), EncodeProjectDir(cwd))
}

// IsValidSessionID reports whether id is an acceptable session id without
// requiring a locator instance.
func IsValidSessionID(id string) bool {
	return SessionIDPattern.MatchString(id)
}

// ValidateSessionID reports whether id is an acceptable session id. It is
// the single gate every id-taking method applies, so an id such as
// "../../etc/passwd" or "/etc/passwd" fails closed with a diagnostic rather
// than escaping the store through filepath.Join.
func (l *Locator) ValidateSessionID(id string) error {
	if id == "" {
		return fmt.Errorf("invalid codebuddy session id: empty")
	}
	if !SessionIDPattern.MatchString(id) {
		return fmt.Errorf("invalid codebuddy session id %q: must match %s (path separators, traversal and absolute paths are rejected)", id, SessionIDPattern.String())
	}
	// Defense in depth: even if the pattern is later loosened, the id must
	// not address anything outside the store. Rel is lexical, so it also
	// catches an absolute id.
	if l != nil && l.root != "" {
		joined := filepath.Join(l.ProjectsDir(), id)
		if rel, err := filepath.Rel(l.ProjectsDir(), joined); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return fmt.Errorf("invalid codebuddy session id %q: resolves outside %s", id, l.ProjectsDir())
		}
	}
	return nil
}

// TranscriptPath returns projects/<encoded-cwd>/<id>.jsonl for a caller that
// already knows the session's working directory, after validating the id.
func (l *Locator) TranscriptPath(cwd, id string) (string, error) {
	if l == nil || l.root == "" {
		return "", fmt.Errorf("codebuddy locator has no root: set %s or ensure $HOME is available", CodebuddyRootEnv)
	}
	if err := l.ValidateSessionID(id); err != nil {
		return "", err
	}
	if cwd == "" {
		return "", fmt.Errorf("codebuddy transcript path for %q: cwd is empty", id)
	}
	return filepath.Join(l.ProjectDir(cwd), id+transcriptExt), nil
}

// ListProjectDirs returns every projects/<encoded-cwd> directory, sorted. A
// missing projects directory is not an error (it means "no sessions").
func (l *Locator) ListProjectDirs() ([]string, error) {
	if l == nil || l.root == "" {
		return nil, fmt.Errorf("codebuddy locator has no root: set %s or ensure $HOME is available", CodebuddyRootEnv)
	}
	entries, err := os.ReadDir(l.ProjectsDir())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("codebuddy projects directory %s: %w", l.ProjectsDir(), err)
	}
	dirs := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, filepath.Join(l.ProjectsDir(), entry.Name()))
		}
	}
	sort.Strings(dirs)
	return dirs, nil
}

// FindTranscript returns the path of <id>.jsonl under the projects tree,
// after validating the id. Because CodeBuddy has no metadata database, this
// is the exact-session lookup: the projects tree is scanned in sorted order
// so a repeated call is deterministic. A valid id with no file yields
// ErrSessionNotFound.
func (l *Locator) FindTranscript(id string) (string, error) {
	if l == nil || l.root == "" {
		return "", fmt.Errorf("codebuddy locator has no root: set %s or ensure $HOME is available", CodebuddyRootEnv)
	}
	if err := l.ValidateSessionID(id); err != nil {
		return "", err
	}
	dirs, err := l.ListProjectDirs()
	if err != nil {
		return "", err
	}
	for _, dir := range dirs {
		candidate := filepath.Join(dir, id+transcriptExt)
		info, statErr := os.Stat(candidate)
		if statErr != nil {
			if os.IsNotExist(statErr) {
				continue
			}
			return "", fmt.Errorf("codebuddy transcript %s: %w", candidate, statErr)
		}
		if info.IsDir() {
			continue
		}
		return candidate, nil
	}
	return "", fmt.Errorf("%w: %q under %s", ErrSessionNotFound, id, l.ProjectsDir())
}

// Available reports whether there is any session state to read: the projects
// directory exists with at least one .jsonl transcript.
func (l *Locator) Available() bool {
	if l == nil || l.root == "" {
		return false
	}
	dirs, err := l.ListProjectDirs()
	if err != nil {
		return false
	}
	for _, dir := range dirs {
		entries, readErr := os.ReadDir(dir)
		if readErr != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() && filepath.Ext(entry.Name()) == transcriptExt {
				return true
			}
		}
	}
	return false
}
