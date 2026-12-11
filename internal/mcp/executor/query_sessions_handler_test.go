package executor

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yaleh/meta-cc/internal/locator/codex"

	_ "modernc.org/sqlite"

	"github.com/stretchr/testify/require"

	"github.com/yaleh/meta-cc/internal/config"
	claudeprovider "github.com/yaleh/meta-cc/internal/provider/claude"
	codexprovider "github.com/yaleh/meta-cc/internal/provider/codex"
	"github.com/yaleh/meta-cc/internal/provider/codex/appserver"
	"github.com/yaleh/meta-cc/internal/testutil"
)

// setupCodexArchivedAndActiveSessionFixtureProject wires a temporary Codex
// home whose threads table has one active session and one archived
// session, both under the same cwd, so query_sessions default-filtering
// behavior around the archived dimension can be tested directly (DIR-032).
func setupCodexArchivedAndActiveSessionFixtureProject(t *testing.T) (projectPath string) {
	t.Helper()
	// Pin the files backend so a real `codex app-server` never shadows the
	// hermetic fixture corpus (see tests/e2e/codex-e2e.sh).
	t.Setenv("META_CC_CODEX_BACKEND", "files")

	projectDir := t.TempDir()
	resolvedProject, err := filepath.EvalSymlinks(projectDir)
	require.NoError(t, err)

	codexHome := filepath.Join(t.TempDir(), "codex-home")
	t.Setenv("META_CC_CODEX_ROOT", codexHome)
	require.NoError(t, os.MkdirAll(codexHome, 0o755))

	db, err := sql.Open("sqlite", filepath.Join(codexHome, "state_5.sqlite"))
	require.NoError(t, err)
	defer db.Close()
	_, err = db.Exec(`CREATE TABLE threads (
		id TEXT PRIMARY KEY, rollout_path TEXT, cwd TEXT, title TEXT,
		model TEXT, model_provider TEXT, tokens_used INTEGER, source TEXT,
		created_at INTEGER, archived INTEGER
	)`)
	require.NoError(t, err)

	_, err = db.Exec(`INSERT INTO threads(id, rollout_path, cwd, title, model, model_provider, tokens_used, source, created_at, archived)
		VALUES ('active-session', '', ?, 'active', 'gpt-5', 'openai', 0, 'cli', 1700000000, 0)`, resolvedProject)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO threads(id, rollout_path, cwd, title, model, model_provider, tokens_used, source, created_at, archived)
		VALUES ('archived-session', '', ?, 'archived', 'gpt-5', 'openai', 0, 'cli', 1699999999, 1)`, resolvedProject)
	require.NoError(t, err)

	return resolvedProject
}

// setupCodexLineageFixtureProject wires a temporary Codex home with a
// threads table containing a root/child/grandchild lineage chain, plus (if
// withUnknownSubagent) a subagent-sourced thread with no parent_thread_id
// value recorded — the "spawn metadata suppressed" case. All threads share
// resolvedProject as their cwd unless a row explicitly overrides it (used
// by the boundary-crossing test).
func setupCodexLineageFixtureProject(t *testing.T) (projectPath string) {
	t.Helper()

	projectDir := t.TempDir()
	resolvedProject, err := filepath.EvalSymlinks(projectDir)
	require.NoError(t, err)

	codexHome := filepath.Join(t.TempDir(), "codex-home")
	t.Setenv("META_CC_CODEX_ROOT", codexHome)
	require.NoError(t, os.MkdirAll(codexHome, 0o755))

	db, err := sql.Open("sqlite", filepath.Join(codexHome, "state_5.sqlite"))
	require.NoError(t, err)
	defer db.Close()
	_, err = db.Exec(`CREATE TABLE threads (
		id TEXT PRIMARY KEY, rollout_path TEXT, cwd TEXT, title TEXT,
		model TEXT, model_provider TEXT, tokens_used INTEGER, source TEXT,
		created_at INTEGER, parent_thread_id TEXT
	)`)
	require.NoError(t, err)

	insert := func(id, cwd, source, parent string) {
		_, err := db.Exec(`INSERT INTO threads(id, rollout_path, cwd, title, model, model_provider, tokens_used, source, created_at, parent_thread_id)
			VALUES (?, '', ?, ?, 'gpt-5', 'openai', 0, ?, 1700000000, ?)`, id, cwd, id, source, parent)
		require.NoError(t, err)
	}

	insert("root", resolvedProject, "cli", "")
	insert("child", resolvedProject, "cli", "root")
	insert("grandchild", resolvedProject, "cli", "child")
	insert("subagent-no-parent", resolvedProject, "subAgent", "")
	insert("outside-root", "/some/other/project", "cli", "")
	insert("child-of-outside-root", resolvedProject, "cli", "outside-root")

	return resolvedProject
}

// setupCodexDeepLineageFixtureProject wires a temporary Codex home with a
// threads table holding one non-cyclical ancestor chain deeper than
// maxLineageDepth: leaf → anc-1 → anc-2 → ... → anc-<ancestorCount>, where
// anc-<ancestorCount> is a confirmed root. Every thread shares
// resolvedProject as its cwd, has a cli source kind, and carries a
// non-unknown lineage (child, or root for the chain top), so traversal
// stops on the depth bound alone — the DIR-051 regression fixture.
func setupCodexDeepLineageFixtureProject(t *testing.T, ancestorCount int) (projectPath string) {
	t.Helper()

	projectDir := t.TempDir()
	resolvedProject, err := filepath.EvalSymlinks(projectDir)
	require.NoError(t, err)

	codexHome := filepath.Join(t.TempDir(), "codex-home")
	t.Setenv("META_CC_CODEX_ROOT", codexHome)
	require.NoError(t, os.MkdirAll(codexHome, 0o755))

	db, err := sql.Open("sqlite", filepath.Join(codexHome, "state_5.sqlite"))
	require.NoError(t, err)
	defer db.Close()
	_, err = db.Exec(`CREATE TABLE threads (
		id TEXT PRIMARY KEY, rollout_path TEXT, cwd TEXT, title TEXT,
		model TEXT, model_provider TEXT, tokens_used INTEGER, source TEXT,
		created_at INTEGER, parent_thread_id TEXT
	)`)
	require.NoError(t, err)

	insert := func(id, parent string) {
		_, err := db.Exec(`INSERT INTO threads(id, rollout_path, cwd, title, model, model_provider, tokens_used, source, created_at, parent_thread_id)
			VALUES (?, '', ?, ?, 'gpt-5', 'openai', 0, 'cli', 1700000000, ?)`, id, resolvedProject, id, parent)
		require.NoError(t, err)
	}

	insert(fmt.Sprintf("anc-%d", ancestorCount), "")
	for k := ancestorCount - 1; k >= 1; k-- {
		insert(fmt.Sprintf("anc-%d", k), fmt.Sprintf("anc-%d", k+1))
	}
	insert("leaf", "anc-1")

	return resolvedProject
}

// TestQuerySessions_AncestorsOf_KnownLineage is the DIR-032 "ancestor chain
// works when metadata exists" proof: querying ancestors_of=grandchild
// returns [child, root] in nearest-first order, each annotated with its
// lineage classification, and no warnings.
func TestQuerySessions_AncestorsOf_KnownLineage(t *testing.T) {
	projectPath := setupCodexLineageFixtureProject(t)

	result, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"provider":     "codex",
		"working_dir":  projectPath,
		"ancestors_of": "grandchild",
	})
	require.NoError(t, err)
	require.Empty(t, result.Warnings)
	require.Len(t, result.Entries, 2)

	first := result.Entries[0].(map[string]interface{})
	require.Equal(t, "child", first["session_id"])
	require.Equal(t, "child", first["lineage"])

	second := result.Entries[1].(map[string]interface{})
	require.Equal(t, "root", second["session_id"])
	require.Equal(t, "root", second["lineage"])
}

// TestQuerySessions_AncestorsOf_UnknownLineageReportsUncertainty proves a
// subagent thread with no recorded parent_thread_id reports lineage
// "unknown" via an explanatory warning and an empty chain, rather than
// silently being treated as a root with no ancestors.
func TestQuerySessions_AncestorsOf_UnknownLineageReportsUncertainty(t *testing.T) {
	projectPath := setupCodexLineageFixtureProject(t)

	result, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"provider":     "codex",
		"working_dir":  projectPath,
		"ancestors_of": "subagent-no-parent",
	})
	require.NoError(t, err)
	require.Empty(t, result.Entries)
	require.Len(t, result.Warnings, 1)
	require.Contains(t, result.Warnings[0], "unknown")
}

// TestQuerySessions_AncestorsOf_StopsAtProjectBoundary proves ancestor
// traversal stops (with a warning, not an error) rather than crossing into
// another project's data when a parent thread resolves outside the
// caller's cwd boundary — the DIR-030 precedent this new lookup path must
// also respect.
func TestQuerySessions_AncestorsOf_StopsAtProjectBoundary(t *testing.T) {
	projectPath := setupCodexLineageFixtureProject(t)

	result, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"provider":     "codex",
		"working_dir":  projectPath,
		"ancestors_of": "child-of-outside-root",
	})
	require.NoError(t, err)
	require.Empty(t, result.Entries, "the only ancestor lies outside the project boundary, so it must not be returned")
	require.Len(t, result.Warnings, 1)
	require.Contains(t, result.Warnings[0], "boundary")
}

// TestQuerySessions_AncestorsOf_ClaudeProviderFailsClosed proves
// ancestors_of is rejected for the default/claude provider (Claude sessions
// don't carry lineage metadata), matching every other Codex-only filter.
func TestQuerySessions_AncestorsOf_ClaudeProviderFailsClosed(t *testing.T) {
	t.Parallel()
	_, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"working_dir":  t.TempDir(),
		"ancestors_of": "some-id",
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), `provider="codex"`)
}

// TestQuerySessions_AncestorsOf_DepthLimitSetsLineageTruncated is the
// DIR-051 regression proof: traversal that stops on the maxLineageDepth
// bound alone — with a chain still valid, in-boundary, non-cyclical, and
// non-unknown — must flag the last returned entry with
// lineage_truncated: true, exactly like the other four documented
// stopping conditions, rather than only leaving a warnings string.
// Without the flag, a depth-bounded chain is indistinguishable from a
// complete one to a caller inspecting only structured fields.
func TestQuerySessions_AncestorsOf_DepthLimitSetsLineageTruncated(t *testing.T) {
	ancestorCount := maxLineageDepth + 1 // one more ancestor than traversal may return
	projectPath := setupCodexDeepLineageFixtureProject(t, ancestorCount)

	result, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"provider":     "codex",
		"working_dir":  projectPath,
		"ancestors_of": "leaf",
	})
	require.NoError(t, err)

	// Traversal must return exactly maxLineageDepth entries, nearest-first.
	require.Len(t, result.Entries, maxLineageDepth)
	require.Equal(t, "anc-1", result.Entries[0].(map[string]interface{})["session_id"])

	last := result.Entries[len(result.Entries)-1].(map[string]interface{})
	require.Equal(t, fmt.Sprintf("anc-%d", maxLineageDepth), last["session_id"])
	require.Equal(t, true, last["lineage_truncated"],
		"a depth-bounded chain must be flagged on its last entry, not just warned about")

	// The existing depth-limit warning must still be present (no regression).
	require.Len(t, result.Warnings, 1)
	require.Contains(t, result.Warnings[0], "depth limit")
}

// TestQuerySessions_DefaultExcludesArchived is the DIR-032
// "archived sessions are discoverable only when requested" proof: with
// neither archived nor status set, only the active session is returned.
// Explicit archived=true (or status="archived") must then surface the
// archived session, and archived=false must remain equivalent to the
// default.
func TestQuerySessions_DefaultExcludesArchived(t *testing.T) {
	projectPath := setupCodexArchivedAndActiveSessionFixtureProject(t)

	result, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"provider":    "codex",
		"working_dir": projectPath,
	})
	require.NoError(t, err)
	require.Len(t, result.Entries, 1, "expected archived session excluded by default")
	require.Equal(t, "active-session", result.Entries[0].(map[string]interface{})["session_id"])

	result, err = handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"provider":    "codex",
		"working_dir": projectPath,
		"archived":    true,
	})
	require.NoError(t, err)
	require.Len(t, result.Entries, 1, "expected only the archived session when explicitly requested")
	require.Equal(t, "archived-session", result.Entries[0].(map[string]interface{})["session_id"])

	result, err = handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"provider":    "codex",
		"working_dir": projectPath,
		"status":      "archived",
	})
	require.NoError(t, err)
	require.Len(t, result.Entries, 1, "status=archived must behave the same as archived=true")
	require.Equal(t, "archived-session", result.Entries[0].(map[string]interface{})["session_id"])
}

// TestQuerySessions_Codex_LimitUsesBoundedFetchAndReturnsMostRecent is
// DIR-034's handler-level wiring proof: query_sessions(provider="codex",
// limit=1) now routes through Provider.FetchSessionsBounded (the DIR-032
// ListSessionsPage cursor path) instead of the old full-corpus
// ListSessionsFiltered crawl (see the bounded-call-count proof at the
// codex-package level, TestProviderFetchSessionsBoundedStopsEarly, where
// the fake threadSource lives). This test proves the wiring doesn't break
// correctness: across 3 valid sessions plus 1 older "corrupt" one (whose
// rollout is never opened by metadata-only listing), limit=1 must still
// return exactly the single most-recently-created session.
func TestQuerySessions_Codex_LimitUsesBoundedFetchAndReturnsMostRecent(t *testing.T) {
	projectPath := setupCodexMultiSessionFixtureProject(t, 3)

	result, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"provider":    "codex",
		"working_dir": projectPath,
		"limit":       1,
	})
	require.NoError(t, err)
	require.Len(t, result.Entries, 1, "limit=1 must still return exactly one entry")
	require.Equal(t, "good-session-c", result.Entries[0].(map[string]interface{})["session_id"],
		"expected the most-recently-created session (highest created_at), not an arbitrary one")
}

// codexPageFailureFixture is a hand-rolled codexprovider.ThreadSource: its
// first thread/list call (empty cursor) succeeds with one thread plus a
// nextCursor, and every subsequent call (matching that cursor) fails —
// simulating a real app-server mid-pagination hiccup, without spawning a
// subprocess. See NewProviderForAppServerTest.
type codexPageFailureFixture struct {
	cwd string
}

func (f *codexPageFailureFixture) ThreadList(_ context.Context, p appserver.ThreadListParams) (appserver.ThreadListResult, error) {
	if p.Cursor == "" {
		next := "cursor-1"
		return appserver.ThreadListResult{
			Data:       []appserver.Thread{{ID: "codex-page1", CWD: f.cwd, CreatedAt: 1}},
			NextCursor: &next,
		}, nil
	}
	return appserver.ThreadListResult{}, errors.New("simulated app-server page-2 failure")
}

func (f *codexPageFailureFixture) ThreadRead(context.Context, appserver.ThreadReadParams) (appserver.ThreadReadResult, error) {
	return appserver.ThreadReadResult{}, errors.New("thread/read not supported by this fixture")
}

// TestQuerySessions_Codex_LimitToleratesMidPaginationFailure is DIR-039's
// handler-level wiring proof: query_sessions(provider="codex", limit=N,
// archived=false) routed through the DIR-034 bounded fetch
// (FetchSessionsBounded) must still return the sessions collected before a
// mid-pagination app-server failure in result.Entries, plus an
// explanatory entry in result.Warnings — not zero entries with only an
// opaque error. This exercises the real query_sessions handler code path
// (newCodexProvider, FetchSessionsBounded, Provider.Warnings()) against a
// fake app-server backend (codexprovider.NewProviderForAppServerTest)
// instead of a real subprocess.
func TestQuerySessions_Codex_LimitToleratesMidPaginationFailure(t *testing.T) {
	projectDir := t.TempDir()
	resolvedProject, err := filepath.EvalSymlinks(projectDir)
	require.NoError(t, err)

	codexHome := filepath.Join(t.TempDir(), "codex-home")
	t.Setenv("META_CC_CODEX_ROOT", codexHome)
	require.NoError(t, os.MkdirAll(codexHome, 0o755))
	// codex.Provider.IsAvailable only checks that the SQLite DB file
	// exists (see internal/provider/codex/provider.go) — ModeAppServer
	// never touches the files backend, so an empty placeholder file is
	// sufficient to make query_sessions attempt the Codex provider at all.
	require.NoError(t, os.WriteFile(filepath.Join(codexHome, "state_5.sqlite"), nil, 0o644))

	fixture := &codexPageFailureFixture{cwd: resolvedProject}
	original := newCodexProvider
	defer func() { newCodexProvider = original }()
	newCodexProvider = func() *codexprovider.Provider {
		return codexprovider.NewProviderForAppServerTest(codex.NewCodexLocator(), codexprovider.ModeAppServer, fixture)
	}

	result, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"provider":    "codex",
		"working_dir": resolvedProject,
		"limit":       3,
		"archived":    false,
	})
	require.NoError(t, err)
	require.Len(t, result.Entries, 1, "expected the 1 session collected before the page-2 failure, not zero entries")
	require.Equal(t, "codex-page1", result.Entries[0].(map[string]interface{})["session_id"])

	require.NotEmpty(t, result.Warnings, "expected an explanatory warning about the mid-pagination failure")
	foundWarning := false
	for _, w := range result.Warnings {
		if strings.Contains(w, "cursor-1") {
			foundWarning = true
		}
	}
	require.True(t, foundWarning, "expected a warning naming the resumable cursor, got %v", result.Warnings)
}

// setupClaudeSessionFixtureProject wires a temporary Claude projects root
// with one real session JSONL under the project's hashed directory, so the
// Claude provider's ListSessions/GetSession can read real metadata. Returns
// the resolved project path (to pass as working_dir) and the session ID.
func setupClaudeSessionFixtureProject(t *testing.T, title string) (projectPath, sessionID string) {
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

	hash := strings.ReplaceAll(resolvedProject, "\\", "-")
	hash = strings.ReplaceAll(hash, "/", "-")
	hash = strings.ReplaceAll(hash, ":", "-")
	sessionDir := filepath.Join(projectsRoot, hash)
	require.NoError(t, os.MkdirAll(sessionDir, 0o755))

	sessionID = "claude-session-1"
	entry := map[string]interface{}{
		"type":      "user",
		"timestamp": "2026-01-01T00:00:00Z",
		"sessionId": sessionID,
		"cwd":       resolvedProject,
		"message":   map[string]interface{}{"role": "user", "content": title},
	}
	line, err := json.Marshal(entry)
	require.NoError(t, err)

	sessionFile := filepath.Join(sessionDir, sessionID+".jsonl")
	require.NoError(t, os.WriteFile(sessionFile, append(line, '\n'), 0o644))

	return resolvedProject, sessionID
}

// TestQuerySessions_Codex_MetadataOnlyDoesNotTouchRollout is the DIR-030
// "listing session metadata does not parse rollout contents" proof: it
// reuses setupCodexMultiSessionFixtureProject's "corrupt-session" thread
// (whose rollout_path points at a file that was never created) and proves
// query_sessions still returns metadata for it — something query_session_content
// cannot do (see TestQuerySessionContent_Codex_OneCorruptSessionDoesNotEraseOthers)
// because that path DOES need to open the rollout file.
func TestQuerySessions_Codex_MetadataOnlyDoesNotTouchRollout(t *testing.T) {
	projectPath := setupCodexMultiSessionFixtureProject(t, 2)

	result, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"provider":    "codex",
		"working_dir": projectPath,
	})
	require.NoError(t, err)
	require.Len(t, result.Entries, 3, "expected all 3 threads (2 valid + 1 with a missing rollout file), since metadata listing never opens the rollout")

	var ids []string
	for _, e := range result.Entries {
		m := e.(map[string]interface{})
		ids = append(ids, m["session_id"].(string))
	}
	require.Contains(t, ids, "corrupt-session")
}

// TestQuerySessions_Codex_SessionIDFastPathIgnoresRolloutValidity proves the
// exact session_id fast path also never needs the rollout file to be valid.
func TestQuerySessions_Codex_SessionIDFastPathIgnoresRolloutValidity(t *testing.T) {
	projectPath := setupCodexMultiSessionFixtureProject(t, 1)

	result, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"provider":    "codex",
		"working_dir": projectPath,
		"session_id":  "corrupt-session",
	})
	require.NoError(t, err)
	require.Len(t, result.Entries, 1)
	m := result.Entries[0].(map[string]interface{})
	require.Equal(t, "corrupt-session", m["session_id"])
}

// TestQuerySessions_Codex_SourceKindFilter proves source_kind filtering
// works (the fixture's threads all have source="cli").
func TestQuerySessions_Codex_SourceKindFilter(t *testing.T) {
	projectPath := setupCodexMultiSessionFixtureProject(t, 2)

	result, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"provider":    "codex",
		"working_dir": projectPath,
		"source_kind": []interface{}{"cli"},
	})
	require.NoError(t, err)
	require.Len(t, result.Entries, 3)

	result, err = handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"provider":    "codex",
		"working_dir": projectPath,
		"source_kind": []interface{}{"vscode"},
	})
	require.NoError(t, err)
	require.Len(t, result.Entries, 0)
}

// TestQuerySessions_Codex_InvalidSourceKindFailsClosed proves an
// unrecognized source_kind value is an actionable validation error, not a
// silently-empty result.
func TestQuerySessions_Codex_InvalidSourceKindFailsClosed(t *testing.T) {
	t.Parallel()
	_, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"provider":    "codex",
		"working_dir": t.TempDir(),
		"source_kind": []interface{}{"not-a-real-kind"},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "not-a-real-kind")
}

// TestQuerySessions_ConflictingStatusAndArchivedFailsClosed proves a
// status/archived contradiction is rejected rather than silently resolved
// one way or the other.
func TestQuerySessions_ConflictingStatusAndArchivedFailsClosed(t *testing.T) {
	t.Parallel()
	_, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"provider":    "codex",
		"working_dir": t.TempDir(),
		"status":      "active",
		"archived":    true,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "conflicting")
}

// TestQuerySessions_CodexOnlyFilterWithClaudeProviderFailsClosed proves
// that a Codex-only filter dimension combined with the (explicit or
// default) claude provider is rejected with an actionable error, since it
// can never match any Claude session — silently returning zero results
// would look identical to "no sessions matched" and mask the mistake.
func TestQuerySessions_CodexOnlyFilterWithClaudeProviderFailsClosed(t *testing.T) {
	t.Parallel()
	_, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"working_dir": t.TempDir(),
		"source_kind": []interface{}{"cli"},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), `provider="codex"`)

	// Explicit provider="claude" is the same as the default and must also fail.
	_, err = handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"provider":    "claude",
		"working_dir": t.TempDir(),
		"archived":    true,
	})
	require.Error(t, err)
}

// TestQuerySessions_Claude_DefaultBehaviorReturnsSessionMetadata is the
// DIR-030 "existing Claude-default schemas and results remain compatible"
// regression check for the new tool: with no provider argument (Claude
// default), query_sessions must still work and return metadata for a real
// Claude session fixture.
func TestQuerySessions_Claude_DefaultBehaviorReturnsSessionMetadata(t *testing.T) {
	projectPath, sessionID := setupClaudeSessionFixtureProject(t, "hello world")

	result, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"working_dir": projectPath,
	})
	require.NoError(t, err)
	require.Len(t, result.Entries, 1)

	m := result.Entries[0].(map[string]interface{})
	require.Equal(t, sessionID, m["session_id"])
	require.Equal(t, "claude", m["provider"])
	require.Equal(t, projectPath, m["cwd"])
}

// TestQuerySessions_Claude_OneBadFileDoesNotEraseTheRestAndIsNamed is the
// DIR-094 end-to-end regression test for the failure that opened this task:
// query_sessions returned `MCP error -32603: provider claude: no Claude
// entries in <file>` for a single empty/truncated session file, killing the
// CLAUDE.md decision-tree entry point for the whole project. It seeds the
// checked-in malformed corpus (one healthy session plus empty, metadata-only
// stub, and truncated-JSON siblings) and asserts BOTH halves of the contract
// the old behavior got wrong in opposite directions: the healthy session is
// still listed, AND every excluded file is named in the response warnings
// rather than dropped silently.
func TestQuerySessions_Claude_OneBadFileDoesNotEraseTheRestAndIsNamed(t *testing.T) {
	projectsRoot := t.TempDir()
	t.Setenv("META_CC_PROJECTS_ROOT", projectsRoot)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CODEX_HOME", filepath.Join(t.TempDir(), "codex-home"))

	rawProjectPath := t.TempDir()
	absProject, err := filepath.Abs(rawProjectPath)
	require.NoError(t, err)
	resolvedProject, err := filepath.EvalSymlinks(absProject)
	require.NoError(t, err)

	hash := strings.ReplaceAll(resolvedProject, "\\", "-")
	hash = strings.ReplaceAll(hash, "/", "-")
	hash = strings.ReplaceAll(hash, ":", "-")
	excluded := testutil.SeedMalformedCorpus(t, filepath.Join(projectsRoot, hash), resolvedProject)

	result, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"working_dir": resolvedProject,
	})
	require.NoError(t, err, "one bad session file must not fail the whole listing")
	require.Len(t, result.Entries, 1, "the healthy session must still be listed alongside the bad files")
	require.Equal(t, "aaaaaaaa-1111-4111-8111-aaaaaaaaaaaa",
		result.Entries[0].(map[string]interface{})["session_id"])

	for _, name := range excluded {
		require.True(t, testutil.WarningsNameFile(result.Warnings, name),
			"response metadata must name the excluded file %q; got warnings %v", name, result.Warnings)
	}
}

