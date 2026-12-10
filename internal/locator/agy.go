package locator

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// AgyRootEnv overrides the agy application-data root for tests and for hosts
// that keep the agy CLI state somewhere other than the default location.
const AgyRootEnv = "META_CC_AGY_ROOT"

// agyAppDataDir is the CLI app-data directory name observed in the verified
// session-store contract (tests/fixtures/agy/conversation-schema.json):
// $HOME/.gemini/<agyAppDataDir>.
const agyAppDataDir = "antigravity-cli"

// agySessionIDPattern is the accepted session-id alphabet. It intentionally
// rejects path separators, "..", spaces and every other character that could
// make a caller-supplied id address something outside the contract-confirmed
// conversations/<id>.db / brain/<id>/ layout. Verified contract ids are
// UUID-shaped, but the pattern accepts any [A-Za-z0-9_-] identifier so a
// future agy id scheme does not require a locator change.
var agySessionIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,127}$`)

// AgyLocator resolves the contract-confirmed on-disk locations of the agy
// session store. It performs path work only — it never parses transcripts or
// reads SQLite, which is the agy provider's job. Every session-id-taking
// method validates the id first, so an id that could escape the store is
// rejected rather than silently joined onto a path.
type AgyLocator struct {
	root string
}

// NewAgyLocator builds a locator rooted at META_CC_AGY_ROOT when set,
// otherwise at the verified default $HOME/.gemini/antigravity-cli.
func NewAgyLocator() *AgyLocator {
	return &AgyLocator{root: resolveAgyRoot()}
}

// NewAgyLocatorAt builds a locator rooted at an explicit path. Tests use it;
// production code should prefer NewAgyLocator so the environment override
// and default stay in one place.
func NewAgyLocatorAt(root string) *AgyLocator {
	if root == "" {
		return &AgyLocator{}
	}
	return &AgyLocator{root: filepath.Clean(root)}
}

func resolveAgyRoot() string {
	if root := strings.TrimSpace(os.Getenv(AgyRootEnv)); root != "" {
		return filepath.Clean(root)
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(homeDir, ".gemini", agyAppDataDir)
}

// Root returns the resolved agy app-data root ("" when no home directory
// could be determined).
func (l *AgyLocator) Root() string {
	if l == nil {
		return ""
	}
	return l.root
}

// SummariesDB returns the contract-confirmed searchable summaries database.
func (l *AgyLocator) SummariesDB() string {
	if l == nil || l.root == "" {
		return ""
	}
	return filepath.Join(l.root, "conversation_summaries.db")
}

// ConversationsDir returns the directory holding one <conversation_id>.db per
// conversation.
func (l *AgyLocator) ConversationsDir() string {
	if l == nil || l.root == "" {
		return ""
	}
	return filepath.Join(l.root, "conversations")
}

// BrainDir returns the root of the per-conversation brain/log tree.
func (l *AgyLocator) BrainDir() string {
	if l == nil || l.root == "" {
		return ""
	}
	return filepath.Join(l.root, "brain")
}

// IsValidAgySessionID reports whether id is an acceptable agy conversation
// id without requiring a locator instance (the summaries reader uses it to
// reject an unsafe id before it is ever joined onto a path).
func IsValidAgySessionID(id string) bool {
	return agySessionIDPattern.MatchString(id)
}

// ValidateSessionID reports whether id is an acceptable agy conversation id.
// It is the single gate every id-taking locator method applies, so an id such
// as "../../etc/passwd" or "/etc/passwd" fails closed with a diagnostic
// rather than escaping the store through filepath.Join.
func (l *AgyLocator) ValidateSessionID(id string) error {
	if id == "" {
		return fmt.Errorf("invalid agy session id: empty")
	}
	if !agySessionIDPattern.MatchString(id) {
		return fmt.Errorf("invalid agy session id %q: must match %s (path separators, traversal and absolute paths are rejected)", id, agySessionIDPattern.String())
	}
	return nil
}

// ConversationDB returns the contract-confirmed per-conversation SQLite path
// for id, after validating the id.
func (l *AgyLocator) ConversationDB(id string) (string, error) {
	if err := l.validateRootAndID(id); err != nil {
		return "", err
	}
	return filepath.Join(l.ConversationsDir(), id+".db"), nil
}

// TranscriptPath returns the contract-confirmed compact transcript path for
// id, after validating the id.
func (l *AgyLocator) TranscriptPath(id string) (string, error) {
	return l.brainFile(id, "transcript.jsonl")
}

// TranscriptFullPath returns the untruncated transcript path for id, after
// validating the id.
func (l *AgyLocator) TranscriptFullPath(id string) (string, error) {
	return l.brainFile(id, "transcript_full.jsonl")
}

func (l *AgyLocator) brainFile(id, name string) (string, error) {
	if err := l.validateRootAndID(id); err != nil {
		return "", err
	}
	return filepath.Join(l.BrainDir(), id, ".system_generated", "logs", name), nil
}

func (l *AgyLocator) validateRootAndID(id string) error {
	if l == nil || l.root == "" {
		return fmt.Errorf("agy locator has no root: set %s or ensure $HOME is available", AgyRootEnv)
	}
	if err := l.ValidateSessionID(id); err != nil {
		return err
	}
	// Defense in depth: every constructed path must stay inside the root even
	// if the pattern is later loosened. Rel is lexical, so it also catches an
	// id that is itself an absolute path.
	if rel, err := filepath.Rel(l.root, filepath.Join(l.root, id)); err != nil || strings.HasPrefix(rel, "..") {
		return fmt.Errorf("invalid agy session id %q: resolves outside %s", id, l.root)
	}
	return nil
}

// Available reports whether there is any contract-confirmed agy session state
// to read: a summaries database or at least one conversation entry.
func (l *AgyLocator) Available() bool {
	if l == nil || l.root == "" {
		return false
	}
	if info, err := os.Stat(l.SummariesDB()); err == nil && !info.IsDir() {
		return true
	}
	ids, err := l.ListSessionIDs()
	return err == nil && len(ids) > 0
}

// ListSessionIDs enumerates the conversation ids the contract names as
// session locations: <conversations>/<id>.db files and <brain>/<id>
// directories that carry a transcript. The union is returned sorted and
// de-duplicated. An unreadable directory fails closed with a diagnostic
// instead of silently reporting "no sessions".
func (l *AgyLocator) ListSessionIDs() ([]string, error) {
	if l == nil || l.root == "" {
		return nil, fmt.Errorf("agy locator has no root: set %s or ensure $HOME is available", AgyRootEnv)
	}

	seen := make(map[string]struct{})
	add := func(id string) {
		if agySessionIDPattern.MatchString(id) {
			seen[id] = struct{}{}
		}
	}

	entries, err := os.ReadDir(l.ConversationsDir())
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("agy conversations directory %s: %w", l.ConversationsDir(), err)
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".db" {
			continue
		}
		add(strings.TrimSuffix(entry.Name(), ".db"))
	}

	brainEntries, err := os.ReadDir(l.BrainDir())
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("agy brain directory %s: %w", l.BrainDir(), err)
	}
	for _, entry := range brainEntries {
		if !entry.IsDir() {
			continue
		}
		id := entry.Name()
		transcript, pathErr := l.TranscriptPath(id)
		if pathErr != nil {
			continue
		}
		if _, statErr := os.Stat(transcript); statErr == nil {
			add(id)
		}
	}

	ids := make([]string, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids, nil
}

// WorkspaceCWD returns the first workspace file:// URI parsed from the
// summaries row's workspace_uris JSON array, which the verified contract
// records as the launch directory. It is the project-boundary value the
// provider compares against a requested working directory.
func (l *AgyLocator) WorkspaceCWD(workspaceURIs string) string {
	return ParseAgyWorkspaceURI(workspaceURIs)
}

// ParseAgyWorkspaceURI returns the local filesystem path of the first
// file:// URI in the contract's workspace_uris JSON array. An empty or
// unparseable value yields "" (unknown boundary), which callers treat as
// "not constrained" rather than as a match against the root.
func ParseAgyWorkspaceURI(workspaceURIs string) string {
	if strings.TrimSpace(workspaceURIs) == "" {
		return ""
	}
	var uris []string
	if err := json.Unmarshal([]byte(workspaceURIs), &uris); err != nil {
		return ""
	}
	for _, raw := range uris {
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Scheme != "file" || parsed.Path == "" {
			continue
		}
		return filepath.Clean(parsed.Path)
	}
	return ""
}
