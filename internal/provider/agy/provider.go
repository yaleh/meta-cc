// Package agy is the Google Antigravity CLI (agy) session provider.
//
// It reads the contract-confirmed agy session store described in
// tests/fixtures/agy/conversation-schema.json and
// docs/guides/integration.md ("Google Antigravity (agy) Integration
// Contract"): a summaries SQLite database for metadata, one SQLite database
// per conversation for the version identity, and the transcript JSONL files
// under brain/<conversation_id>/.system_generated/logs/ for message content.
//
// The provider is deliberately evidence-bound. It consumes only fields the
// contract documents, never assumes the Claude/Codex transcript shape, and
// fails closed with a diagnostic for an unsupported store version, a
// malformed transcript record, a permission error, or a session id that
// would escape the store.
package agy

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"

	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/locator"
	"github.com/yaleh/meta-cc/internal/provider"
)

var _ provider.Provider = (*Provider)(nil)

// Contract-confirmed store versions. See tests/fixtures/agy/conversation-schema.json:
// summaries.searchSchemaVersion = 3, conversation.userVersion = 1. A store
// advertising any other version is not one this provider was verified
// against, so it is rejected rather than parsed on a guess.
const (
	supportedSummariesVersion    = 3
	supportedConversationVersion = 1
)

// ErrUnsupportedVersion marks a store whose version identity is outside the
// verified contract. Callers can errors.Is it to distinguish "agy changed its
// format" from an I/O/schema failure.
var ErrUnsupportedVersion = errors.New("unsupported agy session-store version")

// ErrSessionNotFound reports that neither the summaries database nor the
// conversation/transcript layout names the requested session.
var ErrSessionNotFound = errors.New("agy session not found")

// Provider is the agy history provider. workingDir is the project boundary
// used to constrain listings, mirroring the Claude provider's project-scoped
// ListSessions: a session whose recorded workspace is a different project is
// excluded. A session with an unknown workspace (e.g. a transcript-only
// fixture) is kept rather than guessed at.
type Provider struct {
	locator    *locator.AgyLocator
	workingDir string

	mu       sync.Mutex
	warnings []string
}

// NewProvider builds an agy provider rooted at loc. workingDir may be empty,
// in which case listings are not project-constrained.
func NewProvider(loc *locator.AgyLocator, workingDir string) *Provider {
	return &Provider{locator: loc, workingDir: workingDir}
}

func (p *Provider) ID() conversation.ProviderID {
	return conversation.ProviderAgy
}

func (p *Provider) IsAvailable(context.Context) bool {
	return p.locator != nil && p.locator.Available()
}

// Warnings returns the per-session diagnostics accumulated by a listing (a
// summaries row that could not be scanned, for example). It mirrors the
// Claude/Codex providers' Warnings() so every provider answers "what did you
// quietly drop?" the same way.
func (p *Provider) Warnings() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.warnings...)
}

func (p *Provider) recordWarning(warning string) {
	p.mu.Lock()
	p.warnings = append(p.warnings, warning)
	p.mu.Unlock()
}

func (p *Provider) ListSessions(ctx context.Context) ([]conversation.Session, error) {
	sessions, warnings, err := p.ListSessionsFiltered(ctx, conversation.SessionFilter{})
	for _, warning := range warnings {
		p.recordWarning(warning)
	}
	return sessions, err
}

// ListSessionsFiltered lists agy sessions without loading any transcript
// content. Metadata comes from the summaries database when it is present and
// at the supported version; conversation/transcript-only sessions are
// enumerated from disk so a store whose summaries table is stale does not
// hide a real session.
func (p *Provider) ListSessionsFiltered(ctx context.Context, filter conversation.SessionFilter) ([]conversation.Session, []string, error) {
	if p.locator == nil || p.locator.Root() == "" {
		return nil, nil, fmt.Errorf("agy locator has no root: set %s or ensure $HOME is available", locator.AgyRootEnv)
	}

	var sessions []conversation.Session
	var warnings []string
	seen := make(map[string]struct{})

	summaries := p.locator.SummariesDB()
	if _, err := os.Stat(summaries); err == nil {
		listed, rowWarnings, err := readSummaries(ctx, summaries)
		if err != nil {
			return nil, nil, err
		}
		warnings = append(warnings, rowWarnings...)
		for _, session := range listed {
			sessions = append(sessions, session)
			seen[session.ID] = struct{}{}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, nil, fmt.Errorf("agy summaries database %s: %w", summaries, err)
	}

	ids, err := p.locator.ListSessionIDs()
	if err != nil {
		return nil, nil, err
	}
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		session, ok := p.sessionFromFiles(id)
		if !ok {
			continue
		}
		sessions = append(sessions, session)
	}

	sessions = p.filterByProject(sessions)
	sessions = conversation.ApplyFilter(sessions, filter)
	conversation.SortSessionsDeterministic(sessions)
	return sessions, warnings, nil
}

