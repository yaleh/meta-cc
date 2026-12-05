package corpus

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestGetJSONLFiles_SortsNewestFirst pins the file ordering the query tools
// rely on: only .jsonl files, newest modification time first.
func TestGetJSONLFiles_SortsNewestFirst(t *testing.T) {
	dir := t.TempDir()

	oldFile := filepath.Join(dir, "old.jsonl")
	newFile := filepath.Join(dir, "new.jsonl")
	other := filepath.Join(dir, "ignored.txt")
	for _, p := range []string{oldFile, newFile, other} {
		if err := os.WriteFile(p, []byte("{}\n"), 0644); err != nil {
			t.Fatalf("write %s: %v", p, err)
		}
	}

	base := time.Now().Add(-time.Hour)
	if err := os.Chtimes(oldFile, base, base); err != nil {
		t.Fatalf("chtimes old: %v", err)
	}
	newer := base.Add(time.Minute)
	if err := os.Chtimes(newFile, newer, newer); err != nil {
		t.Fatalf("chtimes new: %v", err)
	}

	files, err := GetJSONLFiles(dir)
	if err != nil {
		t.Fatalf("GetJSONLFiles: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("expected 2 .jsonl files, got %d: %v", len(files), files)
	}
	if files[0] != newFile || files[1] != oldFile {
		t.Fatalf("expected newest-first [%s %s], got %v", newFile, oldFile, files)
	}
}

// TestGetJSONLFiles_MissingDirErrors pins that an unreadable directory is an
// error, not an empty corpus (the two must not be the same answer).
func TestGetJSONLFiles_MissingDirErrors(t *testing.T) {
	if _, err := GetJSONLFiles(filepath.Join(t.TempDir(), "does-not-exist")); err == nil {
		t.Fatal("expected an error for a missing directory")
	}
}

// TestLoadTurnsForSession_FiltersBySessionID verifies that only records carrying
// the requested sessionId are returned.
func TestLoadTurnsForSession_FiltersBySessionID(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.jsonl")
	content := `{"uuid":"t1","sessionId":"wanted","content":"hello"}` + "\n" +
		`{"uuid":"t2","sessionId":"other","content":"skip"}` + "\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}

	turns, err := LoadTurnsForSession(dir, "wanted")
	if err != nil {
		t.Fatalf("LoadTurnsForSession: %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("expected 1 turn, got %d", len(turns))
	}
	rec, ok := turns[0].(map[string]interface{})
	if !ok {
		t.Fatalf("turn is not a map: %T", turns[0])
	}
	if rec["sessionId"] != "wanted" {
		t.Fatalf("expected sessionId=wanted, got %v", rec["sessionId"])
	}
}

// TestSessionQueryFiles_WithoutSubagents pins the no-subagents corpus as exactly
// the parent transcript.
func TestSessionQueryFiles_WithoutSubagents(t *testing.T) {
	sessionFile := filepath.Join(t.TempDir(), "abc.jsonl")
	files := SessionQueryFiles(sessionFile, false)
	if len(files) != 1 || files[0] != sessionFile {
		t.Fatalf("expected [%s], got %v", sessionFile, files)
	}
}
