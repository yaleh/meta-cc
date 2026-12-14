package metadata

// Coverage for the CodeBuddy arm of get_session_metadata (CODEBUDDY-005): an
// explicit provider="codebuddy" describes that project's raw transcripts with
// CodeBuddy's own schema, and the provider="all" breakdown includes it.

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	cb "github.com/yaleh/meta-cc/internal/locator/codebuddy"
)

// isolateCodebuddyMetadata points claude at a non-existent project root and
// returns a fresh CodeBuddy store root, so only CodeBuddy can answer.
func isolateCodebuddyMetadata(t *testing.T) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("META_CC_PROJECTS_ROOT", filepath.Join(t.TempDir(), "missing-claude-projects"))
	root := t.TempDir()
	t.Setenv(cb.CodebuddyRootEnv, root)
	return root
}

// writeCodebuddyMetadataTranscript installs a minimal contract-shaped
// transcript and returns its path.
func writeCodebuddyMetadataTranscript(t *testing.T, root, sessionID, cwd string) string {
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

// TestBuildMetadataResult_Codebuddy proves get_session_metadata can enumerate
// CodeBuddy transcripts for the requested project with its own schema.
func TestBuildMetadataResult_Codebuddy(t *testing.T) {
	root := isolateCodebuddyMetadata(t)
	project := t.TempDir()
	transcript := writeCodebuddyMetadataTranscript(t, root, "sess-1", project)

	result, err := BuildMetadataResult(context.Background(), "codebuddy", "project", project)
	require.NoError(t, err)
	require.Equal(t, "codebuddy", result["provider"])
	require.Equal(t, 1, result["file_count"])

	files := result["files"].([]map[string]interface{})
	require.Len(t, files, 1)
	require.Equal(t, transcript, files[0]["path"])
	require.Equal(t, "sess-1", files[0]["session_id"])
	require.Equal(t, 2, files[0]["records"])

	schema := result["jsonl_schema"].(map[string]interface{})
	require.Equal(t, "codebuddy-transcript-jsonl", schema["format"])
}

// TestBuildMetadataResult_AllIncludesCodebuddy proves the all-provider
// breakdown advertises a codebuddy entry rather than omitting the provider.
func TestBuildMetadataResult_AllIncludesCodebuddy(t *testing.T) {
	root := isolateCodebuddyMetadata(t)
	project := t.TempDir()
	writeCodebuddyMetadataTranscript(t, root, "sess-1", project)

	result, err := BuildMetadataResult(context.Background(), "all", "project", project)
	require.NoError(t, err)
	providers, ok := result["providers"].(map[string]interface{})
	require.True(t, ok, "all result must carry a per-provider breakdown")
	_, ok = providers["codebuddy"].(map[string]interface{})
	require.True(t, ok, "provider=all breakdown must include codebuddy")
}
