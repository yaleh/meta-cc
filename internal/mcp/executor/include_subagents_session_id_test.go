package executor

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/yaleh/meta-cc/internal/locator/path"
	"github.com/yaleh/meta-cc/internal/locator/transcript"

	"github.com/stretchr/testify/require"

	"github.com/yaleh/meta-cc/internal/config"
)

// gap-include-subagents-dropped-on-session-id-path:
//
// include_subagents is structurally unreachable whenever the caller supplies
// session_id. dispatchProviderQuery's session_id branch called
// ExecuteQueryForSession WITHOUT forwarding includeSubagents, and
// ExecuteQueryForSession's claude branch streamed only the single parent
// transcript — so a needle that exists solely in that session's subagent
// transcripts returned total_records:0 for BOTH include_subagents:true and
// include_subagents:false. The flag was accepted, defaulted to true, and
// discarded before any resolver saw it.
//
// These tests rebuild a generated fixture (never a real session needle) on
// every run with a fresh nonce, so a leftover from a previous run cannot
// satisfy them, and pass a symlink-resolved working_dir so they exercise the
// physical project directory the locator hashes.

// freshFixtureNonce returns a per-run random token. A stale artifact from an
// earlier run carries a different nonce and therefore cannot satisfy the
// "FIXTURE-SUB-<nonce>" assertion.
func freshFixtureNonce(t *testing.T) string {
	t.Helper()
	b := make([]byte, 12)
	_, err := rand.Read(b)
	require.NoError(t, err)
	return hex.EncodeToString(b)
}

// setupIncludeSubagentsFixtureProject builds a temporary Claude projects root
// holding ONE session whose subagent transcript contains a needle the parent
// transcript does not — the exact on-disk shape the bug hid.
//
//	<projectsRoot>/<hash>/<sid>.jsonl                     -> assistant "FIXTURE-MAIN-<nonce>"
//	<projectsRoot>/<hash>/<sid>/subagents/agent-fix.jsonl -> assistant "FIXTURE-SUB-<nonce>"
//	                                                          (sessionId=<sid>, isSidechain:true)
//
// It returns the symlink-resolved project path (to pass as working_dir), the
// session id, and both needles.
func setupIncludeSubagentsFixtureProject(t *testing.T) (projectPath, sessionID, mainNeedle, subNeedle string) {
	t.Helper()

	projectsRoot := t.TempDir()
	t.Setenv("META_CC_PROJECTS_ROOT", projectsRoot)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CODEX_HOME", filepath.Join(t.TempDir(), "codex-home"))

	rawProjectPath := t.TempDir()
	absProject, err := filepath.Abs(rawProjectPath)
	require.NoError(t, err)
	resolvedProject, err := filepath.EvalSymlinks(absProject)
	require.NoError(t, err)

	hash := path.PathToHash(resolvedProject)
	sessionDir := filepath.Join(projectsRoot, hash)
	require.NoError(t, os.MkdirAll(sessionDir, 0o755))

	sessionID = "include-subagents-fixture-session"

	nonce := freshFixtureNonce(t)
	mainNeedle = "FIXTURE-MAIN-" + nonce
	subNeedle = "FIXTURE-SUB-" + nonce

	// Parent transcript: carries only the MAIN needle.
	mainLine := fmt.Sprintf(
		`{"type":"assistant","timestamp":"2026-01-01T00:00:00Z","sessionId":%q,"cwd":%q,"message":{"role":"assistant","content":%q}}`,
		sessionID, resolvedProject, mainNeedle)
	require.NoError(t, os.WriteFile(
		filepath.Join(sessionDir, sessionID+".jsonl"), []byte(mainLine+"\n"), 0o644))

	// Subagent transcript: the SUB needle exists ONLY here. Its sessionId field
	// carries the PARENT uuid (matching real transcripts) and isSidechain marks
	// it as a sidechain.
	subDir := filepath.Join(sessionDir, sessionID, transcript.SubagentDirName)
	require.NoError(t, os.MkdirAll(subDir, 0o755))
	subLine := fmt.Sprintf(
		`{"type":"assistant","timestamp":"2026-01-01T00:00:01Z","sessionId":%q,"isSidechain":true,"cwd":%q,"message":{"role":"assistant","content":%q}}`,
		sessionID, resolvedProject, subNeedle)
	require.NoError(t, os.WriteFile(
		filepath.Join(subDir, "agent-fix.jsonl"), []byte(subLine+"\n"), 0o644))

	return resolvedProject, sessionID, mainNeedle, subNeedle
}

