package discovery

// Coverage for the CodeBuddy arm of get_session_directory (CODEBUDDY-005):
// an explicit provider="codebuddy" resolves that project's raw transcripts, and
// the provider="all" breakdown includes a codebuddy entry like every other
// provider.

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	cb "github.com/yaleh/meta-cc/internal/locator/codebuddy"
)

// isolateCodebuddyDiscovery points claude at a non-existent project root and
// returns a fresh CodeBuddy store root, so only CodeBuddy can answer.
func isolateCodebuddyDiscovery(t *testing.T) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("META_CC_PROJECTS_ROOT", filepath.Join(t.TempDir(), "missing-claude-projects"))
	root := t.TempDir()
	t.Setenv(cb.CodebuddyRootEnv, root)
	return root
}

// writeCodebuddyDiscoveryTranscript installs a minimal contract-shaped
// transcript and returns its path.
func writeCodebuddyDiscoveryTranscript(t *testing.T, root, sessionID, cwd string) string {
	t.Helper()
	dir := filepath.Join(root, "projects", cb.EncodeProjectDir(cwd))
	require.NoError(t, os.MkdirAll(dir, 0o755))
	path := filepath.Join(dir, sessionID+".jsonl")
	body := `{"type":"session-meta","id":"rec-1","sessionId":"` + sessionID + `","timestamp":1797000000000}
{"id":"rec-2","timestamp":1797000001000,"type":"message","role":"user","content":[{"type":"input_text","text":"hello"}],"sessionId":"` + sessionID + `","cwd":"` + cwd + `"}
`
	require.NoError(t, os.WriteFile(path, []byte(body), 0o644))
	return path
}

// TestBuildDirectoryResult_Codebuddy proves get_session_directory can resolve
// CodeBuddy transcripts for the requested project.
func TestBuildDirectoryResult_Codebuddy(t *testing.T) {
	root := isolateCodebuddyDiscovery(t)
	project := t.TempDir()
	transcript := writeCodebuddyDiscoveryTranscript(t, root, "sess-1", project)

	result, err := BuildDirectoryResult(context.Background(), "codebuddy", "project", project)
	require.NoError(t, err)
	require.Equal(t, "codebuddy", result["provider"])
	require.Equal(t, 1, result["file_count"])
	require.Equal(t, []string{transcript}, result["files"])
	require.Equal(t, filepath.Dir(transcript), result["directory"])
}

// TestBuildDirectoryResult_AllIncludesCodebuddy proves the all-provider
// breakdown advertises a codebuddy entry rather than omitting the provider.
func TestBuildDirectoryResult_AllIncludesCodebuddy(t *testing.T) {
	root := isolateCodebuddyDiscovery(t)
	project := t.TempDir()
	writeCodebuddyDiscoveryTranscript(t, root, "sess-1", project)

	result, err := BuildDirectoryResult(context.Background(), "all", "project", project)
	require.NoError(t, err)
	providers, ok := result["providers"].(map[string]interface{})
	require.True(t, ok, "all result must carry a per-provider breakdown")
	codebuddy, ok := providers["codebuddy"].(map[string]interface{})
	require.True(t, ok, "provider=all breakdown must include codebuddy")
	require.Equal(t, 1, codebuddy["file_count"])
}