// filterByProject drops sessions whose recorded workspace is a *different*
// project than the one this provider was built for. Unknown workspaces are
// kept: absence of boundary evidence must not be read as a mismatch.
func (p *Provider) filterByProject(sessions []conversation.Session) []conversation.Session {
	if p.workingDir == "" {
		return sessions
	}
	boundary := locator.PhysicalPath(p.workingDir)
	out := sessions[:0]
	for _, session := range sessions {
		if session.CWD != "" && locator.PhysicalPath(session.CWD) != boundary {
			continue
		}
		out = append(out, session)
	}
	return out
}

func (p *Provider) GetSession(ctx context.Context, sessionID string) (conversation.Session, error) {
	if err := p.validate(sessionID); err != nil {
		return conversation.Session{}, err
	}

	summaries := p.locator.SummariesDB()
	if _, err := os.Stat(summaries); err == nil {
		session, found, err := readSummary(ctx, summaries, sessionID)
		if err != nil {
			return conversation.Session{}, err
		}
		if found {
			return session, nil
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return conversation.Session{}, fmt.Errorf("agy summaries database %s: %w", summaries, err)
	}

	if session, ok := p.sessionFromFiles(sessionID); ok {
		return session, nil
	}
	return conversation.Session{}, fmt.Errorf("%w: %q under %s", ErrSessionNotFound, sessionID, p.locator.Root())
}

// sessionFromFiles builds best-effort metadata for a conversation that has no
// summaries row, from the contract-confirmed on-disk layout and file
// timestamps only.
func (p *Provider) sessionFromFiles(sessionID string) (conversation.Session, bool) {
	var modTime time.Time
	found := false

	if path, err := p.locator.ConversationDB(sessionID); err == nil {
		if info, statErr := os.Stat(path); statErr == nil {
			modTime = info.ModTime()
			found = true
		}
	}
	if path, err := p.locator.TranscriptPath(sessionID); err == nil {
		if info, statErr := os.Stat(path); statErr == nil {
			if modTime.IsZero() || info.ModTime().After(modTime) {
				modTime = info.ModTime()
			}
			found = true
		}
	}
	if !found {
		return conversation.Session{}, false
	}

	ext, _ := json.Marshal(map[string]string{
		"app_data_dir": "antigravity-cli",
		"source":       "agy:" + sessionID,
	})
	return conversation.Session{
		ID:         sessionID,
		Provider:   conversation.ProviderAgy,
		UpdatedAt:  modTime.UTC(),
		CreatedAt:  modTime.UTC(),
		Extensions: ext,
	}, true
}

func (p *Provider) LoadTurns(ctx context.Context, sessionID string) ([]conversation.Turn, error) {
	_ = ctx
	if err := p.validate(sessionID); err != nil {
		return nil, err
	}

	// The per-conversation database is the contract's version identity.
	// Validate it when it exists; a transcript-only fixture has no version to
	// check, so it is parsed as-is rather than rejected.
	if dbPath, err := p.locator.ConversationDB(sessionID); err == nil {
		if _, statErr := os.Stat(dbPath); statErr == nil {
			if err := validateConversationVersion(ctx, dbPath); err != nil {
				return nil, err
			}
		} else if !errors.Is(statErr, os.ErrNotExist) {
			return nil, fmt.Errorf("agy conversation database %s: %w", dbPath, statErr)
		}
	}

	transcript, err := p.locator.TranscriptPath(sessionID)
	if err != nil {
		return nil, err
	}
	fullTranscript, _ := p.locator.TranscriptFullPath(sessionID)

	if _, err := os.Stat(transcript); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("agy transcript %s: %w", transcript, err)
		}
		if fullTranscript == "" {
			return nil, fmt.Errorf("%w: %q has no transcript at %s", ErrSessionNotFound, sessionID, transcript)
		}
		if _, err := os.Stat(fullTranscript); err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				return nil, fmt.Errorf("agy transcript %s: %w", fullTranscript, err)
			}
			return nil, fmt.Errorf("%w: %q has no transcript at %s or %s", ErrSessionNotFound, sessionID, transcript, fullTranscript)
		}
		return parseTranscript(fullTranscript, "")
	}
	return parseTranscript(transcript, fullTranscript)
}

