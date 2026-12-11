package claude

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yaleh/meta-cc/internal/locator/session"
	"github.com/yaleh/meta-cc/internal/locator/transcript"

	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/testutil"
)

// TestListSessionsSkipsZeroMessageStub is the regression test for the
// project-wide-query poisoning bug: a "stub" session file — one Claude Code
// writes at session start containing only mode/permission-mode/system
// metadata entries and no user/assistant messages — made sessionFromFile
// return "no Claude entries", and ListSessions propagated that error
// immediately, failing the ENTIRE project listing (and thus query_sessions /
// query_session_content under provider=all) even though every other session
// file was healthy. This seeds one valid session alongside one stub and
// asserts ListSessions skips the stub and returns the valid session with no
// error. This extends the DIR-030 "one bad session must not erase the rest"
// guarantee — previously honored only at the LoadTurns stage in records.Build
// — down to the ListSessions stage, which failed before that tolerance was
// ever reached.
func TestListSessionsSkipsZeroMessageStub(t *testing.T) {
	root := t.TempDir()
	resolvedProject, projectDir := seedProjectDir(t, root)

	data, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "sample-session.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projectDir, "valid.jsonl"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projectDir, "stub.jsonl"), stubSessionJSONL("stub-session"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("META_CC_PROJECTS_ROOT", root)
	p := NewProvider(session.NewSessionLocator(), resolvedProject)
	sessions, err := p.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions must skip a zero-message stub, not fail the whole listing: %v", err)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected exactly 1 session (valid returned, stub skipped), got %d: %#v", len(sessions), sessions)
	}
}

// TestListSessionsReportsEveryExcludedFile is the DIR-094 regression test for
// the half abc8135 left open: ListSessions had stopped hard-failing on a
// zero-message stub, but skipped it with a bare `continue`, so a file dropped
// from the listing was invisible to the caller — the opposite failure mode
// from the original whole-batch error, and just as much a silent loss of data.
// It also covers the case abc8135 did NOT reach: an unreadable/malformed file
// still aborted the entire listing.
//
// The checked-in tests/fixtures/malformed-corpus documents all three
// non-contributing shapes (empty, metadata-only stub, truncated JSON) and is
// seeded via the same testutil helper every other per-path test uses, so
// ListSessions, query_sessions, get_timeline and the five analysis tools are
// all held to identical inputs.
func TestListSessionsReportsEveryExcludedFile(t *testing.T) {
	root := t.TempDir()
	resolvedProject, projectDir := seedProjectDir(t, root)
	excluded := testutil.SeedMalformedCorpus(t, projectDir, resolvedProject)

	t.Setenv("META_CC_PROJECTS_ROOT", root)
	p := NewProvider(session.NewSessionLocator(), resolvedProject)

	sessions, err := p.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("a single bad session file must not fail the whole listing: %v", err)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected exactly the 1 healthy session, got %d: %#v", len(sessions), sessions)
	}
	if sessions[0].CWD != resolvedProject {
		t.Fatalf("healthy session CWD = %q, want %q", sessions[0].CWD, resolvedProject)
	}

	warnings := p.Warnings()
	if len(warnings) != len(excluded) {
		t.Fatalf("expected one warning per excluded file (%d), got %d: %v", len(excluded), len(warnings), warnings)
	}
	for _, name := range excluded {
		if !testutil.WarningsNameFile(warnings, name) {
			t.Errorf("no warning names the excluded file %q; got %v", name, warnings)
		}
	}
}