// totalRecordsFromToolOutput parses an ExecuteTool response envelope and
// returns pagination.total_records (the full pre-page result count).
func totalRecordsFromToolOutput(t *testing.T, output string) int {
	t.Helper()
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(output), &resp), "response not valid JSON: %s", output)
	pagination, ok := resp["pagination"].(map[string]interface{})
	require.True(t, ok, "expected pagination metadata in response: %#v", resp)
	total, _ := pagination["total_records"].(float64)
	return int(total)
}

// TestQuerySessionContent_Claude_SessionIDIncludeSubagents covers AC 1-4: with
// an exact session_id, a needle that exists only in a subagent transcript is
// reachable when include_subagents=true and unreachable when false — the two
// arms are no longer byte-identical. Before the fix both arms returned
// total_records:0.
func TestQuerySessionContent_Claude_SessionIDIncludeSubagents(t *testing.T) {
	projectPath, sessionID, _, subNeedle := setupIncludeSubagentsFixtureProject(t)

	e := NewToolExecutor()
	cfg := &config.Config{}

	withSubs, err := e.ExecuteTool(cfg, "query_session_content", map[string]interface{}{
		"role":              "all",
		"contains":          subNeedle,
		"session_id":        sessionID,
		"working_dir":       projectPath,
		"include_subagents": true,
	})
	require.NoError(t, err)

	withoutSubs, err := e.ExecuteTool(cfg, "query_session_content", map[string]interface{}{
		"role":              "all",
		"contains":          subNeedle,
		"session_id":        sessionID,
		"working_dir":       projectPath,
		"include_subagents": false,
	})
	require.NoError(t, err)

	totalWith := totalRecordsFromToolOutput(t, withSubs)
	totalWithout := totalRecordsFromToolOutput(t, withoutSubs)

	require.GreaterOrEqual(t, totalWith, 1,
		"include_subagents=true must reach the subagent transcript holding %q", subNeedle)
	require.Equal(t, 0, totalWithout,
		"include_subagents=false must not search subagent transcripts")
	require.NotEqual(t, withSubs, withoutSubs,
		"the two arms must no longer be byte-identical")
}

