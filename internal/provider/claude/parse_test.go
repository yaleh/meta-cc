package claude

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/yaleh/meta-cc/internal/locator/session"
	"github.com/yaleh/meta-cc/internal/locator/transcript"

	"github.com/yaleh/meta-cc/internal/conversation"
)

// TestSessionFromFileDistinguishesEmptyFromError guards the sentinel contract
// sessionFromFile relies on: a readable file with zero message entries returns
// errNoMessageEntries (a benign, well-understood state), while a genuine I/O
// failure returns a DIFFERENT error. DIR-094 kept this distinction because
// sessionFromFile backs targeted lookups (GetSession/findSessionFile), where
// there is no rest-of-the-batch to protect and a caller deserves the real
// error; ListSessions, which IS a corpus enumeration, now skips and reports
// BOTH classes instead of failing fast — see
// TestListSessionsReportsEveryExcludedFile. A real mid-read I/O error is not
// portably simulable in a unit test, so the "real error stays distinct" half
// is asserted here via a nonexistent file (an os.Open *PathError), which is
// the same error class any genuine read failure surfaces as.
func TestSessionFromFileDistinguishesEmptyFromError(t *testing.T) {
	root := t.TempDir()
	resolvedProject, projectDir := seedProjectDir(t, root)

	stubPath := filepath.Join(projectDir, "stub.jsonl")
	if err := os.WriteFile(stubPath, stubSessionJSONL("stub-session"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("META_CC_PROJECTS_ROOT", root)
	p := NewProvider(session.NewSessionLocator(), resolvedProject)

	// Benign case: readable file, zero message entries → sentinel.
	if _, err := p.sessionFromFile(stubPath); !errors.Is(err, errNoMessageEntries) {
		t.Fatalf("empty stub: expected errNoMessageEntries, got %v", err)
	}

	// Real-error case: nonexistent file → NOT the sentinel, so ListSessions
	// keeps failing hard on genuine problems.
	if _, err := p.sessionFromFile(filepath.Join(projectDir, "does-not-exist.jsonl")); errors.Is(err, errNoMessageEntries) {
		t.Fatalf("missing file: expected a real I/O error, got errNoMessageEntries")
	}
}

// TestSessionFromEntriesSetsIsSubagent covers the Claude-side producer of
// Session.IsSubagent and Session.ParentThreadID — the half that was never
// written. The field itself and its emission both already existed
// (internal/conversation/types.go, internal/mcp/executor/query_sessions_handler.go),
// but nothing on this path ever set it, so `is_subagent` was unreachable on
// the Claude path no matter what the corpus contained.
//
// Claude Code stores a subagent transcript at
//
//	<projectsRoot>/<projectHash>/<parentSessionID>/subagents/agent-<agentID>.jsonl
//
// so the transcript's own path is what identifies it as a subagent AND names
// the session that spawned it — no spawn metadata has to be parsed out of the
// JSONL. The fixtures below reproduce exactly that layout.
//
// Listing such a transcript and attributing it are two different jobs (see
// TestListSessionsIncludesSubagents for the listing half): a record can be
// enumerated under the right id and still leave its consumer unable to tell it
// came from a subagent at all.
func TestSessionFromEntriesSetsIsSubagent(t *testing.T) {
	root := t.TempDir()
	resolvedProject, projectDir := seedProjectDir(t, root)

	const parentSessionID = "7a5d362c-056b-4553-88c8-47cdaabb02be"

	topLevel := filepath.Join(projectDir, parentSessionID+".jsonl")
	if err := os.WriteFile(topLevel, sessionJSONL(parentSessionID, resolvedProject), 0o644); err != nil {
		t.Fatal(err)
	}

	subagentDir := filepath.Join(projectDir, parentSessionID, transcript.SubagentDirName)
	if err := os.MkdirAll(subagentDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// A real subagent transcript carries its PARENT's sessionId (verified
	// against the live corpus on this host), which is why ParentThreadID is
	// derived from the path rather than from the entries.
	subagentFile := filepath.Join(subagentDir, "agent-a16670a1c4453c992.jsonl")
	if err := os.WriteFile(subagentFile, sessionJSONL(parentSessionID, resolvedProject), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("transcript under a session uuid's subagents dir is a subagent", func(t *testing.T) {
		session, err := SessionFromFile(subagentFile)
		if err != nil {
			t.Fatalf("SessionFromFile(%s): %v", subagentFile, err)
		}
		if !session.IsSubagent {
			t.Errorf("IsSubagent = false for a transcript under <uuid>/subagents/, want true")
		}
		if session.ParentThreadID != parentSessionID {
			t.Errorf("ParentThreadID = %q, want the fixture's parent session uuid %q",
				session.ParentThreadID, parentSessionID)
		}
		if session.Lineage != conversation.LineageStatusChild {
			t.Errorf("Lineage = %q, want %q (the path reliably reports the parent edge)",
				session.Lineage, conversation.LineageStatusChild)
		}
	})

	t.Run("top-level transcript is not a subagent and has no parent", func(t *testing.T) {
		session, err := SessionFromFile(topLevel)
		if err != nil {
			t.Fatalf("SessionFromFile(%s): %v", topLevel, err)
		}
		if session.IsSubagent {
			t.Errorf("IsSubagent = true for a top-level transcript, want false")
		}
		if session.ParentThreadID != "" {
			t.Errorf("ParentThreadID = %q for a top-level transcript, want empty", session.ParentThreadID)
		}
	})

	t.Run("a subagents dir with a non-uuid parent segment names no parent", func(t *testing.T) {
		// IsSubagent deliberately follows the SAME rule the rest of the
		// codebase uses to recognise a subagent transcript
		// (transcript.IsSubagentTranscript: filed directly inside a subagents/
		// directory), so a record can never disagree with the id sessionIDFor
		// gives it. ParentThreadID is the stricter half: it is claimed only
		// when the path actually names a session uuid, so a path that
		// witnesses no parent leaves the link empty rather than fabricating
		// one.
		strayDir := filepath.Join(projectDir, "subagents")
		if err := os.MkdirAll(strayDir, 0o755); err != nil {
			t.Fatal(err)
		}
		strayFile := filepath.Join(strayDir, "agent-a16670a1c4453c992.jsonl")
		if err := os.WriteFile(strayFile, sessionJSONL(parentSessionID, resolvedProject), 0o644); err != nil {
			t.Fatal(err)
		}

		session, err := SessionFromFile(strayFile)
		if err != nil {
			t.Fatalf("SessionFromFile(%s): %v", strayFile, err)
		}
		if !session.IsSubagent {
			t.Errorf("IsSubagent = false for a transcript filed directly inside subagents/, want true — the same rule sessionIDFor addresses it by")
		}
		if session.ParentThreadID != "" {
			t.Errorf("ParentThreadID = %q, want empty: the parent segment is not a session uuid", session.ParentThreadID)
		}
	})
}