func (p *Provider) validate(sessionID string) error {
	if p.locator == nil || p.locator.Root() == "" {
		return fmt.Errorf("agy locator has no root: set %s or ensure $HOME is available", locator.AgyRootEnv)
	}
	return p.locator.ValidateSessionID(sessionID)
}

// validateConversationVersion reads PRAGMA user_version from the
// contract-confirmed per-conversation database and rejects anything outside
// this provider's verified version.
func validateConversationVersion(ctx context.Context, path string) error {
	db, err := sql.Open("sqlite", readOnlyDSN(path))
	if err != nil {
		return fmt.Errorf("agy conversation database %s: %w", path, err)
	}
	defer db.Close()

	var version int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("agy conversation database %s: read user_version: %w", path, err)
	}
	if version != supportedConversationVersion {
		return fmt.Errorf("%w: conversation database %s reports user_version=%d (this meta-cc build was verified against %d)",
			ErrUnsupportedVersion, path, version, supportedConversationVersion)
	}
	return nil
}

func readOnlyDSN(path string) string {
	return "file:" + path + "?mode=ro"
}

// summariesRow is one conversation_summaries row projected onto the fields
// the verified contract documents.
type summariesRow struct {
	ID            string
	Title         string
	WorkspaceURIs string
	LastModified  string
}

func readSummaries(ctx context.Context, path string) ([]conversation.Session, []string, error) {
	db, err := sql.Open("sqlite", readOnlyDSN(path))
	if err != nil {
		return nil, nil, fmt.Errorf("agy summaries database %s: %w", path, err)
	}
	defer db.Close()

	if err := validateSummariesVersion(ctx, db, path); err != nil {
		return nil, nil, err
	}

	rows, err := db.QueryContext(ctx,
		`SELECT conversation_id, COALESCE(title, ''), COALESCE(workspace_uris, ''), COALESCE(last_modified_time, '')
		 FROM conversation_summaries`)
	if err != nil {
		return nil, nil, fmt.Errorf("agy summaries database %s: query conversation_summaries: %w", path, err)
	}
	defer rows.Close()

	var sessions []conversation.Session
	var warnings []string
	for rows.Next() {
		var row summariesRow
		if err := rows.Scan(&row.ID, &row.Title, &row.WorkspaceURIs, &row.LastModified); err != nil {
			warnings = append(warnings, fmt.Sprintf("agy summaries: skipped unreadable row: %v", err))
			continue
		}
		if !locator.IsValidAgySessionID(row.ID) {
			warnings = append(warnings, fmt.Sprintf("agy summaries: skipped row with unsafe conversation id %q", row.ID))
			continue
		}
		sessions = append(sessions, sessionFromRow(row))
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("agy summaries database %s: %w", path, err)
	}
	return sessions, warnings, nil
}

