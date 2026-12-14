package ftsindex

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/yaleh/meta-cc/internal/conversation"
)

func extensionsFor(t *testing.T, fields map[string]string) json.RawMessage {
	t.Helper()
	ext, err := json.Marshal(fields)
	if err != nil {
		t.Fatalf("marshal extensions: %v", err)
	}
	return ext
}

func writeSourceFile(t *testing.T, dir, name, content string, modTime time.Time) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	if err := os.Chtimes(path, modTime, modTime); err != nil {
		t.Fatalf("chtimes %s: %v", path, err)
	}
	return path
}

// TestDefaultSourceMetaAgyUsesPathFingerprint covers AC "agy 会话的 FTS
// SourceMeta 含真实 path/size/mtime": an agy session records its transcript
// path in Extensions["path"], and DefaultSourceMeta stat's that file so the
// fingerprint is the real on-disk (path, size, mtime) rather than UpdatedAt.
func TestDefaultSourceMetaAgyUsesPathFingerprint(t *testing.T) {
	dir := t.TempDir()
	modTime := time.Date(2026, 12, 10, 14, 0, 0, 0, time.UTC)
	path := writeSourceFile(t, dir, "transcript.jsonl", "hello transcript", modTime)
	updated := time.Date(2026, 12, 10, 13, 0, 0, 0, time.UTC)

	session := conversation.Session{
		ID:       "conv-agy",
		Provider: conversation.ProviderAgy,
		Extensions: extensionsFor(t, map[string]string{
			"app_data_dir": "antigravity-cli",
			"source":       "agy:conv-agy",
			"path":         path,
		}),
		UpdatedAt: updated,
	}

	meta := DefaultSourceMeta(session)
	if meta.Path != path {
		t.Errorf("Path = %q, want %q", meta.Path, path)
	}
	if meta.Size != int64(len("hello transcript")) {
		t.Errorf("Size = %d, want %d", meta.Size, len("hello transcript"))
	}
	if !meta.ModTime.Equal(modTime) {
		t.Errorf("ModTime = %s, want %s", meta.ModTime, modTime)
	}
	if !meta.UpdatedAt.Equal(updated) {
		t.Errorf("UpdatedAt = %s, want the session UpdatedAt %s", meta.UpdatedAt, updated)
	}
}

// TestDefaultSourceMetaAgyFallsBackToUpdatedAt covers the AC "缺失路径时回退
// UpdatedAt": an agy session with no on-disk file (no Extensions path, or a
// stale path) keeps the UpdatedAt fingerprint instead of fabricating a
// zero-size file reading.
func TestDefaultSourceMetaAgyFallsBackToUpdatedAt(t *testing.T) {
	updated := time.Date(2026, 12, 10, 13, 0, 0, 0, time.UTC)

	for _, tc := range []struct {
		name       string
		extensions json.RawMessage
	}{
		{
			name: "no path key",
			extensions: extensionsFor(t, map[string]string{
				"app_data_dir": "antigravity-cli",
				"source":       "agy:conv-agy",
			}),
		},
		{
			name: "stale path",
			extensions: extensionsFor(t, map[string]string{
				"path": filepath.Join(t.TempDir(), "does-not-exist.jsonl"),
			}),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			meta := DefaultSourceMeta(conversation.Session{
				ID:         "conv-agy",
				Provider:   conversation.ProviderAgy,
				Extensions: tc.extensions,
				UpdatedAt:  updated,
			})
			if meta.Path != "" {
				t.Errorf("Path = %q, want empty (no readable file)", meta.Path)
			}
			if meta.Size != 0 || !meta.ModTime.IsZero() {
				t.Errorf("Size/ModTime = %d/%s, want zero values", meta.Size, meta.ModTime)
			}
			if !meta.UpdatedAt.Equal(updated) {
				t.Errorf("UpdatedAt = %s, want %s", meta.UpdatedAt, updated)
			}
		})
	}
}

