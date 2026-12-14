package querysessions

// Coverage for the CodeBuddy arm of query_sessions (CODEBUDDY-005): listing,
// exact session_id, scope reduction, provider="all" union without cross-project
// mixing, and visible warnings for unreadable/boundary-excluded sessions. The
// providers are exercised through the real CodeBuddy provider reading a
// hermetic $META_CC_CODEBUDDY_ROOT, with every other provider's store pointed
// at empty/non-existent roots so "all" is deterministic.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	cb "github.com/yaleh/meta-cc/internal/locator/codebuddy"
)

// isolateProviderRoots points every provider at a hermetic store: CodeBuddy at
// a fresh root (returned), and claude/codex/agy at empty or non-existent
// locations so they report unavailable and contribute no sessions.
func isolateProviderRoots(t *testing.T) string {
	t.Helper()
	t.Setenv("META_CC_PROJECTS_ROOT", filepath.Join(t.TempDir(), "missing-claude-projects"))
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CODEX_HOME", t.TempDir())
	t.Setenv("META_CC_CODEX_BACKEND", "files")
	t.Setenv("META_CC_CODEX_ROOT", t.TempDir())
	t.Setenv("META_CC_AGY_ROOT", t.TempDir())
	root := t.TempDir()
	t.Setenv(cb.CodebuddyRootEnv, root)
	return root
}

// codebuddyLine builds a transcript whose first record carries the session's
// creation timestamp and whose message carries its recorded cwd.
func codebuddyLine(sessionID, cwd string, createdAtMs int64, text string) string {
	return fmt.Sprintf(`{"type":"session-meta","id":"rec-1-%[1]s","sessionId":%[1]q,"timestamp":%[3]d}
{"id":"rec-2-%[1]s","timestamp":%[3]d,"type":"message","role":"user","content":[{"type":"input_text","text":%[4]q}],"sessionId":%[1]q,"cwd":%[2]q}
`, sessionID, cwd, createdAtMs, text)
}

func writeCodebuddyTranscript(t *testing.T, root, sessionID, cwd, body string) string {
	t.Helper()
	dir := filepath.Join(root, "projects", cb.EncodeProjectDir(cwd))
	require.NoError(t, os.MkdirAll(dir, 0o755))
	path := filepath.Join(dir, sessionID+".jsonl")
	require.NoError(t, os.WriteFile(path, []byte(body), 0o644))
	return path
}

// sessionIDs pulls the session_id of every emitted entry.
func sessionIDs(entries []interface{}) []string {
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		ids = append(ids, entry.(map[string]interface{})["session_id"].(string))
	}
	return ids
}

// TestHandleQuerySessions_Codebuddy_ListsSessions is the positive arm: an
// explicit provider="codebuddy" returns the project's session with provider
// provenance attached.
func TestHandleQuerySessions_Codebuddy_ListsSessions(t *testing.T) {
	root := isolateProviderRoots(t)
	project := t.TempDir()
	writeCodebuddyTranscript(t, root, "sess-1", project, codebuddyLine("sess-1", project, 1797000000000, "hello"))

	result, err := HandleQuerySessions(nil, "project", map[string]interface{}{
		"provider":    "codebuddy",
		"working_dir": project,
	}, nil)
	require.NoError(t, err)
	require.Len(t, result.Entries, 1)

	entry := result.Entries[0].(map[string]interface{})
	require.Equal(t, "sess-1", entry["session_id"])
	require.Equal(t, "codebuddy", entry["provider"])
	require.Equal(t, project, entry["cwd"])
}

// TestHandleQuerySessions_Codebuddy_ExactSessionID covers the exact-session
// fast path: a session_id resolves only the requested CodeBuddy session.
func TestHandleQuerySessions_Codebuddy_ExactSessionID(t *testing.T) {
	root := isolateProviderRoots(t)
	project := t.TempDir()
	writeCodebuddyTranscript(t, root, "sess-1", project, codebuddyLine("sess-1", project, 1797000000000, "first"))
	writeCodebuddyTranscript(t, root, "sess-2", project, codebuddyLine("sess-2", project, 1797000005000, "second"))

	result, err := HandleQuerySessions(nil, "project", map[string]interface{}{
		"provider":    "codebuddy",
		"working_dir": project,
		"session_id":  "sess-2",
	}, nil)
	require.NoError(t, err)
	require.Equal(t, []string{"sess-2"}, sessionIDs(result.Entries))
}

