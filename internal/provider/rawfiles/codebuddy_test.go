package rawfiles

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/yaleh/meta-cc/internal/conversation"
	cb "github.com/yaleh/meta-cc/internal/locator/codebuddy"
)

// codebuddyTranscript builds the minimal contract-shaped transcript the
// CodeBuddy provider needs to derive a session: a numeric-timestamp record and
// one message carrying the recorded cwd.
func codebuddyTranscript(cwd string) string {
	return `{"type":"session-meta","id":"rec-1","sessionId":"sess","timestamp":1797000000000}
{"id":"rec-2","timestamp":1797000001000,"type":"message","role":"user","content":[{"type":"input_text","text":"hello from codebuddy"}],"sessionId":"sess","cwd":"` + cwd + `"}
`
}

// installCodebuddyTranscript writes a transcript at the contract path
// projects/<encoded-cwd>/<id>.jsonl under root and returns its absolute path.
func installCodebuddyTranscript(t *testing.T, root, id, cwd, body string) string {
	t.Helper()
	dir := filepath.Join(root, "projects", cb.EncodeProjectDir(cwd))
	require.NoError(t, os.MkdirAll(dir, 0o755))
	path := filepath.Join(dir, id+".jsonl")
	require.NoError(t, os.WriteFile(path, []byte(body), 0o644))
	return path
}

// TestNewRegistryRegistersCodebuddy pins the single registry construction
// point every query/discovery surface shares: a codebuddy provider must be
// resolvable by ID, otherwise provider="codebuddy" is rejected (or silently
// empty) everywhere downstream.
func TestNewRegistryRegistersCodebuddy(t *testing.T) {
	registry := NewRegistry(t.TempDir())
	providers := registry.Providers([]conversation.ProviderID{conversation.ProviderCodebuddy})
	require.Len(t, providers, 1, "NewRegistry must register the codebuddy provider")
	require.Equal(t, conversation.ProviderCodebuddy, providers[0].ID())
}

// TestSelectCodebuddyFiles_ReturnsTranscriptPath is the positive arm: a
// session recorded for the requested project resolves to its raw transcript
// file with the provider/session identity attached.
func TestSelectCodebuddyFiles_ReturnsTranscriptPath(t *testing.T) {
	root := t.TempDir()
	t.Setenv(cb.CodebuddyRootEnv, root)
	projectPath := t.TempDir()
	transcript := installCodebuddyTranscript(t, root, "sess-1", projectPath, codebuddyTranscript(projectPath))

	registry := NewRegistry(projectPath)
	files, err := SelectCodebuddyFiles(context.Background(), registry, "project", projectPath)
	require.NoError(t, err)
	require.Len(t, files, 1)
	require.Equal(t, transcript, files[0].Path)
	require.Equal(t, conversation.ProviderCodebuddy, files[0].Provider)
	require.Equal(t, "sess-1", files[0].SessionID)
}

// TestSelectCodebuddyFiles_UnavailableProvider_FailsClosed proves the selector
// does not mistake "no CodeBuddy install here" for "no sessions match": an
// empty root fails closed with an actionable error naming the override.
func TestSelectCodebuddyFiles_UnavailableProvider_FailsClosed(t *testing.T) {
	t.Setenv(cb.CodebuddyRootEnv, t.TempDir())

	projectPath := t.TempDir()
	registry := NewRegistry(projectPath)
	_, err := SelectCodebuddyFiles(context.Background(), registry, "project", projectPath)
	require.Error(t, err)
	require.Contains(t, err.Error(), "codebuddy provider unavailable")
	require.Contains(t, err.Error(), cb.CodebuddyRootEnv)
}