// TestDefaultSourceMetaAgyTranscriptChangeInvalidates covers AC "修改
// transcript 后索引能按文件指纹失效": appending to the transcript changes the
// fingerprint, so Refresh's unchanged() check reports the session as changed
// and it is reindexed instead of skipped.
func TestDefaultSourceMetaAgyTranscriptChangeInvalidates(t *testing.T) {
	dir := t.TempDir()
	first := time.Date(2026, 12, 10, 14, 0, 0, 0, time.UTC)
	path := writeSourceFile(t, dir, "transcript.jsonl", "line one\n", first)
	session := conversation.Session{
		ID:         "conv-agy",
		Provider:   conversation.ProviderAgy,
		Extensions: extensionsFor(t, map[string]string{"path": path}),
		UpdatedAt:  first,
	}

	before := DefaultSourceMeta(session)
	if before.Path == "" {
		t.Fatal("initial SourceMeta has no path; the transcript fingerprint was not resolved")
	}
	row := sessionRow{
		sessionKey:  sessionKey(string(session.Provider), session.ID),
		provider:    string(session.Provider),
		sessionID:   session.ID,
		sourcePath:  before.Path,
		sourceSize:  before.Size,
		sourceMtime: before.ModTime.Unix(),
		updatedAt:   before.UpdatedAt.Unix(),
	}
	if !before.unchanged(row) {
		t.Fatal("initial fingerprint does not match its own stored row")
	}

	// Append content and advance mtime: the file fingerprint must change.
	appendedAt := first.Add(time.Minute)
	writeSourceFile(t, dir, "transcript.jsonl", "line one\nline two\n", appendedAt)

	after := DefaultSourceMeta(session)
	if after.Size == before.Size && after.ModTime.Equal(before.ModTime) {
		t.Fatalf("fingerprint did not change after transcript modification: %+v", after)
	}
	if after.unchanged(row) {
		t.Fatal("unchanged() = true after the transcript changed; the session would be skipped instead of reindexed")
	}
}

// TestDefaultSourceMetaCodexRolloutPath preserves the Codex branch: Codex
// records its fingerprint under "rollout_path" (not "path"), and
// DefaultSourceMeta must keep resolving it.
func TestDefaultSourceMetaCodexRolloutPath(t *testing.T) {
	dir := t.TempDir()
	modTime := time.Date(2026, 12, 10, 14, 0, 0, 0, time.UTC)
	path := writeSourceFile(t, dir, "rollout.jsonl", "codex rollout", modTime)

	meta := DefaultSourceMeta(conversation.Session{
		ID:         "conv-codex",
		Provider:   conversation.ProviderCodex,
		Extensions: extensionsFor(t, map[string]string{"rollout_path": path}),
	})
	if meta.Path != path {
		t.Errorf("Codex Path = %q, want %q", meta.Path, path)
	}
	if meta.Size != int64(len("codex rollout")) {
		t.Errorf("Codex Size = %d, want %d", meta.Size, len("codex rollout"))
	}
}

// TestDefaultSourceMetaCodebuddyTranscriptPath covers CODEBUDDY-006 AC3's FTS
// half: CodeBuddy records the absolute transcript path under
// Extensions["transcript_path"], so DefaultSourceMeta fingerprints the real
// on-disk (path, size, mtime) instead of degrading to UpdatedAt.
func TestDefaultSourceMetaCodebuddyTranscriptPath(t *testing.T) {
	dir := t.TempDir()
	modTime := time.Date(2026, 12, 10, 14, 0, 0, 0, time.UTC)
	path := writeSourceFile(t, dir, "session.jsonl", "codebuddy transcript", modTime)
	updated := time.Date(2026, 12, 10, 13, 0, 0, 0, time.UTC)

	meta := DefaultSourceMeta(conversation.Session{
		ID:       "0b7c9d10-2e3f-4a5b-8c6d-7e8f90123456",
		Provider: conversation.ProviderCodebuddy,
		Extensions: extensionsFor(t, map[string]string{
			"source":          "codebuddy:0b7c9d10-2e3f-4a5b-8c6d-7e8f90123456",
			"transcript_path": path,
		}),
		UpdatedAt: updated,
	})
	if meta.Path != path {
		t.Errorf("Path = %q, want %q", meta.Path, path)
	}
	if meta.Size != int64(len("codebuddy transcript")) {
		t.Errorf("Size = %d, want %d", meta.Size, len("codebuddy transcript"))
	}
	if !meta.ModTime.Equal(modTime) {
		t.Errorf("ModTime = %s, want %s", meta.ModTime, modTime)
	}
	if !meta.UpdatedAt.Equal(updated) {
		t.Errorf("UpdatedAt = %s, want the session UpdatedAt %s", meta.UpdatedAt, updated)
	}
}