// TestQuerySessionContent_Claude_SessionIDIncludeSubagents_MainStillMatches
// proves the fix does not displace the parent transcript: a needle in the
// parent file is found with include_subagents=false too.
func TestQuerySessionContent_Claude_SessionIDIncludeSubagents_MainStillMatches(t *testing.T) {
	projectPath, sessionID, mainNeedle, _ := setupIncludeSubagentsFixtureProject(t)

	e := NewToolExecutor()
	cfg := &config.Config{}

	out, err := e.ExecuteTool(cfg, "query_session_content", map[string]interface{}{
		"role":              "all",
		"contains":          mainNeedle,
		"session_id":        sessionID,
		"working_dir":       projectPath,
		"include_subagents": false,
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, totalRecordsFromToolOutput(t, out), 1,
		"a needle in the parent transcript must still be reachable with include_subagents=false")
}

// workflowSubagentFixture is the on-disk shape built by
// setupWorkflowSubagentFixtureProject: one session carrying a direct subagent
// transcript AND a workflow agent transcript, each with a needle of its own,
// plus the two non-transcript kinds that share the workflow run directory on a
// real host.
type workflowSubagentFixture struct {
	projectPath string // symlink-resolved, to pass as working_dir
	sessionID   string // the parent session id
	directID    string // the direct subagent's addressable id
	workflowID  string // the workflow agent's addressable id

	mainNeedle     string
	directNeedle   string
	workflowNeedle string
	journalNeedle  string
	metaNeedle     string
}

// setupWorkflowSubagentFixtureProject builds a temporary Claude projects root
// holding ONE session whose subagent transcripts contain needles the parent
// transcript does not:
//
//	<projectsRoot>/<hash>/<sid>.jsonl                                    -> mainNeedle
//	<projectsRoot>/<hash>/<sid>/subagents/agent-<directID>.jsonl         -> directNeedle
//	<projectsRoot>/<hash>/<sid>/subagents/agent-<directID>.meta.json     -> metaNeedle
//	<projectsRoot>/<hash>/<sid>/subagents/workflows/<run>/agent-<wfID>.jsonl -> workflowNeedle
//	<projectsRoot>/<hash>/<sid>/subagents/workflows/<run>/agent-<wfID>.meta.json -> metaNeedle
//	<projectsRoot>/<hash>/<sid>/subagents/workflows/<run>/journal.jsonl  -> journalNeedle
//
// journal.jsonl and the .meta.json files are seeded so the negative controls
// have something to fail on: both are readable JSONL that a too-eager
// enumerator would sweep into the corpus.
func setupWorkflowSubagentFixtureProject(t *testing.T) workflowSubagentFixture {
	t.Helper()

	projectsRoot := t.TempDir()
	t.Setenv("META_CC_PROJECTS_ROOT", projectsRoot)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CODEX_HOME", filepath.Join(t.TempDir(), "codex-home"))

	rawProjectPath := t.TempDir()
	absProject, err := filepath.Abs(rawProjectPath)
	require.NoError(t, err)
	resolvedProject, err := filepath.EvalSymlinks(absProject)
	require.NoError(t, err)

	hash := path.PathToHash(resolvedProject)
	sessionDir := filepath.Join(projectsRoot, hash)
	require.NoError(t, os.MkdirAll(sessionDir, 0o755))

	nonce := freshFixtureNonce(t)
	f := workflowSubagentFixture{
		projectPath:    resolvedProject,
		sessionID:      "workflow-subagent-fixture-session",
		directID:       "fixturedirect" + nonce,
		workflowID:     "fixturewf" + nonce,
		mainNeedle:     "FIXTURE-MAIN-" + nonce,
		directNeedle:   "FIXTURE-DIRECT-" + nonce,
		workflowNeedle: "FIXTURE-WORKFLOW-" + nonce,
		journalNeedle:  "FIXTURE-JOURNAL-" + nonce,
		metaNeedle:     "FIXTURE-META-" + nonce,
	}

	write := func(path, needle string) {
		line := fmt.Sprintf(
			`{"type":"assistant","timestamp":"2026-01-01T00:00:00Z","sessionId":%q,"isSidechain":true,"cwd":%q,"message":{"role":"assistant","content":%q}}`,
			f.sessionID, resolvedProject, needle)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(line+"\n"), 0o644))
	}

	write(filepath.Join(sessionDir, f.sessionID+".jsonl"), f.mainNeedle)

	subagentsDir := filepath.Join(sessionDir, f.sessionID, transcript.SubagentDirName)
	write(filepath.Join(subagentsDir, "agent-"+f.directID+".jsonl"), f.directNeedle)
	write(filepath.Join(subagentsDir, "agent-"+f.directID+".meta.json"), f.metaNeedle)

	runDir := filepath.Join(subagentsDir, "workflows", "wf_fixture_"+nonce)
	write(filepath.Join(runDir, "agent-"+f.workflowID+".jsonl"), f.workflowNeedle)
	write(filepath.Join(runDir, "agent-"+f.workflowID+".meta.json"), f.metaNeedle)
	write(filepath.Join(runDir, "journal.jsonl"), f.journalNeedle)

	return f
}

// queryFixture runs one query_session_content call against the fixture and
// returns pagination.total_records.
func queryFixture(t *testing.T, f workflowSubagentFixture, sessionID, needle string, includeSubagents bool) int {
	t.Helper()
	out, err := NewToolExecutor().ExecuteTool(&config.Config{}, "query_session_content", map[string]interface{}{
		"role":              "all",
		"contains":          needle,
		"session_id":        sessionID,
		"working_dir":       f.projectPath,
		"include_subagents": includeSubagents,
	})
	require.NoError(t, err)
	return totalRecordsFromToolOutput(t, out)
}

