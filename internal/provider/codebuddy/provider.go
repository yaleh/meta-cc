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
//   - Model identity, session title, and token usage are parsed from the
//     documented providerData/ai-title/summary surfaces (CODEBUDDY-003) and
//     projected onto the canonical Session/Turn fields, so the shared
//     query_session_signals(type="tokens") normalization path works for
//     CodeBuddy. A non-numeric token value fails closed with the transcript
//     path, field name, and line number rather than being coerced to zero.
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
				ID:         id,
				Provider:   conversation.ProviderCodebuddy,
				Title:      data.title,
				CWD:        data.cwd,
				Model:      data.model,
				CreatedAt:  data.createdAt,
				UpdatedAt:  data.updatedAt,
				TokenUsage: data.tokenUsage,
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
		ID:         sessionID,
		Provider:   conversation.ProviderCodebuddy,
		Title:      data.title,
		CWD:        data.cwd,
		Model:      data.model,
		CreatedAt:  data.createdAt,
		UpdatedAt:  data.updatedAt,
		TokenUsage: data.tokenUsage,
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

	// Session metadata records (CODEBUDDY-003). ai-title carries the
	// generated title, summary the initial-user-message summary, and
	// session-meta an embedded title event; the title priority is
	// ai-title > summary > embedded (history model "Session metadata").
	AITitle string       `json:"aiTitle"`
	Summary string       `json:"summary"`
	Meta    *sessionMeta `json:"meta"`

	// Message is the compact usage envelope on function_call records
	// (message.usage); it is the last-resort usage fallback.
	Message *messageEnvelope `json:"message"`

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

type sessionMeta struct {
	SessionTitle []titleEvent `json:"codebuddy.ai/sessionTitle"`
}

type titleEvent struct {
	AITitle string `json:"aiTitle"`
}

type messageEnvelope struct {
	Usage *messageUsage `json:"usage"`
}

// providerData is the model/usage envelope every content record may carry.
type providerData struct {
	Model     string         `json:"model"`
	MessageID string         `json:"messageId"`
	RawUsage  *rawUsage      `json:"rawUsage"`
	Usage     *providerUsage `json:"usage"`
}

// rawUsage is the preferred usage surface (providerData.rawUsage). Every
// count is a pointer so an absent field stays at the zero value while a
// non-numeric value fails closed in readRecords with its field name and line
// number (history model "Model and token usage").
type rawUsage struct {
	PromptTokens             *int64             `json:"prompt_tokens"`
	CompletionTokens         *int64             `json:"completion_tokens"`
	TotalTokens              *int64             `json:"total_tokens"`
	PromptTokensDetails      *promptDetails     `json:"prompt_tokens_details"`
	CompletionTokensDetails  *completionDetails `json:"completion_tokens_details"`
	PromptCacheHitTokens     *int64             `json:"prompt_cache_hit_tokens"`
	CompletionThinkingTokens *int64             `json:"completion_thinking_tokens"`
}

type promptDetails struct {
	CachedTokens *int64 `json:"cached_tokens"`
}

type completionDetails struct {
	ReasoningTokens *int64 `json:"reasoning_tokens"`
}

// providerUsage is the alternate rendering of the same model call
// (providerData.usage). It is consulted only when rawUsage is absent; the
// two must never be summed.
type providerUsage struct {
	InputTokens         *int64        `json:"inputTokens"`
	OutputTokens        *int64        `json:"outputTokens"`
	TotalTokens         *int64        `json:"totalTokens"`
	InputTokensDetails  []tokenDetail `json:"inputTokensDetails"`
	OutputTokensDetails []tokenDetail `json:"outputTokensDetails"`
}

type tokenDetail struct {
	CachedTokens    *int64 `json:"cached_tokens"`
	ReasoningTokens *int64 `json:"reasoning_tokens"`
}

