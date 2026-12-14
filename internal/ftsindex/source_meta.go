package ftsindex

import (
	"encoding/json"
	"os"

	"github.com/yaleh/meta-cc/internal/conversation"
)

// DefaultSourceMeta resolves SourceMeta for a session using the same
// Extensions-embedded file path each provider adapter already records
// (claudeprovider.FilePath / codexprovider.RolloutPath / agy "path" /
// codebuddy "transcript_path" — DIR-028/030, CODEBUDDY-006), then os.Stat's it
// for size/mtime. The generic "path" key is shared by Claude and agy; Codex
// records "rollout_path" and CodeBuddy "transcript_path", and each is selected
// explicitly. When no local file path is available (e.g. a Codex
// app-server-only thread with no rollout file, an agy session with no
// transcript or conversation DB on disk, a CodeBuddy session whose transcript
// could not be resolved, or the stat fails), it falls back to
// session.UpdatedAt as the invalidation fingerprint instead — see
// SourceMeta.unchanged.
func DefaultSourceMeta(session conversation.Session) SourceMeta {
	var ext struct {
		Path           string `json:"path"`
		RolloutPath    string `json:"rollout_path"`
		TranscriptPath string `json:"transcript_path"`
	}
	_ = json.Unmarshal(session.Extensions, &ext)
	path := ext.Path
	switch session.Provider {
	case conversation.ProviderCodex:
		path = ext.RolloutPath
	case conversation.ProviderCodebuddy:
		path = ext.TranscriptPath
	}

	if path != "" {
		if info, err := os.Stat(path); err == nil {
			return SourceMeta{Path: path, Size: info.Size(), ModTime: info.ModTime(), UpdatedAt: session.UpdatedAt}
		}
	}
	return SourceMeta{UpdatedAt: session.UpdatedAt}
}
