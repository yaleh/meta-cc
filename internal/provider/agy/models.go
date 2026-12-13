package agy

// Model/token enrichment: the bounded transcript head scan a metadata listing
// and a single-session lookup use to report the model, and the per-session
// token total derived from the loaded turns.

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"strings"

	"github.com/yaleh/meta-cc/internal/conversation"
)

// enrichSession fills the two metadata fields that live only in the
// transcript: the model (first non-empty model reported by a planner step) and
// the session-level cumulative token usage.
//
// It is deliberately best-effort. GetSession answers "does this session
// exist / what is its metadata"; a damaged transcript must not turn a metadata
// lookup into an error, and a caller that asks for the turns gets the
// line-numbered fail-closed diagnostic from LoadTurns instead. When the
// transcript cannot be read in full, the session is returned without a token
// total rather than with a partially-summed one.
func (p *Provider) enrichSession(ctx context.Context, session *conversation.Session) {
	if session.Model == "" {
		session.Model = p.sessionModel(session.ID)
	}
	turns, err := p.LoadTurns(ctx, session.ID)
	if err != nil {
		return
	}
	var usage conversation.TokenUsage
	for _, turn := range turns {
		usage.InputTokens += turn.TokenUsage.InputTokens
		usage.OutputTokens += turn.TokenUsage.OutputTokens
		usage.CacheTokens += turn.TokenUsage.CacheTokens
	}
	if usage.HasAny() {
		session.TokenUsage = usage
	}
}

// enrichSessionModels sets the reported model on every session that does not
// already carry one. Sessions without a readable transcript keep the zero
// value: like every other listing field, an absent model means "unknown", not
// an error.
func (p *Provider) enrichSessionModels(sessions []conversation.Session) {
	for i := range sessions {
		if sessions[i].Model != "" {
			continue
		}
		sessions[i].Model = p.sessionModel(sessions[i].ID)
	}
}

const (
	// modelScanMaxLines / modelScanMaxBytes bound the listing-time model
	// probe. The contract puts the model on the PLANNER_RESPONSE step that
	// follows the user input, so the first few lines carry it. The bounds
	// exist so one pathological transcript (e.g. a multi-megabyte user
	// prompt on line 1) cannot turn a metadata listing into a full content
	// read; giving up past the bound leaves the model unknown rather than
	// guessing.
	modelScanMaxLines = 64
	modelScanMaxBytes = 256 << 10
)

// sessionModel resolves the first non-empty model reported by the session's
// transcript. The compact transcript is authoritative; the full transcript is
// consulted only when the compact file is missing or reports no model, since a
// truncated line may be the one carrying the model.
func (p *Provider) sessionModel(sessionID string) string {
	if path, err := p.locator.TranscriptPath(sessionID); err == nil {
		if model := firstTranscriptModel(path); model != "" {
			return model
		}
	}
	if path, err := p.locator.TranscriptFullPath(sessionID); err == nil && path != "" {
		return firstTranscriptModel(path)
	}
	return ""
}

// firstTranscriptModel scans at most modelScanMaxLines lines / modelScanMaxBytes
// bytes for the first non-empty model value. It is tolerant by design: an
// unreadable file, a malformed line, or a line whose model field is not a
// string simply does not contribute a model (the strict, fail-closed parse
// lives in readTranscriptLines).
func firstTranscriptModel(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	reader := bufio.NewReader(io.LimitReader(f, modelScanMaxBytes))
	for line := 0; line < modelScanMaxLines; line++ {
		raw, readErr := reader.ReadBytes('\n')
		if len(raw) > 0 {
			trimmed := strings.TrimSpace(string(raw))
			if trimmed != "" {
				// A dedicated mini-struct keeps the model probe independent
				// of the token counters: a corrupt token value must not hide
				// the model from a metadata listing.
				var probe struct {
					Model string `json:"model"`
				}
				if err := json.Unmarshal([]byte(trimmed), &probe); err == nil {
					if model := strings.TrimSpace(probe.Model); model != "" {
						return model
					}
				}
			}
		}
		if readErr != nil {
			return ""
		}
	}
	return ""
}