// TestQuerySessions_Claude_ExactSessionID proves session_id also works on
// the Claude (default) path via GetSession.
func TestQuerySessions_Claude_ExactSessionID(t *testing.T) {
	projectPath, sessionID := setupClaudeSessionFixtureProject(t, "hello world")

	result, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"working_dir": projectPath,
		"session_id":  sessionID,
	})
	require.NoError(t, err)
	require.Len(t, result.Entries, 1)
	m := result.Entries[0].(map[string]interface{})
	require.Equal(t, sessionID, m["session_id"])
}

// setupClaudeSubagentFixtureProject wires a temporary Claude projects root
// holding BOTH a top-level session transcript and a subagent transcript filed
// under that session's uuid — the layout Claude Code actually writes:
//
//	<projectsRoot>/<projectHash>/<parentSessionId>.jsonl
//	<projectsRoot>/<projectHash>/<parentSessionId>/subagents/agent-<id>.jsonl
//
// It returns the resolved project path (to pass as working_dir), the parent
// session id, and the subagent transcript's on-disk path.
func setupClaudeSubagentFixtureProject(t *testing.T) (projectPath, parentSessionID, subagentFile string) {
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

	hash := strings.ReplaceAll(resolvedProject, "\\", "-")
	hash = strings.ReplaceAll(hash, "/", "-")
	hash = strings.ReplaceAll(hash, ":", "-")
	sessionDir := filepath.Join(projectsRoot, hash)
	require.NoError(t, os.MkdirAll(sessionDir, 0o755))

	parentSessionID = "7a5d362c-056b-4553-88c8-47cdaabb02be"
	// The subagent transcript carries its PARENT's sessionId (that is what a
	// real one on disk carries), which is exactly why the parent link has to
	// come from the path rather than from the entries.
	transcript := func() []byte {
		lines := []string{
			fmt.Sprintf(`{"type":"user","sessionId":%q,"uuid":"u1","timestamp":"2026-09-17T08:00:00Z","cwd":%q,"message":{"role":"user","content":"spawn a subagent"}}`, parentSessionID, resolvedProject),
			fmt.Sprintf(`{"type":"assistant","sessionId":%q,"uuid":"a1","parentUuid":"u1","timestamp":"2026-09-17T08:00:05Z","cwd":%q,"message":{"role":"assistant","model":"claude-sonnet-4-5-20250929","content":[{"type":"text","text":"subagent finished"}],"usage":{"input_tokens":10,"output_tokens":2}}}`, parentSessionID, resolvedProject),
		}
		return []byte(strings.Join(lines, "\n") + "\n")
	}

	require.NoError(t, os.WriteFile(filepath.Join(sessionDir, parentSessionID+".jsonl"), transcript(), 0o644))

	subagentDir := filepath.Join(sessionDir, parentSessionID, "subagents")
	require.NoError(t, os.MkdirAll(subagentDir, 0o755))
	subagentFile = filepath.Join(subagentDir, "agent-a16670a1c4453c992.jsonl")
	require.NoError(t, os.WriteFile(subagentFile, transcript(), 0o644))

	return resolvedProject, parentSessionID, subagentFile
}

