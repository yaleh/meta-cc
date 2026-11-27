package locator

import (
	"os"
	"path/filepath"
	"testing"
)

func requireSameSet(t *testing.T, label string, got, want []string) {
	t.Helper()
	gotSet := make(map[string]bool, len(got))
	for _, f := range got {
		gotSet[f] = true
	}
	wantSet := make(map[string]bool, len(want))
	for _, f := range want {
		wantSet[f] = true
	}
	for f := range wantSet {
		if !gotSet[f] {
			t.Errorf("%s: missing %s (got %v)", label, f, got)
		}
	}
	for f := range gotSet {
		if !wantSet[f] {
			t.Errorf("%s: unexpected %s (got %v)", label, f, got)
		}
	}
}

// TestSubagentEnumeration_IncludesWorkflowAgentsExcludesJournalAndMeta is the
// enumeration half of gap-workflow-subagent-transcripts-unenumerated-and-
// unrecognized: subagents/workflows/<run>/agent-*.jsonl is part of the corpus,
// while journal.jsonl (a .jsonl result index in the very same directory) and
// agent-*.meta.json (metadata, at both depths) are not.
func TestSubagentEnumeration_IncludesWorkflowAgentsExcludesJournalAndMeta(t *testing.T) {
	projectsRoot := setupProjectsRoot(t)
	projectPath, sessionDir, directFile, workflowFile, journalFile, toolResultsFile := seedWorkflowSubagentProject(t, projectsRoot)

	sessionUUIDDir := filepath.Dir(filepath.Dir(directFile))

	subagentsDir := filepath.Join(sessionUUIDDir, SubagentDirName)
	got, err := SubagentTranscripts(subagentsDir)
	if err != nil {
		t.Fatalf("SubagentTranscripts(%s): %v", subagentsDir, err)
	}
	requireSameSet(t, "SubagentTranscripts", got, []string{directFile, workflowFile})

	under, err := SubagentTranscriptsUnder(sessionDir)
	if err != nil {
		t.Fatalf("SubagentTranscriptsUnder(%s): %v", sessionDir, err)
	}
	requireSameSet(t, "SubagentTranscriptsUnder", under, []string{directFile, workflowFile})

	for _, excluded := range []string{journalFile, toolResultsFile} {
		for _, f := range under {
			if f == excluded {
				t.Errorf("%s must not be enumerated as a subagent transcript (got %v)", excluded, under)
			}
		}
	}

	loc := NewSessionLocator()
	all, err := loc.AllTranscriptsFromProject(projectPath)
	if err != nil {
		t.Fatalf("AllTranscriptsFromProject: %v", err)
	}
	found := make(map[string]bool, len(all))
	for _, f := range all {
		found[f] = true
	}
	if !found[workflowFile] {
		t.Errorf("workflow agent %s missing from AllTranscriptsFromProject (%v)", workflowFile, all)
	}
	if found[journalFile] {
		t.Errorf("journal %s must NOT be enumerated as a transcript (%v)", journalFile, all)
	}
}

// TestSubagentEnumeration_UnreadableTreeIsNotZero closes the second half of AC5:
// a tree that could not be read must not produce the same value as a tree that
// was read and held nothing. The three cases are asserted together so the
// distinction itself is the thing under test, not any one branch.
func TestSubagentEnumeration_UnreadableTreeIsNotZero(t *testing.T) {
	base := t.TempDir()

	t.Run("missing directory is zero, not an error", func(t *testing.T) {
		got, err := SubagentTranscripts(filepath.Join(base, "does-not-exist"))
		if err != nil {
			t.Fatalf("a directory that does not exist must not be an error: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("expected no transcripts, got %v", got)
		}
	})

	t.Run("empty directory is zero, not an error", func(t *testing.T) {
		empty := filepath.Join(base, "empty")
		if err := os.MkdirAll(empty, 0755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		got, err := SubagentTranscripts(empty)
		if err != nil {
			t.Fatalf("an empty directory must not be an error: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("expected no transcripts, got %v", got)
		}
	})

	// A regular file where a directory was expected makes ReadDir fail
	// deterministically — including when the test runs as root, where a
	// permission-bit fixture would be silently readable.
	t.Run("unreadable tree is an error, not a zero", func(t *testing.T) {
		notADir := filepath.Join(base, "not-a-dir")
		if err := os.WriteFile(notADir, []byte("x"), 0644); err != nil {
			t.Fatalf("write: %v", err)
		}
		if _, err := SubagentTranscripts(notADir); err == nil {
			t.Error("reading a non-directory must be reported as an error, not collapsed into zero transcripts")
		}
		if _, err := SubagentTranscriptsUnder(notADir); err == nil {
			t.Error("SubagentTranscriptsUnder must report an unreadable tree, not return zero")
		}
	})

	t.Run("permission-denied directory is an error", func(t *testing.T) {
		denied := filepath.Join(base, "denied")
		if err := os.MkdirAll(filepath.Join(denied, "run"), 0755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.Chmod(denied, 0000); err != nil {
			t.Fatalf("chmod: %v", err)
		}
		t.Cleanup(func() { _ = os.Chmod(denied, 0755) })

		if _, err := os.ReadDir(denied); err == nil {
			t.Skip("permission bits do not deny reads here (running as root); covered by the non-directory case above")
		}
		if _, err := SubagentTranscripts(denied); err == nil {
			t.Error("a permission-denied directory must be reported as an error, not as zero transcripts")
		}
	})
}