// TestHandleQuerySessions_Codebuddy_ScopeSessionKeepsMostRecent pins scope
// reduction: scope="session" narrows one project's sessions to the most recent
// one, matching the other provider arms.
func TestHandleQuerySessions_Codebuddy_ScopeSessionKeepsMostRecent(t *testing.T) {
	root := isolateProviderRoots(t)
	project := t.TempDir()
	writeCodebuddyTranscript(t, root, "sess-old", project, codebuddyLine("sess-old", project, 1797000000000, "old"))
	writeCodebuddyTranscript(t, root, "sess-new", project, codebuddyLine("sess-new", project, 1798000000000, "new"))

	result, err := HandleQuerySessions(nil, "session", map[string]interface{}{
		"provider":    "codebuddy",
		"working_dir": project,
	}, nil)
	require.NoError(t, err)
	require.Equal(t, []string{"sess-new"}, sessionIDs(result.Entries))
}

// TestHandleQuerySessions_Codebuddy_ExactSessionOutsideBoundaryWarns proves a
// session that exists on disk but belongs to another project is reported as a
// visible warning instead of silently vanishing from a successful-looking
// empty result.
func TestHandleQuerySessions_Codebuddy_ExactSessionOutsideBoundaryWarns(t *testing.T) {
	root := isolateProviderRoots(t)
	project := t.TempDir()
	otherProject := t.TempDir()
	writeCodebuddyTranscript(t, root, "sess-other", otherProject, codebuddyLine("sess-other", otherProject, 1797000000000, "elsewhere"))

	result, err := HandleQuerySessions(nil, "project", map[string]interface{}{
		"provider":    "codebuddy",
		"working_dir": project,
		"session_id":  "sess-other",
	}, nil)
	require.NoError(t, err)
	require.Empty(t, result.Entries)
	require.Contains(t, strings.Join(result.Warnings, "\n"), "provider codebuddy: session sess-other not found",
		"an out-of-boundary session must be named, not silently skipped")
}

// TestHandleQuerySessions_Codebuddy_UnreadableTranscriptWarns proves a corrupt
// transcript is surfaced as a warning while the healthy sessions still list.
func TestHandleQuerySessions_Codebuddy_UnreadableTranscriptWarns(t *testing.T) {
	root := isolateProviderRoots(t)
	project := t.TempDir()
	writeCodebuddyTranscript(t, root, "sess-good", project, codebuddyLine("sess-good", project, 1797000000000, "ok"))
	writeCodebuddyTranscript(t, root, "sess-bad", project, "{not json}\n")

	result, err := HandleQuerySessions(nil, "project", map[string]interface{}{
		"provider":    "codebuddy",
		"working_dir": project,
	}, nil)
	require.NoError(t, err)
	require.Equal(t, []string{"sess-good"}, sessionIDs(result.Entries))
	warnings := strings.Join(result.Warnings, "\n")
	require.Contains(t, warnings, "sess-bad", "the corrupt transcript must be named in warnings")
	require.Contains(t, warnings, "malformed JSON record")
}

// TestHandleQuerySessions_Codebuddy_UnavailableWarns proves query_sessions
// degrades the same way as the other non-Claude arms: an unavailable provider
// becomes a warning, not a failed call.
func TestHandleQuerySessions_Codebuddy_UnavailableWarns(t *testing.T) {
	isolateProviderRoots(t) // empty CodeBuddy root: no session state

	result, err := HandleQuerySessions(nil, "project", map[string]interface{}{
		"provider":    "codebuddy",
		"working_dir": t.TempDir(),
	}, nil)
	require.NoError(t, err)
	require.Empty(t, result.Entries)
	require.Contains(t, strings.Join(result.Warnings, "\n"), "provider codebuddy unavailable")
}