// TestQuerySessions_Claude_SubagentRecordCarriesIsSubagentAndParentLink is
// the handler-level half of the Claude-side subagent attribution fix. The
// producer (Session.IsSubagent / ParentThreadID for a transcript under
// <uuid>/subagents/) and the emitter (sessionToEntry) are covered together
// here: the Session handed to the emitter comes from the Claude provider's own
// projection of the fixture, so a regression in either half fails this test.
//
// The top-level half deliberately goes through the real handler: it proves
// that for a session query_sessions actually lists on the Claude path, the
// record does not carry is_subagent=true.
func TestQuerySessions_Claude_SubagentRecordCarriesIsSubagentAndParentLink(t *testing.T) {
	projectPath, parentSessionID, subagentFile := setupClaudeSubagentFixtureProject(t)

	t.Run("a subagent transcript's record carries is_subagent and a parent link", func(t *testing.T) {
		session, err := claudeprovider.SessionFromFile(subagentFile)
		require.NoError(t, err)
		require.True(t, session.IsSubagent, "the fixture lives under <uuid>/subagents/")

		entry := sessionToEntry(session)
		require.Equal(t, true, entry["is_subagent"])
		require.Equal(t, parentSessionID, entry["parent_thread_id"],
			"the record must let a consumer trace the subagent to the session that spawned it")
		require.Equal(t, "child", entry["lineage"])
	})

	t.Run("a listed top-level session does not carry is_subagent as true", func(t *testing.T) {
		result, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
			"provider":    "claude",
			"working_dir": projectPath,
		})
		require.NoError(t, err)

		// Locate the record by id rather than by position: which transcripts
		// the Claude listing enumerates is a separate concern, and this
		// assertion has to hold whichever set that turns out to be.
		var topLevel map[string]interface{}
		for _, e := range result.Entries {
			m, ok := e.(map[string]interface{})
			require.True(t, ok, "unexpected entry shape: %#v", e)
			if m["session_id"] == parentSessionID {
				topLevel = m
			}
		}
		require.NotNil(t, topLevel, "expected the top-level session %q in the listing", parentSessionID)

		require.NotEqual(t, true, topLevel["is_subagent"])
		_, present := topLevel["is_subagent"]
		require.False(t, present,
			"the Claude producer derives is_subagent from the path for EVERY record it emits, so on this path an absent field already means \"not a subagent\" rather than \"unknown\"")
	})
}

