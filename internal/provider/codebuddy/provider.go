// Package codebuddy is the CodeBuddy CLI session provider.
//
// It reads the transcript-only store verified in CODEBUDDY-001 and documented
// in docs/reference/codebuddy-history-model.md /
// tests/fixtures/codebuddy/conversation-schema.json. Unlike agy (summaries DB)
// and Codex (state SQLite), CodeBuddy has no metadata database: every session
// fact is derived from projects/<encoded-cwd>/<sessionId>.jsonl.
//
// The provider is deliberately evidence-bound:
//
//   - It consumes only record types and fields the contract documents.
//   - A malformed JSON line, a record with no type, a non-integer timestamp,
//     or a function_call.arguments value that is not a JSON-encoded string
//     fails closed with the transcript path and line number rather than being
//     coerced to a zero value.
//   - Tool calls and results are paired by callId, never by adjacency; an
//     unmatched call/result and a call/result name mismatch are preserved and
//     reported through the shared provider.WarningRecorder.
//   - A record type the contract does not model is preserved as
//     conversation.ItemKindUnknown (capped raw payload), never dropped.
//   - The project boundary is path.WithinProject, an exact physical-path
//     comparison, so a sibling/worktree directory that merely shares a name
//     is not admitted.
package codebuddy

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yaleh/meta-cc/internal/conversation"
	cb "github.com/yaleh/meta-cc/internal/locator/codebuddy"
	projpath "github.com/yaleh/meta-cc/internal/locator/path"
	"github.com/yaleh/meta-cc/internal/provider"
)

var _ provider.Provider = (*Provider)(nil)

// ErrSessionNotFound aliases the locator's sentinel so callers of this
// package can errors.Is it without importing the locator.
var ErrSessionNotFound = cb.ErrSessionNotFound

// Provider is the CodeBuddy history provider. workingDir is the project
// boundary used to constrain listings: a session whose recorded cwd is a
// different physical project is excluded. An empty workingDir means "no
// boundary requested"; a session with no recorded cwd is kept as unknown
// rather than guessed at.
type Provider struct {
	locator    *cb.Locator
	workingDir string

	// WarningRecorder holds the per-file/per-session diagnostics a listing or
	// parse would otherwise have to drop silently (a corrupt transcript that
	// was skipped, an unmatched tool call, a call/result name mismatch). It is
	// the same shared accumulator every provider answers Warnings() with.
	provider.WarningRecorder
}

// NewProvider builds a CodeBuddy provider rooted at loc. workingDir may be
// empty, in which case listings are not project-constrained.
func NewProvider(loc *cb.Locator, workingDir string) *Provider {
	return &Provider{locator: loc, workingDir: workingDir}
}

func (p *Provider) ID() conversation.ProviderID {
	return conversation.ProviderCodebuddy
}

func (p *Provider) IsAvailable(context.Context) bool {
	return p.locator != nil && p.locator.Available()
}

func (p *Provider) ListSessions(ctx context.Context) ([]conversation.Session, error) {
	_ = ctx
	if p.locator == nil || p.locator.Root() == "" {
		return nil, fmt.Errorf("codebuddy locator has no root: set %s or ensure $HOME is available", cb.CodebuddyRootEnv)
	}

	dirs, err := p.locator.ListProjectDirs()
	if err != nil {
		return nil, err
	}

	var sessions []conversation.Session
	for _, dir := range dirs {
		entries, readErr := os.ReadDir(dir)
		if readErr != nil {
			// An unreadable project directory is a diagnostic, not a reason to
			// hide every other project: record it and continue.
			p.Record(fmt.Sprintf("codebuddy project directory %s: %v", dir, readErr))
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".jsonl") {
				continue
			}
			id := strings.TrimSuffix(entry.Name(), ".jsonl")
			if err := p.locator.ValidateSessionID(id); err != nil {
				p.Record(fmt.Sprintf("codebuddy transcript %s: %v", entry.Name(), err))
				continue
			}
			data, parseErr := parseTranscript(filepath.Join(dir, entry.Name()))
			if parseErr != nil {
				p.Record(parseErr.Error())
				continue
			}
			if !projpath.WithinProject(data.cwd, p.workingDir) {
				continue
			}
			session := conversation.Session{
				ID:        id,
				Provider:  conversation.ProviderCodebuddy,
				CWD:       data.cwd,
				CreatedAt: data.createdAt,
				UpdatedAt: data.updatedAt,
			}
			sessions = append(sessions, session)
		}
	}
	conversation.SortSessionsDeterministic(sessions)
	return sessions, nil
}