// TestQuerySessionContent_Claude_SessionIDIncludeSubagents_WorkflowAgent covers
// AC 1 and the workflow arm of AC 2: a needle that exists only in
// <uuid>/subagents/workflows/<run>/agent-*.jsonl is reachable through the
// documented session_id route when include_subagents=true, and is not reachable
// when it is false. Before this fix BOTH arms returned 0 — the workflow layout
// was invisible to every content query.
func TestQuerySessionContent_Claude_SessionIDIncludeSubagents_WorkflowAgent(t *testing.T) {
	f := setupWorkflowSubagentFixtureProject(t)

	withSubs := queryFixture(t, f, f.sessionID, f.workflowNeedle, true)
	withoutSubs := queryFixture(t, f, f.sessionID, f.workflowNeedle, false)

	require.GreaterOrEqual(t, withSubs, 1,
		"include_subagents=true must reach the workflow agent transcript holding %q", f.workflowNeedle)
	require.Equal(t, 0, withoutSubs,
		"include_subagents=false must not search subagent transcripts")
}

// TestQuerySessionContent_Claude_SessionIDIncludeSubagents_DirectArmNotBroken
// is the other arm of AC 2: widening the enumeration to the workflows layout
// must not change what the direct <uuid>/subagents/*.jsonl arm returns.
func TestQuerySessionContent_Claude_SessionIDIncludeSubagents_DirectArmNotBroken(t *testing.T) {
	f := setupWorkflowSubagentFixtureProject(t)

	withSubs := queryFixture(t, f, f.sessionID, f.directNeedle, true)
	withoutSubs := queryFixture(t, f, f.sessionID, f.directNeedle, false)
	mainWithSubs := queryFixture(t, f, f.sessionID, f.mainNeedle, true)

	require.GreaterOrEqual(t, withSubs, 1,
		"include_subagents=true must still reach the direct subagent transcript holding %q", f.directNeedle)
	require.Equal(t, 0, withoutSubs,
		"include_subagents=false must not search subagent transcripts")
	require.GreaterOrEqual(t, mainWithSubs, 1,
		"the parent transcript must still be searched")
}

// TestQuerySessionContent_Claude_SessionIDIncludeSubagents_ExcludesJournalAndMeta
// is AC 5's first half: journal.jsonl is a per-agent result INDEX and
// agent-*.meta.json is metadata — both are readable and both sit in the same
// directory as the workflow agents, so an enumerator that widened by directory
// instead of by filename would report them as transcripts. They must stay
// unreachable even with include_subagents=true.
func TestQuerySessionContent_Claude_SessionIDIncludeSubagents_ExcludesJournalAndMeta(t *testing.T) {
	f := setupWorkflowSubagentFixtureProject(t)

	require.Equal(t, 0, queryFixture(t, f, f.sessionID, f.journalNeedle, true),
		"journal.jsonl must not be counted as an agent transcript")
	require.Equal(t, 0, queryFixture(t, f, f.sessionID, f.metaNeedle, true),
		".meta.json must not be counted as an agent transcript")
}

// TestQuerySessionContent_Claude_WorkflowAgentAddressedByItsOwnID is AC 4: the
// addressing semantics are implemented, not left empty. A workflow agent is
// addressed by the agent id Claude Code encodes in its filename, exactly as a
// direct subagent is, so the id a listing produces can be handed straight back
// to a session_id-taking tool.
func TestQuerySessionContent_Claude_WorkflowAgentAddressedByItsOwnID(t *testing.T) {
	f := setupWorkflowSubagentFixtureProject(t)

	byWorkflowID := queryFixture(t, f, f.workflowID, f.workflowNeedle, true)
	require.GreaterOrEqual(t, byWorkflowID, 1,
		"the workflow agent must be retrievable by its own id %q", f.workflowID)

	byDirectID := queryFixture(t, f, f.directID, f.directNeedle, true)
	require.GreaterOrEqual(t, byDirectID, 1,
		"the direct subagent must remain retrievable by its own id %q", f.directID)
}