// TestQuerySessions_InvalidTimeValueFailsClosed proves an unparseable
// created_since/updated_since value is a validation error.
func TestQuerySessions_InvalidTimeValueFailsClosed(t *testing.T) {
	t.Parallel()
	_, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"working_dir":   t.TempDir(),
		"created_since": "not-a-date",
	})
	require.Error(t, err)
}

// TestQuerySessions_InvalidProviderFailsClosed proves an unrecognized
// provider name is rejected (reusing rawfiles.ParseProviderFilter).
func TestQuerySessions_InvalidProviderFailsClosed(t *testing.T) {
	t.Parallel()
	_, err := handleQuerySessions(NewToolExecutor(), "project", map[string]interface{}{
		"provider":    "not-a-real-provider",
		"working_dir": t.TempDir(),
	})
	require.Error(t, err)
}

// statsResponseObject parses a stats_only tool output into its single JSON
// object. stats_only output is JSONL, so a caller-supplied jq_filter that
// introduces a grouping key yields several records — the composition assertions
// below either use the default filter (query_sessions collapses to one record)
// or read the trailing composition record explicitly.
func statsResponseObject(t *testing.T, output string) map[string]interface{} {
	t.Helper()
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(output), &resp),
		"stats_only output is not a single JSON object: %s", output)
	return resp
}