func readSummary(ctx context.Context, path, sessionID string) (conversation.Session, bool, error) {
	db, err := sql.Open("sqlite", readOnlyDSN(path))
	if err != nil {
		return conversation.Session{}, false, fmt.Errorf("agy summaries database %s: %w", path, err)
	}
	defer db.Close()

	if err := validateSummariesVersion(ctx, db, path); err != nil {
		return conversation.Session{}, false, err
	}

	var row summariesRow
	err = db.QueryRowContext(ctx,
		`SELECT conversation_id, COALESCE(title, ''), COALESCE(workspace_uris, ''), COALESCE(last_modified_time, '')
		 FROM conversation_summaries WHERE conversation_id = ?`, sessionID).
		Scan(&row.ID, &row.Title, &row.WorkspaceURIs, &row.LastModified)
	if errors.Is(err, sql.ErrNoRows) {
		return conversation.Session{}, false, nil
	}
	if err != nil {
		return conversation.Session{}, false, fmt.Errorf("agy summaries database %s: query conversation %q: %w", path, sessionID, err)
	}
	return sessionFromRow(row), true, nil
}

func validateSummariesVersion(ctx context.Context, db *sql.DB, path string) error {
	var version int
	if err := db.QueryRowContext(ctx, "SELECT version FROM search_schema_version LIMIT 1").Scan(&version); err != nil {
		return fmt.Errorf("agy summaries database %s: read search_schema_version: %w", path, err)
	}
	if version != supportedSummariesVersion {
		return fmt.Errorf("%w: summaries database %s reports search_schema_version=%d (this meta-cc build was verified against %d)",
			ErrUnsupportedVersion, path, version, supportedSummariesVersion)
	}
	return nil
}

func sessionFromRow(row summariesRow) conversation.Session {
	updated := parseAgyTime(row.LastModified)
	cwd := locator.ParseAgyWorkspaceURI(row.WorkspaceURIs)
	ext, _ := json.Marshal(map[string]string{
		"app_data_dir": "antigravity-cli",
		"source":       "agy:" + row.ID,
	})
	return conversation.Session{
		ID:         row.ID,
		Provider:   conversation.ProviderAgy,
		Title:      row.Title,
		CWD:        cwd,
		UpdatedAt:  updated,
		CreatedAt:  updated,
		Extensions: ext,
	}
}

// parseAgyTime accepts the timestamp shapes the verified store emits. A value
// that matches neither is left zero (best-effort metadata, never fatal for a
// listing).
func parseAgyTime(value string) time.Time {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}
	}
	for _, layout := range []string{
		time.RFC3339Nano,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
	} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.UTC()
		}
	}
	return time.Time{}
}

// transcriptRecord is the contract-documented transcript line. Only the
// fields listed in tests/fixtures/agy/README.md are consumed; anything else
// on the line is not guessed at.
type transcriptRecord struct {
	StepIndex       int              `json:"step_index"`
	Source          string           `json:"source"`
	Type            string           `json:"type"`
	Status          string           `json:"status"`
	CreatedAt       string           `json:"created_at"`
	Content         string           `json:"content"`
	Thinking        string           `json:"thinking"`
	ToolCalls       []transcriptCall `json:"tool_calls"`
	Error           string           `json:"error"`
	TruncatedFields []string         `json:"truncated_fields"`
}

type transcriptCall struct {
	Name string          `json:"name"`
	Args json.RawMessage `json:"args"`
}

type transcriptLine struct {
	lineNo int
	raw    []byte
	record transcriptRecord
}

// parseTranscript converts the contract-confirmed transcript JSONL into the
// canonical conversation model.
//
// compactPath is the primary transcript; when a record declares
// truncated_fields, the same step is re-read from fullPath
// (transcript_full.jsonl) per the contract's consumption rule. A malformed
// JSON line, a record with no type, or a missing full-transcript replacement
// is a hard, line-numbered error: a damaged transcript must never be silently
// projected into a partial conversation.
func parseTranscript(compactPath, fullPath string) ([]conversation.Turn, error) {
	lines, err := readTranscriptLines(compactPath)
	if err != nil {
		return nil, err
	}

	var truncated []int
	for i, line := range lines {
		if len(line.record.TruncatedFields) > 0 {
			truncated = append(truncated, i)
		}
	}
	if len(truncated) > 0 {
		if fullPath == "" {
			return nil, fmt.Errorf("agy transcript %s: %d record(s) declare truncated_fields but no transcript_full.jsonl is available",
				compactPath, len(truncated))
		}
		full, err := readTranscriptLines(fullPath)
		if err != nil {
			return nil, err
		}
		byStep := make(map[int]transcriptLine, len(full))
		for _, line := range full {
			byStep[line.record.StepIndex] = line
		}
		for _, index := range truncated {
			replacement, ok := byStep[lines[index].record.StepIndex]
			if !ok {
				return nil, fmt.Errorf("agy transcript %s: line %d (step %d) declares truncated_fields but %s has no record for that step",
					compactPath, lines[index].lineNo, lines[index].record.StepIndex, fullPath)
			}
			lines[index] = replacement
		}
	}

	return buildTurns(lines), nil
}