func (p *Provider) GetSession(ctx context.Context, sessionID string) (conversation.Session, error) {
	_ = ctx
	transcript, err := p.transcript(sessionID)
	if err != nil {
		return conversation.Session{}, err
	}
	data, err := parseTranscript(transcript)
	if err != nil {
		return conversation.Session{}, err
	}
	session := conversation.Session{
		ID:        sessionID,
		Provider:  conversation.ProviderCodebuddy,
		CWD:       data.cwd,
		CreatedAt: data.createdAt,
		UpdatedAt: data.updatedAt,
	}
	if !projpath.WithinProject(session.CWD, p.workingDir) {
		return conversation.Session{}, fmt.Errorf("%w: %q is outside project %s", ErrSessionNotFound, sessionID, p.workingDir)
	}
	return session, nil
}

func (p *Provider) LoadTurns(ctx context.Context, sessionID string) ([]conversation.Turn, error) {
	_ = ctx
	transcript, err := p.transcript(sessionID)
	if err != nil {
		return nil, err
	}
	data, err := parseTranscript(transcript)
	if err != nil {
		return nil, err
	}
	p.Record(data.warnings...)
	if !projpath.WithinProject(data.cwd, p.workingDir) {
		return nil, fmt.Errorf("%w: %q is outside project %s", ErrSessionNotFound, sessionID, p.workingDir)
	}
	return data.turns, nil
}

// transcript validates the session id and resolves its file. The locator
// validation is the fail-closed gate for "../..", separators, and absolute
// paths before any join.
func (p *Provider) transcript(sessionID string) (string, error) {
	if p.locator == nil || p.locator.Root() == "" {
		return "", fmt.Errorf("codebuddy locator has no root: set %s or ensure $HOME is available", cb.CodebuddyRootEnv)
	}
	if err := p.locator.ValidateSessionID(sessionID); err != nil {
		return "", err
	}
	return p.locator.FindTranscript(sessionID)
}

// --- transcript parsing -----------------------------------------------------