// messageUsage is the compact {input_tokens, output_tokens, total_tokens}
// surface on function_call.message.usage.
type messageUsage struct {
	InputTokens  *int64 `json:"input_tokens"`
	OutputTokens *int64 `json:"output_tokens"`
	TotalTokens  *int64 `json:"total_tokens"`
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
	turns      []conversation.Turn
	cwd        string
	title      string
	model      string
	createdAt  time.Time
	updatedAt  time.Time
	tokenUsage conversation.TokenUsage
	warnings   []string
}

// parseTranscript reads the JSONL transcript at path and materializes turns.
//
// Listing metadata is derived here too (CODEBUDDY-001 "Session metadata"):
// CWD is the first non-empty cwd on a content record, Title the highest
// priority non-empty ai-title/summary/embedded title, Model the first
// non-empty providerData.model, CreatedAt the first record timestamp,
// UpdatedAt the last, and TokenUsage the sum of every model step's usage
// (deduped by providerData.messageId, CODEBUDDY-003).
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
		// Usage is observed after apply so a content record that opens a
		// turn (a user message) has that turn available for attribution.
		b.observeUsage(rr)
	}
	b.finish()
	return sessionData{
		turns:      b.turns,
		cwd:        b.cwd,
		title:      b.title(),
		model:      b.model,
		createdAt:  b.createdAt,
		updatedAt:  b.updatedAt,
		tokenUsage: b.tokenUsage,
		warnings:   b.warnings,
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

	// Session metadata and token accounting (CODEBUDDY-003).
	aiTitle       string
	summaryTitle  string
	embeddedTitle string
	model         string
	tokenUsage    conversation.TokenUsage
	// steps records the providerData.messageId of every model step whose
	// usage has already been counted, so the same call's usage is never
	// summed twice (history model "Usage is shared across all records of
	// one model step").
	steps map[string]bool
}

func newBuilder(path string) *builder {
	return &builder{path: path, cur: -1, calls: make(map[string]*callRef), steps: make(map[string]bool)}
}

// title resolves the documented title priority: ai-title > summary >
// session-meta embedded title. An absent title stays empty rather than being
// invented.
func (b *builder) title() string {
	for _, candidate := range []string{b.aiTitle, b.summaryTitle, b.embeddedTitle} {
		if candidate != "" {
			return candidate
		}
	}
	return ""
}

func timestamp(ms int64) time.Time {
	if ms <= 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms).UTC()
}

// usage returns the record's model-call token reading.
//
// The history model documents three usage surfaces — providerData.rawUsage
// (preferred), providerData.usage and function_call.message.usage — as
// renderings of the SAME call, so exactly one is selected and they are never
// summed. Missing fields stay at the zero value; a non-numeric field never
// reaches this method because readRecords fails closed first.
func (rr rawRecord) usage() (conversation.TokenUsage, bool) {
	pd := rr.rec.ProviderData
	if u := pd.RawUsage; u != nil {
		usage := conversation.TokenUsage{
			InputTokens:           intValue(u.PromptTokens),
			OutputTokens:          intValue(u.CompletionTokens),
			CacheTokens:           firstIntValue(cachedTokensOf(u.PromptTokensDetails), u.PromptCacheHitTokens),
			ReasoningOutputTokens: firstIntValue(reasoningTokensOf(u.CompletionTokensDetails), u.CompletionThinkingTokens),
		}
		if u.TotalTokens != nil {
			usage.AggregateTokens = int(*u.TotalTokens)
			usage.AggregateSource = "codebuddy:providerData.rawUsage.total_tokens"
		}
		return usage, true
	}
	if u := pd.Usage; u != nil {
		usage := conversation.TokenUsage{
			InputTokens:           intValue(u.InputTokens),
			OutputTokens:          intValue(u.OutputTokens),
			CacheTokens:           sumCachedTokens(u.InputTokensDetails),
			ReasoningOutputTokens: sumReasoningTokens(u.OutputTokensDetails),
		}
		if u.TotalTokens != nil {
			usage.AggregateTokens = int(*u.TotalTokens)
			usage.AggregateSource = "codebuddy:providerData.usage.totalTokens"
		}
		return usage, true
	}
	if rr.rec.Message != nil && rr.rec.Message.Usage != nil {
		u := rr.rec.Message.Usage
		usage := conversation.TokenUsage{
			InputTokens:  intValue(u.InputTokens),
			OutputTokens: intValue(u.OutputTokens),
		}
		if u.TotalTokens != nil {
			usage.AggregateTokens = int(*u.TotalTokens)
			usage.AggregateSource = "codebuddy:message.usage.total_tokens"
		}
		return usage, true
	}
	return conversation.TokenUsage{}, false
}