func readTranscriptLines(path string) ([]transcriptLine, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("agy transcript %s: %w", path, err)
	}
	defer f.Close()

	var lines []transcriptLine
	reader := bufio.NewReader(f)
	lineNo := 0
	for {
		raw, readErr := reader.ReadBytes('\n')
		if len(raw) > 0 {
			lineNo++
			trimmed := strings.TrimSpace(string(raw))
			if trimmed != "" {
				var record transcriptRecord
				if err := json.Unmarshal(raw, &record); err != nil {
					return nil, fmt.Errorf("agy transcript %s: line %d: malformed JSON record: %w", path, lineNo, err)
				}
				if strings.TrimSpace(record.Type) == "" {
					return nil, fmt.Errorf("agy transcript %s: line %d: record has no type field", path, lineNo)
				}
				lines = append(lines, transcriptLine{lineNo: lineNo, raw: append([]byte(nil), raw...), record: record})
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return nil, fmt.Errorf("agy transcript %s: line %d: %w", path, lineNo+1, readErr)
		}
	}
	return lines, nil
}

// buildTurns groups the flat step stream into canonical Turns: a USER_INPUT
// starts a turn; planner/system/generic/error steps attach to it (or start a
// turn themselves when the transcript begins mid-stream). Tool calls from a
// PLANNER_RESPONSE are paired with the following GENERIC result rows.
func buildTurns(lines []transcriptLine) []conversation.Turn {
	var turns []conversation.Turn
	var current *conversation.Turn

	flush := func() {
		if current != nil {
			turns = append(turns, *current)
			current = nil
		}
	}
	open := func(step int, ts time.Time) *conversation.Turn {
		current = &conversation.Turn{
			ID:        fmt.Sprintf("agy-step-%d", step),
			Timestamp: ts,
			Items:     []conversation.Item{},
		}
		return current
	}

	for _, line := range lines {
		record := line.record
		ts := parseAgyTime(record.CreatedAt)

		switch record.Type {
		case "USER_INPUT":
			flush()
			turn := open(record.StepIndex, ts)
			turn.UserText = record.Content
			turn.Items = append(turn.Items, conversation.Item{
				Kind:      conversation.ItemKindUserMessage,
				Role:      "user",
				Text:      record.Content,
				Timestamp: ts,
				Source:    "agy:transcript",
			})

		case "PLANNER_RESPONSE":
			if current == nil {
				open(record.StepIndex, ts)
			}
			if record.Thinking != "" {
				current.Items = append(current.Items, conversation.Item{
					Kind:      conversation.ItemKindReasoning,
					Text:      record.Thinking,
					Timestamp: ts,
					Source:    "agy:transcript",
				})
			}
			if record.Content != "" {
				current.AssistantText += record.Content
				current.Items = append(current.Items, conversation.Item{
					Kind:      conversation.ItemKindAgentMessage,
					Role:      "assistant",
					Text:      record.Content,
					Timestamp: ts,
					Source:    "agy:transcript",
				})
			}
			for i, call := range record.ToolCalls {
				id := fmt.Sprintf("agy-step-%d-call-%d", record.StepIndex, i)
				input := normalizeToolArgs(call.Args)
				current.ToolCalls = append(current.ToolCalls, conversation.ToolCall{
					ID:        id,
					Name:      call.Name,
					Input:     input,
					Timestamp: ts,
				})
				current.Items = append(current.Items, conversation.Item{
					Kind:       conversation.ItemKindToolCall,
					Role:       "assistant",
					ID:         id,
					ToolCallID: id,
					ToolName:   call.Name,
					Input:      input,
					Timestamp:  ts,
					Source:     "agy:transcript",
				})
			}

		case "SYSTEM_MESSAGE":
			if current == nil {
				open(record.StepIndex, ts)
			}
			current.Items = append(current.Items, conversation.Item{
				Kind:      conversation.ItemKindAgentMessage,
				Role:      "system",
				Phase:     conversation.PhaseCommentary,
				Text:      record.Content,
				Timestamp: ts,
				Source:    "agy:transcript",
			})

		case "GENERIC":
			if current == nil {
				open(record.StepIndex, ts)
			}
			attachToolResult(current, record.Content, record.Status, ts)

		case "ERROR_MESSAGE":
			if current == nil {
				open(record.StepIndex, ts)
			}
			current.Status = conversation.TurnStatusFailed
			text := record.Error
			if text == "" {
				text = record.Content
			}
			current.Items = append(current.Items, conversation.Item{
				Kind:      conversation.ItemKindAgentMessage,
				Role:      "system",
				Text:      text,
				IsError:   true,
				Timestamp: ts,
				Source:    "agy:transcript",
			})
			markPendingCallFailed(current, text)

		default:
			// Not a shape this provider was verified against: preserve the
			// original line as an unknown item rather than dropping or
			// reinterpreting it.
			if current == nil {
				open(record.StepIndex, ts)
			}
			current.Items = append(current.Items, conversation.NewRawItem(conversation.ItemKindUnknown, ts, line.raw))
		}

		mergeStatus(current, record)
	}

	flush()
	return turns
}