// record is the union of the contract-confirmed transcript record shapes.
// Only fields the provider projects are declared; everything else is ignored
// by encoding/json. Unknown record types still decode into this struct (their
// "type" is preserved) and are retained as raw Items.
type record struct {
	Type      string `json:"type"`
	ID        string `json:"id"`
	ParentID  string `json:"parentId"`
	Timestamp int64  `json:"timestamp"` // unix epoch milliseconds
	SessionID string `json:"sessionId"`
	CWD       string `json:"cwd"`

	Role       string      `json:"role"`
	Status     string      `json:"status"`
	Content    []textBlock `json:"content"`
	RawContent []textBlock `json:"rawContent"`

	CallID    string          `json:"callId"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
	Output    *outputBlock    `json:"output"`

	ProviderData providerData `json:"providerData"`
}

type textBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type outputBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type providerData struct {
	Model string `json:"model"`
}

// rawRecord is one non-blank transcript line with its physical line number.
type rawRecord struct {
	line int
	raw  []byte
	rec  record
}

// sessionData is everything one transcript yields: turns, the listing
// metadata derivable without a metadata DB, and non-fatal diagnostics.
type sessionData struct {
	turns     []conversation.Turn
	cwd       string
	createdAt time.Time
	updatedAt time.Time
	warnings  []string
}

// parseTranscript reads the JSONL transcript at path and materializes turns.
//
// Listing metadata is derived here too (CODEBUDDY-001 "Session metadata"):
// CWD is the first non-empty cwd on a content record, CreatedAt the first
// record timestamp, UpdatedAt the last. Title/Model/TokenUsage are projection
// concerns of a later slice and are left at their zero values here.
func parseTranscript(path string) (sessionData, error) {
	records, err := readRecords(path)
	if err != nil {
		return sessionData{}, err
	}

	b := newBuilder(path)
	for _, rr := range records {
		b.observeMetadata(rr)
		if err := b.apply(rr); err != nil {
			return sessionData{}, err
		}
	}
	b.finish()
	return sessionData{
		turns:     b.turns,
		cwd:       b.cwd,
		createdAt: b.createdAt,
		updatedAt: b.updatedAt,
		warnings:  b.warnings,
	}, nil
}

// readRecords parses every non-blank line, failing closed with the path and
// physical line number on malformed JSON, a missing type field, or a typed
// field that carries the wrong JSON kind (e.g. "timestamp": "...").
func readRecords(path string) ([]rawRecord, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("codebuddy transcript %s: %w", path, err)
	}
	defer f.Close()

	var records []rawRecord
	reader := bufio.NewReader(f)
	lineNo := 0
	for {
		raw, readErr := reader.ReadBytes('\n')
		if len(raw) > 0 {
			lineNo++
			if strings.TrimSpace(string(raw)) != "" {
				var rec record
				if err := json.Unmarshal(raw, &rec); err != nil {
					var typeErr *json.UnmarshalTypeError
					if errors.As(err, &typeErr) {
						return nil, fmt.Errorf("codebuddy transcript %s: line %d: invalid %q value: %w", path, lineNo, typeErr.Field, err)
					}
					return nil, fmt.Errorf("codebuddy transcript %s: line %d: malformed JSON record: %w", path, lineNo, err)
				}
				if strings.TrimSpace(rec.Type) == "" {
					return nil, fmt.Errorf("codebuddy transcript %s: line %d: record has no type field", path, lineNo)
				}
				records = append(records, rawRecord{line: lineNo, raw: append([]byte(nil), raw...), rec: rec})
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return nil, fmt.Errorf("codebuddy transcript %s: line %d: %w", path, lineNo+1, readErr)
		}
	}
	return records, nil
}

// callRef locates a tool-call Item inside the turn slice. Indexes are used
// instead of pointers because appending to a turn's Items can reallocate.
type callRef struct {
	turn    int
	item    int
	name    string
	line    int
	matched bool
}

type builder struct {
	path  string
	turns []conversation.Turn
	cur   int // index into turns; -1 when no turn is open
	calls map[string]*callRef
	order []*callRef // call registration order, for deterministic warnings

	cwd       string
	createdAt time.Time
	updatedAt time.Time
	warnings  []string
}

func newBuilder(path string) *builder {
	return &builder{path: path, cur: -1, calls: make(map[string]*callRef)}
}

func timestamp(ms int64) time.Time {
	if ms <= 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms).UTC()
}

func (b *builder) observeMetadata(rr rawRecord) {
	if b.cwd == "" && rr.rec.CWD != "" {
		b.cwd = rr.rec.CWD
	}
	ts := timestamp(rr.rec.Timestamp)
	if ts.IsZero() {
		return
	}
	if b.createdAt.IsZero() || ts.Before(b.createdAt) {
		b.createdAt = ts
	}
	if b.updatedAt.IsZero() || ts.After(b.updatedAt) {
		b.updatedAt = ts
	}
}

func (b *builder) ensureTurn(id string, ts time.Time) int {
	if b.cur < 0 {
		if id == "" {
			id = fmt.Sprintf("codebuddy-turn-%d", len(b.turns)+1)
		}
		b.turns = append(b.turns, conversation.Turn{ID: id, Timestamp: ts})
		b.cur = len(b.turns) - 1
	}
	return b.cur
}

func (b *builder) appendItem(item conversation.Item) int {
	turn := b.ensureTurn("", item.Timestamp)
	b.turns[turn].Items = append(b.turns[turn].Items, item)
	return len(b.turns[turn].Items) - 1
}

// apply routes one transcript record to its Item, preserving turn order.
func (b *builder) apply(rr rawRecord) error {
	rec := rr.rec
	ts := timestamp(rec.Timestamp)

	switch rec.Type {
	case "session-meta", "ai-title", "summary", "context-usage",
		"model-usage", "turn-metrics", "file-history-snapshot":
		// Envelope/metadata/derived records: not part of the turn Item
		// stream (see the history-model reference). They are consumed for
		// listing metadata by observeMetadata and never presented as a
		// message or tool event.
		return nil

	case "message":
		role := rec.Role
		if role == "user" {
			// A user message is the turn boundary (the agy parser's rule).
			b.cur = -1
			b.ensureTurn(rec.ID, ts)
			b.appendItem(conversation.Item{
				ID:        rec.ID,
				Kind:      conversation.ItemKindUserMessage,
				Role:      "user",
				Text:      joinBlocks(rec.Content, "input_text"),
				Timestamp: ts,
				Source:    "codebuddy:transcript",
			})
			return nil
		}
		kind := conversation.ItemKindAgentMessage
		if role != "assistant" {
			// A role the contract does not model is preserved raw rather
			// than mislabeled as assistant.
			b.appendItem(conversation.NewRawItem(conversation.ItemKindUnknown, ts, rr.raw))
			return nil
		}
		b.appendItem(conversation.Item{
			ID:        rec.ID,
			Kind:      kind,
			Role:      role,
			Text:      joinBlocks(rec.Content, "output_text"),
			Timestamp: ts,
			Source:    "codebuddy:transcript",
		})
		return nil

	case "reasoning":
		b.appendItem(conversation.Item{
			ID:        rec.ID,
			Kind:      conversation.ItemKindReasoning,
			Text:      joinBlocks(rec.RawContent, "reasoning_text"),
			Timestamp: ts,
			Source:    "codebuddy:reasoning",
		})
		return nil

	case "function_call":
		input, err := decodeArguments(rec.Arguments)
		if err != nil {
			return fmt.Errorf("codebuddy transcript %s: line %d: function_call arguments: %w", b.path, rr.line, err)
		}
		idx := b.appendItem(conversation.Item{
			ID:         rec.CallID,
			Kind:       conversation.ItemKindToolCall,
			ToolCallID: rec.CallID,
			ToolName:   rec.Name,
			Input:      input,
			Timestamp:  ts,
			Source:     "codebuddy:function_call",
		})
		ref := &callRef{turn: b.cur, item: idx, name: rec.Name, line: rr.line}
		if rec.CallID == "" {
			b.warnings = append(b.warnings, fmt.Sprintf("codebuddy transcript %s: line %d: function_call has no callId; it cannot be paired", b.path, rr.line))
		} else if _, dup := b.calls[rec.CallID]; dup {
			b.warnings = append(b.warnings, fmt.Sprintf("codebuddy transcript %s: line %d: duplicate callId %q; the first call keeps the pairing", b.path, rr.line, rec.CallID))
		} else {
			b.calls[rec.CallID] = ref
			b.order = append(b.order, ref)
		}
		return nil

	case "function_call_result":
		output := ""
		if rec.Output != nil {
			output = rec.Output.Text
		}
		b.appendItem(conversation.Item{
			ID:         rec.ID,
			Kind:       conversation.ItemKindToolResult,
			ToolCallID: rec.CallID,
			ToolName:   rec.Name,
			Output:     output,
			Status:     itemStatus(rec.Status),
			Timestamp:  ts,
			Source:     "codebuddy:function_call_result",
		})
		ref, ok := b.calls[rec.CallID]
		if !ok {
			b.warnings = append(b.warnings, fmt.Sprintf("codebuddy transcript %s: line %d: unmatched function_call_result callId=%q (no matching function_call); result preserved", b.path, rr.line, rec.CallID))
			return nil
		}
		ref.matched = true
		if ref.name != "" && rec.Name != "" && ref.name != rec.Name {
			b.warnings = append(b.warnings, fmt.Sprintf("codebuddy transcript %s: line %d: tool name mismatch for callId=%q: call=%q result=%q", b.path, rr.line, rec.CallID, ref.name, rec.Name))
		}
		return nil

	default:
		// Contract-unknown record type: retain it (capped) so nothing is
		// silently dropped while memory stays bounded.
		b.appendItem(conversation.NewRawItem(conversation.ItemKindUnknown, ts, rr.raw))
		return nil
	}
}

// finish emits unmatched-call warnings and derives the legacy projection
// (UserText/AssistantText/ToolCalls) from Items, which is also where
// callId-paired tool outputs are joined.
func (b *builder) finish() {
	for _, ref := range b.order {
		if ref.matched {
			continue
		}
		call := b.turns[ref.turn].Items[ref.item]
		b.warnings = append(b.warnings, fmt.Sprintf("codebuddy transcript %s: line %d: unmatched function_call callId=%q (no matching function_call_result); call preserved", b.path, ref.line, call.ToolCallID))
	}
	for i := range b.turns {
		conversation.ProjectLegacyFields(&b.turns[i])
	}
}

// decodeArguments decodes function_call.arguments, which the contract records
// as a JSON-encoded STRING (decode once). An object, a non-object JSON value,
// or an invalid/empty string fails closed rather than being coerced to an
// empty input object.
func decodeArguments(raw json.RawMessage) (json.RawMessage, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var encoded string
	if err := json.Unmarshal(raw, &encoded); err != nil {
		return nil, fmt.Errorf("must be a JSON-encoded string, got %s: %w", string(raw), err)
	}
	if strings.TrimSpace(encoded) == "" {
		return nil, fmt.Errorf("decoded arguments string is empty")
	}
	if !json.Valid([]byte(encoded)) {
		return nil, fmt.Errorf("decoded arguments string is not valid JSON")
	}
	return append(json.RawMessage(nil), encoded...), nil
}

// joinBlocks joins the text of every block of the given type. When no block
// matches the requested type the remaining text blocks are used (a future
// host rename must not erase a message), preserving loss minimization.
func joinBlocks(blocks []textBlock, wantType string) string {
	var parts []string
	for _, block := range blocks {
		if block.Type == wantType {
			parts = append(parts, block.Text)
		}
	}
	if len(parts) == 0 {
		for _, block := range blocks {
			if block.Text != "" {
				parts = append(parts, block.Text)
			}
		}
	}
	return strings.Join(parts, "\n")
}

// itemStatus maps the observed function_call_result status values. Only
// "completed" is affirmative; "incomplete" is a truncation signal with no
// canonical ItemStatus, so it stays unspecified rather than being invented as
// failed.
func itemStatus(status string) conversation.ItemStatus {
	switch status {
	case "completed":
		return conversation.StatusCompleted
	case "failed", "error":
		return conversation.StatusFailed
	case "in_progress", "running":
		return conversation.StatusInProgress
	default:
		return conversation.StatusUnspecified
	}
}
