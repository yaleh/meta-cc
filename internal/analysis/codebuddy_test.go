package analysis_test

// Coverage for the CodeBuddy arm of the analysis pipeline (CODEBUDDY-005):
// analysis.Load routes every non-claude provider through the shared
// rawfiles.NewRegistry + providerrecords path, so a CodeBuddy transcript must
// be reachable end-to-end from an MCP analysis tool (get_timeline here) with no
// provider-specific branch added at the loader.

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/yaleh/meta-cc/internal/analysis"
	cb "github.com/yaleh/meta-cc/internal/locator/codebuddy"
)

// TestGetWorkPatterns_CodebuddyProviderReadsTranscripts proves the analysis
// pipeline can list/load CodeBuddy sessions for the requested project: the
// transcript's tool call surfaces in the work-pattern tool counts, which no
// other (isolated) provider could have supplied.
func TestGetWorkPatterns_CodebuddyProviderReadsTranscripts(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("META_CC_PROJECTS_ROOT", filepath.Join(t.TempDir(), "missing-claude-projects"))
	t.Setenv("META_CC_CODEX_ROOT", t.TempDir())
	t.Setenv("META_CC_AGY_ROOT", t.TempDir())
	root := t.TempDir()
	t.Setenv(cb.CodebuddyRootEnv, root)

	project := t.TempDir()
	dir := filepath.Join(root, "projects", cb.EncodeProjectDir(project))
	require.NoError(t, os.MkdirAll(dir, 0o755))
	body := `{"type":"session-meta","id":"rec-1","sessionId":"sess-1","timestamp":1797000000000}
{"id":"rec-2","timestamp":1797000001000,"type":"message","role":"user","content":[{"type":"input_text","text":"codebuddy-analysis-marker"}],"sessionId":"sess-1","cwd":"` + project + `"}
{"id":"rec-3","timestamp":1797000002000,"type":"function_call","callId":"call-1","name":"codebuddy-marker-tool","arguments":"{}","sessionId":"sess-1","cwd":"` + project + `"}
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "sess-1.jsonl"), []byte(body), 0o644))

	out, err := analysis.New().GetWorkPatterns(map[string]interface{}{
		"provider":    "codebuddy",
		"working_dir": project,
		"scope":       "project",
	})
	require.NoError(t, err)
	require.Contains(t, out, "codebuddy-marker-tool", "analysis must read the CodeBuddy transcript's tool call")
}
