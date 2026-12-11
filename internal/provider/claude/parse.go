package claude

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"time"

	"github.com/yaleh/meta-cc/internal/locator/transcript"

	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/types"
)

// sessionFromEntries projects parsed message entries into a Session. It
// requires a non-empty slice (its callers have already ruled out the
// zero-entry case via sessionfile.ExclusionFor).
//
// Subagent attribution is derived from the transcript's PATH, not from its
// entries (see subagentPathInfo). IsSubagent is therefore definite for every
// record this function returns, never merely "unknown": true for a transcript
// filed directly inside a subagents/ directory, false for everything else.
// Lineage is set to LineageStatusChild in that same case, because the
// directory witnesses a parent edge; ParentThreadID names that parent when the
// path encodes it. The false case is left LineageStatusUnspecified rather than
// being claimed as a confirmed root, since the path rules out "subagent
// transcript" without positively asserting the absence of any parent.
func sessionFromEntries(file string, entries []types.SessionEntry) conversation.Session {
	first := entries[0]
	last := entries[len(entries)-1]
	createdAt, _ := time.Parse(time.RFC3339, first.Timestamp)
	tokenUsage := conversation.TokenUsage{}
	if last.Message != nil {
		tokenUsage = extractClaudeUsage(last.Message.Usage)
	}

	isSubagent, parentSessionID := subagentPathInfo(file)
	lineage := conversation.LineageStatusUnspecified
	if isSubagent {
		lineage = conversation.LineageStatusChild
	}

	ext, _ := json.Marshal(map[string]string{"path": file})
	return conversation.Session{
		// ID and the attribution fields below answer two different questions
		// about the same subagent transcript, and a consumer needs both: ID
		// is what the record is ADDRESSED by (the agent id, not the parent
		// uuid its entries carry — see sessionIDFor), while IsSubagent /
		// ParentThreadID are what say it CAME FROM a subagent and which
		// session spawned it.
		ID:             sessionIDFor(file, first),
		Provider:       conversation.ProviderClaude,
		Title:          entryText(&first),
		CWD:            first.CWD,
		Model:          messageModel(last.Message),
		ParentThreadID: parentSessionID,
		Lineage:        lineage,
		IsSubagent:     isSubagent,
		CreatedAt:      createdAt.UTC(),
		TokenUsage:     tokenUsage,
		Extensions:     ext,
	}
}

// sessionIDFor returns the id a transcript is addressed by.
//
// For an ordinary session that is the sessionId its entries carry. For a
// subagent transcript it is NOT: Claude Code writes the PARENT session's uuid
// into a subagent transcript's sessionId field and the subagent's own identity
// into the filename (agent-<agentId>.jsonl). Taking that field at face value
// would list every subagent under its parent's id — the listing would show
// duplicate ids, and the id it printed could not be handed back to any
// session_id-taking tool, which is the second half of
// gap-claude-listsessions-misses-subagents.
func sessionIDFor(file string, first types.SessionEntry) string {
	if agentID := transcript.SubagentIDFromPath(file); agentID != "" {
		return agentID
	}
	return first.SessionID
}

// NOTE(DIR-038): this hand-rolled bufio.NewReader + ReadBytes('\n') loop
// predates and duplicates the shape now crystallized in
// parser.ReadLineBounded (internal/parser/bounded_reader.go). Migrating it
// is tracked as optional/best-effort follow-up, not done here, to keep this
// task's diff scoped to closing the check-no-scanner violation in
// internal/provider/codex/appserver/client.go.
func parseClaudeEntries(file string) ([]types.SessionEntry, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var entries []types.SessionEntry
	reader := bufio.NewReader(f)
	for {
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			var entry types.SessionEntry
			if jsonErr := json.Unmarshal(line, &entry); jsonErr == nil && entry.IsMessage() {
				entries = append(entries, entry)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	return entries, nil
}