// TestListSessionsIncludesSubagents is the AC for
// gap-claude-listsessions-misses-subagents: a project's listing must enumerate
// the subagent transcripts sitting beside its sessions, address each by the
// agent id a caller can hand back to another tool, and still ignore the
// non-session siblings (tool-results/) that live at the same depth.
//
// Both halves are asserted here because either alone is useless: a listing that
// omitted the subagent leaves it undiscoverable, and a listing that included it
// under its PARENT's sessionId (which is what the transcript's own entries
// carry) would print an id that no session_id-taking tool can resolve.
func TestListSessionsIncludesSubagents(t *testing.T) {
	root := t.TempDir()
	t.Setenv("META_CC_PROJECTS_ROOT", root)

	resolvedProject, projectDir := seedProjectDir(t, root)

	const (
		parentSessionID = "7a5d362c-056b-4553-88c8-47cdaabb02be"
		agentID         = "a16670a1c4453c992"
	)

	parentFile := filepath.Join(projectDir, parentSessionID+".jsonl")
	if err := os.WriteFile(parentFile, sessionJSONL(parentSessionID, resolvedProject), 0o644); err != nil {
		t.Fatal(err)
	}

	subagentsDir := filepath.Join(projectDir, parentSessionID, transcript.SubagentDirName)
	if err := os.MkdirAll(subagentsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	subagentFile := filepath.Join(subagentsDir, "agent-"+agentID+".jsonl")
	if err := os.WriteFile(subagentFile, sessionJSONL(parentSessionID, resolvedProject), 0o644); err != nil {
		t.Fatal(err)
	}

	// A same-depth sibling that is NOT a session transcript.
	toolResultsDir := filepath.Join(projectDir, parentSessionID, "tool-results")
	if err := os.MkdirAll(toolResultsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(toolResultsDir, "result.jsonl"),
		sessionJSONL("tool-result-not-a-session", resolvedProject), 0o644); err != nil {
		t.Fatal(err)
	}

	p := NewProvider(session.NewSessionLocator(), resolvedProject)

	sessions, err := p.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if len(sessions) != 2 {
		ids := make([]string, 0, len(sessions))
		for _, s := range sessions {
			ids = append(ids, s.ID)
		}
		t.Fatalf("expected the parent session + the subagent transcript, got %d: %v", len(sessions), ids)
	}

	byID := make(map[string]conversation.Session, len(sessions))
	for _, s := range sessions {
		byID[s.ID] = s
	}
	if _, ok := byID[parentSessionID]; !ok {
		t.Errorf("parent session %s missing from listing: %v", parentSessionID, byID)
	}
	subagent, ok := byID[agentID]
	if !ok {
		t.Fatalf("subagent %s missing from listing (ids present: %v)", agentID, byID)
	}
	if subagent.ID == parentSessionID {
		t.Errorf("subagent listed under its parent's sessionId %s — the id it prints must be resolvable", parentSessionID)
	}

	// The id the listing just printed must be usable: GetSession and LoadTurns
	// are the exact-lookup entry points every session_id-taking tool shares.
	got, err := p.GetSession(context.Background(), agentID)
	if err != nil {
		t.Fatalf("GetSession(%s) after listing it: %v", agentID, err)
	}
	if got.ID != agentID {
		t.Errorf("GetSession(%s).ID = %s", agentID, got.ID)
	}
	if path, err := FilePath(got); err != nil || path != subagentFile {
		t.Errorf("GetSession(%s) resolved to %q (err %v), want %s", agentID, path, err, subagentFile)
	}
	turns, err := p.LoadTurns(context.Background(), agentID)
	if err != nil {
		t.Fatalf("LoadTurns(%s) after listing it: %v", agentID, err)
	}
	if len(turns) == 0 {
		t.Errorf("LoadTurns(%s) returned no turns", agentID)
	}

	// The parent must still resolve to its own transcript, not the subagent's.
	parent, err := p.GetSession(context.Background(), parentSessionID)
	if err != nil {
		t.Fatalf("GetSession(%s): %v", parentSessionID, err)
	}
	if path, _ := FilePath(parent); path != parentFile {
		t.Errorf("GetSession(%s) resolved to %q, want %s", parentSessionID, path, parentFile)
	}
}

// TestListSessionsWorktreeAttribution covers the shared project-boundary
// contract (gap-agy-project-boundary-exact-path) on the Claude provider: the
// store is keyed by each session's CWD hash, so a worktree session lives in a
// different project-hash directory. By default it stays a different project;
// with META_CC_PROJECT_WORKTREE_ATTRIBUTION set the worktree's corpus is
// enumerated too, and GetSession resolves that session's id through the same
// path.ProjectPaths list.
func TestListSessionsWorktreeAttribution(t *testing.T) {
	root := t.TempDir()
	base := t.TempDir()
	project := filepath.Join(base, "repo")
	worktree := filepath.Join(base, "repo-worktrees", "task-a")
	for _, dir := range []string{project, worktree} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(worktree, ".git"), []byte("gitdir: /elsewhere\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	resolved := func(p string) string {
		t.Helper()
		r, err := filepath.EvalSymlinks(p)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	hashDir := func(p string) string {
		dir := filepath.Join(root, strings.NewReplacer("\\", "-", "/", "-", ":", "-").Replace(p))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	resolvedProject, resolvedWorktree := resolved(project), resolved(worktree)
	projectDir, worktreeDir := hashDir(resolvedProject), hashDir(resolvedWorktree)
	if err := os.WriteFile(filepath.Join(projectDir, "main.jsonl"), sessionJSONL("main-session", resolvedProject), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worktreeDir, "worktree.jsonl"), sessionJSONL("worktree-session", resolvedWorktree), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("META_CC_PROJECTS_ROOT", root)
	list := func() map[string]bool {
		t.Helper()
		p := NewProvider(session.NewSessionLocator(), resolvedProject)
		sessions, err := p.ListSessions(context.Background())
		if err != nil {
			t.Fatalf("ListSessions: %v", err)
		}
		ids := make(map[string]bool, len(sessions))
		for _, s := range sessions {
			ids[s.ID] = true
		}
		return ids
	}

	t.Setenv("META_CC_PROJECT_WORKTREE_ATTRIBUTION", "")
	if ids := list(); len(ids) != 1 || !ids["main-session"] {
		t.Fatalf("default boundary = %v, want only main-session", ids)
	}

	t.Setenv("META_CC_PROJECT_WORKTREE_ATTRIBUTION", "1")
	if ids := list(); len(ids) != 2 || !ids["main-session"] || !ids["worktree-session"] {
		t.Fatalf("opt-in boundary = %v, want main-session + worktree-session", ids)
	}
	p := NewProvider(session.NewSessionLocator(), resolvedProject)
	if _, err := p.GetSession(context.Background(), "worktree-session"); err != nil {
		t.Fatalf("GetSession for an attributed worktree session: %v", err)
	}
}