func attachToolResult(turn *conversation.Turn, output, status string, ts time.Time) {
	isError := status == "ERROR"
	call := lastPendingCall(turn)
	if call == nil {
		turn.Items = append(turn.Items, conversation.Item{
			Kind:      conversation.ItemKindToolResult,
			Output:    output,
			IsError:   isError,
			Timestamp: ts,
			Source:    "agy:transcript",
		})
		return
	}
	call.Output = output
	call.IsError = isError
	turn.Items = append(turn.Items, conversation.Item{
		Kind:       conversation.ItemKindToolResult,
		ID:         call.ID,
		ToolCallID: call.ID,
		ToolName:   call.Name,
		Output:     output,
		IsError:    isError,
		Timestamp:  ts,
		Source:     "agy:transcript",
	})
}

func lastPendingCall(turn *conversation.Turn) *conversation.ToolCall {
	for i := len(turn.ToolCalls) - 1; i >= 0; i-- {
		if turn.ToolCalls[i].Output == "" && !turn.ToolCalls[i].IsError {
			return &turn.ToolCalls[i]
		}
	}
	return nil
}

func markPendingCallFailed(turn *conversation.Turn, message string) {
	call := lastPendingCall(turn)
	if call == nil {
		return
	}
	call.Output = message
	call.IsError = true
}

func mergeStatus(turn *conversation.Turn, record transcriptRecord) {
	if turn == nil {
		return
	}
	switch record.Status {
	case "ERROR":
		turn.Status = conversation.TurnStatusFailed
	case "RUNNING":
		if turn.Status != conversation.TurnStatusFailed {
			turn.Status = conversation.TurnStatusInProgress
		}
	case "DONE":
		if turn.Status != conversation.TurnStatusFailed {
			turn.Status = conversation.TurnStatusCompleted
		}
	}
}

// normalizeToolArgs keeps tool arguments JSON-shaped for the canonical
// ToolCall.Input field. The contract notes that string argument values may be
// JSON-quoted, so a quoted JSON object is unwrapped; any other string is
// preserved as a JSON string value rather than dropped.
func normalizeToolArgs(args json.RawMessage) json.RawMessage {
	trimmed := strings.TrimSpace(string(args))
	if trimmed == "" {
		return nil
	}
	var asString string
	if err := json.Unmarshal(args, &asString); err == nil {
		inner := strings.TrimSpace(asString)
		if inner != "" && json.Valid([]byte(inner)) {
			return json.RawMessage(inner)
		}
		encoded, err := json.Marshal(asString)
		if err == nil {
			return json.RawMessage(encoded)
		}
	}
	return append(json.RawMessage(nil), args...)
}