// TestDefaultSourceMetaCodebuddyFallsBackToUpdatedAt covers the fallback: a
// CodeBuddy session with no resolvable transcript keeps the UpdatedAt
// fingerprint rather than fabricating a file reading.
func TestDefaultSourceMetaCodebuddyFallsBackToUpdatedAt(t *testing.T) {
	updated := time.Date(2026, 12, 10, 13, 0, 0, 0, time.UTC)

	for _, tc := range []struct {
		name       string
		extensions json.RawMessage
	}{
		{
			name: "no transcript_path key",
			extensions: extensionsFor(t, map[string]string{
				"source": "codebuddy:conv",
			}),
		},
		{
			name: "stale transcript_path",
			extensions: extensionsFor(t, map[string]string{
				"transcript_path": filepath.Join(t.TempDir(), "does-not-exist.jsonl"),
			}),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			meta := DefaultSourceMeta(conversation.Session{
				ID:         "conv-codebuddy",
				Provider:   conversation.ProviderCodebuddy,
				Extensions: tc.extensions,
				UpdatedAt:  updated,
			})
			if meta.Path != "" {
				t.Errorf("Path = %q, want empty (no readable file)", meta.Path)
			}
			if meta.Size != 0 || !meta.ModTime.IsZero() {
				t.Errorf("Size/ModTime = %d/%s, want zero values", meta.Size, meta.ModTime)
			}
			if !meta.UpdatedAt.Equal(updated) {
				t.Errorf("UpdatedAt = %s, want %s", meta.UpdatedAt, updated)
			}
		})
	}
}

// TestDefaultSourceMetaCodebuddyTranscriptChangeInvalidates proves a transcript
// append changes the CodeBuddy fingerprint, so an index refresh reindexes
// instead of skipping the session.
func TestDefaultSourceMetaCodebuddyTranscriptChangeInvalidates(t *testing.T) {
	dir := t.TempDir()
	first := time.Date(2026, 12, 10, 14, 0, 0, 0, time.UTC)
	path := writeSourceFile(t, dir, "session.jsonl", "line one\n", first)
	session := conversation.Session{
		ID:         "conv-codebuddy",
		Provider:   conversation.ProviderCodebuddy,
		Extensions: extensionsFor(t, map[string]string{"transcript_path": path}),
		UpdatedAt:  first,
	}

	before := DefaultSourceMeta(session)
	if before.Path == "" {
		t.Fatal("initial SourceMeta has no path; the transcript fingerprint was not resolved")
	}
	row := sessionRow{
		sessionKey:  sessionKey(string(session.Provider), session.ID),
		provider:    string(session.Provider),
		sessionID:   session.ID,
		sourcePath:  before.Path,
		sourceSize:  before.Size,
		sourceMtime: before.ModTime.Unix(),
		updatedAt:   before.UpdatedAt.Unix(),
	}
	if !before.unchanged(row) {
		t.Fatal("initial fingerprint does not match its own stored row")
	}

	writeSourceFile(t, dir, "session.jsonl", "line one\nline two\n", first.Add(time.Minute))
	after := DefaultSourceMeta(session)
	if after.Size == before.Size && after.ModTime.Equal(before.ModTime) {
		t.Fatalf("fingerprint did not change after transcript modification: %+v", after)
	}
	if after.unchanged(row) {
		t.Fatal("unchanged() = true after the transcript changed; the session would be skipped instead of reindexed")
	}
}