// statsComposition extracts and type-checks the composition object the
// stats_only response must carry.
func statsComposition(t *testing.T, output string) map[string]interface{} {
	t.Helper()
	composition, ok := statsResponseObject(t, output)["composition"].(map[string]interface{})
	require.True(t, ok,
		"stats_only response must state its composition; got: %s", output)
	return composition
}

// TestQuerySessions_StatsOnly_DefaultCallStatesItsComposition is the regression
// test for gap-query-sessions-count-composition-unreported: the caller who
// passed NO include_subagents argument is precisely the one the defect is
// about, and must still be able to tell from the response alone that subagent
// transcripts are included and how many of the total they are.
//
// The fixture is one project holding a top-level session plus one subagent
// transcript filed under its uuid, so the two arms genuinely differ: 2 sessions
// by default, 1 with include_subagents:false.
func TestQuerySessions_StatsOnly_DefaultCallStatesItsComposition(t *testing.T) {
	projectPath, parentSessionID, _ := setupClaudeSubagentFixtureProject(t)

	out, err := NewToolExecutor().ExecuteTool(&config.Config{}, "query_sessions", map[string]interface{}{
		"working_dir": projectPath,
		"stats_only":  true,
	})
	require.NoError(t, err)

	resp := statsResponseObject(t, out)
	composition := statsComposition(t, out)

	require.Equal(t, true, composition["include_subagents"],
		"the default response must say subagent transcripts are included")
	require.Equal(t, float64(2), composition["total"])
	require.Equal(t, float64(1), composition["direct_count"], "parent: %s", parentSessionID)
	require.Equal(t, float64(1), composition["subagent_count"])

	// The breakdown must reconcile with the bare count it exists to explain.
	require.Equal(t, resp["count"], composition["total"],
		"composition.total must reconcile with the stats count: %s", out)
}