// TestHandleQuerySessions_All_IncludesCodebuddyWithoutCrossProjectMix is the
// provider="all" arm: codebuddy sessions of the requested project are in the
// union, and a codebuddy session recorded for a sibling project is not.
func TestHandleQuerySessions_All_IncludesCodebuddyWithoutCrossProjectMix(t *testing.T) {
	root := isolateProviderRoots(t)
	project := t.TempDir()
	otherProject := t.TempDir()
	writeCodebuddyTranscript(t, root, "sess-a", project, codebuddyLine("sess-a", project, 1797000000000, "in project"))
	writeCodebuddyTranscript(t, root, "sess-b", otherProject, codebuddyLine("sess-b", otherProject, 1798000000000, "other project"))

	result, err := HandleQuerySessions(nil, "project", map[string]interface{}{
		"provider":    "all",
		"working_dir": project,
	}, nil)
	require.NoError(t, err)
	require.Equal(t, []string{"sess-a"}, sessionIDs(result.Entries),
		"provider=all must include codebuddy's in-project session and exclude the sibling project's")
	require.Equal(t, "codebuddy", result.Entries[0].(map[string]interface{})["provider"])
}

// noCWDLine is a transcript that never records a cwd. The provider keeps such a
// session as "unknown"; a project-scoped query must not attribute it.
func noCWDLine(sessionID string, createdAtMs int64) string {
	return fmt.Sprintf(`{"type":"session-meta","id":"rec-1-%[1]s","sessionId":%[1]q,"timestamp":%[2]d}
{"id":"rec-2-%[1]s","timestamp":%[2]d,"type":"message","role":"user","content":[{"type":"input_text","text":"anonymous"}],"sessionId":%[1]q}
`, sessionID, createdAtMs)
}

// TestHandleQuerySessions_Codebuddy_UnknownCWDIsExcludedWithWarning proves the
// host-global CodeBuddy store cannot leak a transcript that records no cwd into
// a project-scoped listing: it is dropped from the entries AND named in the
// warnings, never silently skipped.
func TestHandleQuerySessions_Codebuddy_UnknownCWDIsExcludedWithWarning(t *testing.T) {
	root := isolateProviderRoots(t)
	project := t.TempDir()
	otherProject := t.TempDir()
	writeCodebuddyTranscript(t, root, "sess-ok", project, codebuddyLine("sess-ok", project, 1797000000000, "ok"))
	writeCodebuddyTranscript(t, root, "sess-nocwd", otherProject, noCWDLine("sess-nocwd", 1798000000000))

	result, err := HandleQuerySessions(nil, "project", map[string]interface{}{
		"provider":    "codebuddy",
		"working_dir": project,
	}, nil)
	require.NoError(t, err)
	require.Equal(t, []string{"sess-ok"}, sessionIDs(result.Entries))
	require.Contains(t, strings.Join(result.Warnings, "\n"),
		"provider codebuddy: session sess-nocwd has no recorded cwd; excluded from project-scoped listing")
}

// TestHandleQuerySessions_Codebuddy_ExactUnknownCWDWarns proves the exact-id
// path is fail-closed on the same rule: a session that records no cwd cannot be
// verified to belong to the requested project.
func TestHandleQuerySessions_Codebuddy_ExactUnknownCWDWarns(t *testing.T) {
	root := isolateProviderRoots(t)
	project := t.TempDir()
	writeCodebuddyTranscript(t, root, "sess-nocwd", t.TempDir(), noCWDLine("sess-nocwd", 1797000000000))

	result, err := HandleQuerySessions(nil, "project", map[string]interface{}{
		"provider":    "codebuddy",
		"working_dir": project,
		"session_id":  "sess-nocwd",
	}, nil)
	require.NoError(t, err)
	require.Empty(t, result.Entries)
	require.Contains(t, strings.Join(result.Warnings, "\n"),
		"provider codebuddy: session sess-nocwd has no recorded cwd; excluded from project-scoped lookup")
}