// addUsage returns dst+src, preserving the first non-empty aggregate
// provenance. Aggregate totals are the provider's opaque sum across model
// calls, so they add within a session even though their composition is not
// reinterpreted as input usage.
func addUsage(dst, src conversation.TokenUsage) conversation.TokenUsage {
	dst.InputTokens += src.InputTokens
	dst.OutputTokens += src.OutputTokens
	dst.CacheTokens += src.CacheTokens
	dst.ReasoningOutputTokens += src.ReasoningOutputTokens
	dst.AggregateTokens += src.AggregateTokens
	if dst.AggregateSource == "" {
		dst.AggregateSource = src.AggregateSource
	}
	return dst
}

func intValue(v *int64) int {
	if v == nil {
		return 0
	}
	return int(*v)
}

// firstIntValue returns the first present count, or 0 when none is present.
func firstIntValue(values ...*int64) int {
	for _, v := range values {
		if v != nil {
			return int(*v)
		}
	}
	return 0
}

func cachedTokensOf(details *promptDetails) *int64 {
	if details == nil {
		return nil
	}
	return details.CachedTokens
}

func reasoningTokensOf(details *completionDetails) *int64 {
	if details == nil {
		return nil
	}
	return details.ReasoningTokens
}

func sumCachedTokens(details []tokenDetail) int {
	total := 0
	for _, d := range details {
		if d.CachedTokens != nil {
			total += int(*d.CachedTokens)
		}
	}
	return total
}

func sumReasoningTokens(details []tokenDetail) int {
	total := 0
	for _, d := range details {
		if d.ReasoningTokens != nil {
			total += int(*d.ReasoningTokens)
		}
	}
	return total
}

func (b *builder) observeMetadata(rr rawRecord) {
	rec := rr.rec
	if b.cwd == "" && rec.CWD != "" {
		b.cwd = rec.CWD
	}
	if b.model == "" && rec.ProviderData.Model != "" {
		b.model = rec.ProviderData.Model
	}
	// Each title surface keeps its first non-empty value; title() then
	// applies the documented priority so a later summary cannot displace an
	// earlier generated title.
	if b.aiTitle == "" && rec.AITitle != "" {
		b.aiTitle = rec.AITitle
	}
	if b.summaryTitle == "" && rec.Summary != "" {
		b.summaryTitle = rec.Summary
	}
	if b.embeddedTitle == "" && rec.Meta != nil {
		for _, event := range rec.Meta.SessionTitle {
			if event.AITitle != "" {
				b.embeddedTitle = event.AITitle
				break
			}
		}
	}
	ts := timestamp(rec.Timestamp)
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

// observeUsage attributes one record's model-call usage to its turn (when one
// is open) and to the session total, deduped by providerData.messageId.
func (b *builder) observeUsage(rr rawRecord) {
	usage, ok := rr.usage()
	if !ok {
		return
	}
	if id := rr.rec.ProviderData.MessageID; id != "" {
		if b.steps[id] {
			return
		}
		b.steps[id] = true
	}
	b.tokenUsage = addUsage(b.tokenUsage, usage)
	if b.cur >= 0 {
		b.turns[b.cur].TokenUsage = addUsage(b.turns[b.cur].TokenUsage, usage)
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