// TestSelectCodebuddyFiles_NoMatchingSessions_FailsClosed proves a project
// with no CodeBuddy sessions is reported, not returned as an empty success
// that could be mistaken for "CodeBuddy has no data".
func TestSelectCodebuddyFiles_NoMatchingSessions_FailsClosed(t *testing.T) {
	root := t.TempDir()
	t.Setenv(cb.CodebuddyRootEnv, root)
	otherProject := t.TempDir()
	installCodebuddyTranscript(t, root, "sess-other", otherProject, codebuddyTranscript(otherProject))

	queryProject := t.TempDir()
	registry := NewRegistry(queryProject)
	_, err := SelectCodebuddyFiles(context.Background(), registry, "project", queryProject)
	require.Error(t, err)
	require.Contains(t, err.Error(), "no codebuddy sessions found")
}

// TestSelectCodebuddyFiles_ExcludesOtherProjectSessions is the boundary arm:
// two projects share one CodeBuddy store, and a lookup for project A must
// resolve only A's transcript even though B's session is newer and would win a
// global "most recent" sort.
func TestSelectCodebuddyFiles_ExcludesOtherProjectSessions(t *testing.T) {
	root := t.TempDir()
	t.Setenv(cb.CodebuddyRootEnv, root)
	projectA := t.TempDir()
	projectB := t.TempDir()

	transcriptA := installCodebuddyTranscript(t, root, "sess-a", projectA, codebuddyTranscript(projectA))
	installCodebuddyTranscript(t, root, "sess-b", projectB, codebuddyTranscript(projectB))

	registry := NewRegistry(projectA)
	files, err := SelectCodebuddyFiles(context.Background(), registry, "session", projectA)
	require.NoError(t, err)
	require.Len(t, files, 1, "a session-scope lookup must stay inside the requested project")
	require.Equal(t, "sess-a", files[0].SessionID)
	require.Equal(t, transcriptA, files[0].Path)
}

// unknownCWDTranscript is a transcript that never records a cwd, which the
// provider (correctly) keeps as "unknown" rather than guessing.
func unknownCWDTranscript() string {
	return `{"type":"session-meta","id":"rec-1","sessionId":"sess-nocwd","timestamp":1797000000000}
{"id":"rec-2","timestamp":1797000001000,"type":"message","role":"user","content":[{"type":"input_text","text":"anonymous"}],"sessionId":"sess-nocwd"}
`
}

// TestSelectCodebuddyFiles_UnknownCWDIsNotAdmittedIntoAProject proves the
// host-global store cannot leak a transcript that lacks any recorded cwd into a
// project-scoped selection: it cannot be attributed, so it is excluded while
// the project's own attributable session still resolves.
func TestSelectCodebuddyFiles_UnknownCWDIsNotAdmittedIntoAProject(t *testing.T) {
	root := t.TempDir()
	t.Setenv(cb.CodebuddyRootEnv, root)
	project := t.TempDir()
	otherProject := t.TempDir()

	transcript := installCodebuddyTranscript(t, root, "sess-ok", project, codebuddyTranscript(project))
	installCodebuddyTranscript(t, root, "sess-nocwd", otherProject, unknownCWDTranscript())

	registry := NewRegistry(project)
	files, err := SelectCodebuddyFiles(context.Background(), registry, "project", project)
	require.NoError(t, err)
	require.Len(t, files, 1, "an unattributable transcript must not join a project-scoped result")
	require.Equal(t, "sess-ok", files[0].SessionID)
	require.Equal(t, transcript, files[0].Path)
}

// TestSelectCodebuddyFiles_OnlyUnknownCWDFailsClosed proves a store whose only
// CodeBuddy session is unattributable is reported as "no sessions for this
// project" rather than returning that foreign transcript.
func TestSelectCodebuddyFiles_OnlyUnknownCWDFailsClosed(t *testing.T) {
	root := t.TempDir()
	t.Setenv(cb.CodebuddyRootEnv, root)
	otherProject := t.TempDir()
	installCodebuddyTranscript(t, root, "sess-nocwd", otherProject, unknownCWDTranscript())

	project := t.TempDir()
	registry := NewRegistry(project)
	_, err := SelectCodebuddyFiles(context.Background(), registry, "project", project)
	require.Error(t, err)
	require.Contains(t, err.Error(), "no codebuddy sessions found")
}