// TestQuerySessions_StatsOnly_ArmsAreDistinguishableWithoutRecall asserts AC 2:
// a reader holding only one of the two responses can tell which one it is,
// without having to remember which argument produced it — so the two arms stay
// distinguishable even when the counts happen to be equal.
func TestQuerySessions_StatsOnly_ArmsAreDistinguishableWithoutRecall(t *testing.T) {
	projectPath, _, _ := setupClaudeSubagentFixtureProject(t)

	e := NewToolExecutor()
	cfg := &config.Config{}

	withSubs, err := e.ExecuteTool(cfg, "query_sessions", map[string]interface{}{
		"working_dir":       projectPath,
		"stats_only":        true,
		"include_subagents": true,
	})
	require.NoError(t, err)
	withoutSubs, err := e.ExecuteTool(cfg, "query_sessions", map[string]interface{}{
		"working_dir":       projectPath,
		"stats_only":        true,
		"include_subagents": false,
	})
	require.NoError(t, err)

	require.NotEqual(t, withSubs, withoutSubs, "the two arms must not be byte-identical")

	withComp := statsComposition(t, withSubs)
	withoutComp := statsComposition(t, withoutSubs)

	require.Equal(t, true, withComp["include_subagents"])
	require.Equal(t, false, withoutComp["include_subagents"])
	require.Equal(t, float64(2), withComp["total"])
	require.Equal(t, float64(1), withoutComp["total"])
	require.Equal(t, float64(1), withComp["subagent_count"])
	require.Equal(t, float64(0), withoutComp["subagent_count"])
}

// TestQuerySessions_StatsOnly_CompositionSurvivesAMultiRecordStatsStream
// covers the fallback shape: a caller jq_filter that introduces a grouping key
// turns the stats output into a genuine multi-record JSONL stream, where there
// is no single object to extend. The composition must still be present rather
// than silently dropped.
//
// The filter here also RENAMES each record (to {tool: <id>}), dropping
// is_subagent from what the stats stage sees. The breakdown must still report
// the listing's real subagent count — it is computed from the listing, not
// re-derived from the transformed records — otherwise a jq_filter would
// silently zero the very field this task exists to add.
func TestQuerySessions_StatsOnly_CompositionSurvivesAMultiRecordStatsStream(t *testing.T) {
	projectPath, _, _ := setupClaudeSubagentFixtureProject(t)

	out, err := NewToolExecutor().ExecuteTool(&config.Config{}, "query_sessions", map[string]interface{}{
		"working_dir": projectPath,
		"stats_only":  true,
		// One record per session, each grouped under its own id as the key.
		"jq_filter": ".[] | {tool: .session_id}",
	})
	require.NoError(t, err)

	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	require.Len(t, lines, 3, "two per-key stats records plus the composition record: %s", out)
	// Sanity: the first two records really are the per-key stats records this
	// test needs for its fallback shape to be exercised.
	for _, line := range lines[:2] {
		require.Contains(t, line, `"key"`, "expected a per-key stats record: %s", line)
		require.NotContains(t, line, `"composition"`, "composition belongs in the trailing record: %s", line)
	}

	var last map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(lines[len(lines)-1]), &last))
	composition, ok := last["composition"].(map[string]interface{})
	require.True(t, ok, "the composition must be the trailing record: %s", out)
	require.Equal(t, float64(2), composition["total"])
	require.Equal(t, float64(1), composition["subagent_count"],
		"a jq_filter that drops is_subagent must not zero the breakdown")
	require.Equal(t, true, composition["include_subagents"])
}
