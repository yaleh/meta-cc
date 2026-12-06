// Package turncost projects a Claude transcript into one cost row per
// assistant turn: when the turn started (user_ts), when its tools ran
// (first_tool_ts/last_tool_ts), when the next user prompt arrived
// (next_user_ts) and the wall time between the two, how many calls each tool
// received, which commands were repeated, and the tokens the transcript
// reports. It is a PURE projection: it reads []types.SessionEntry and returns
// data, never touching disk, the environment, or the network.
//
// Two readings are deliberately kept apart:
//
//   - Measured: timestamps and token counts that the transcript actually
//     carries.
//   - NOT-EVALUATED: a field the transcript cannot supply. A missing field is
//     the string "NOT-EVALUATED", never the number 0 — "no data" and "zero
//     measured" are different answers.
//
// The time the model spent reasoning is never measured by a transcript, so
// model_ms is always the explicit "not-measured" marker rather than being
// folded into the wall-time gap.
package turncost

import (
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/yaleh/meta-cc/internal/turnindex"
	"github.com/yaleh/meta-cc/internal/types"
)

// NotEvaluated is the explicit marker for a field the transcript cannot
// supply. It is a string on purpose: 0 would be indistinguishable from a
// measured zero (and would silently join time/token math).
const NotEvaluated = "NOT-EVALUATED"

// ModelNotMeasured marks the model-time reading. Transcripts do not contain
// model inference duration, so this value is never derived from wall time and
// is never attributed to tool execution.
const ModelNotMeasured = "not-measured"

// CommandGroup is one normalized repeated-command fingerprint. Normalized is
// the path/timestamp/pid/run-id-stripped form used for grouping; Example is
// the first raw command (as it appeared in the transcript) in that group.
type CommandGroup struct {
	Normalized string `json:"normalized"`
	Count      int    `json:"count"`
	Example    string `json:"example"`
}

// TurnCost is the reading for one assistant turn.
//
// Timestamp fields are RFC3339Nano strings when measured, else
// NotEvaluated. ToolCounts is always a map (empty when the turn made no tool
// calls), DuplicateCommandGroups is always a slice (empty when no command
// repeated), and OutputTokens/CacheRead are ints when measured, else
// NotEvaluated. WallTimeMS is the measured user-to-next-user interval in
// milliseconds, or NotEvaluated when either endpoint is missing.
type TurnCost struct {
	SessionID              string         `json:"session_id"`
	Turn                   int            `json:"turn"`
	UUID                   string         `json:"uuid"`
	UserTS                 interface{}    `json:"user_ts"`
	FirstToolTS            interface{}    `json:"first_tool_ts"`
	LastToolTS             interface{}    `json:"last_tool_ts"`
	NextUserTS             interface{}    `json:"next_user_ts"`
	WallTimeMS             interface{}    `json:"wall_time_ms"`
	ToolCounts             map[string]int `json:"tool_counts"`
	DuplicateCommandGroups []CommandGroup `json:"duplicate_command_groups"`
	OutputTokens           interface{}    `json:"output_tokens"`
	CacheRead              interface{}    `json:"cache_read"`
	ModelMS                string         `json:"model_ms"`
}

// Options scopes the projection to a time window. A nil bound is unbounded.
// The window is applied to each turn's user_ts (falling back to the assistant
// entry timestamp when no user prompt can be found). Since is inclusive and
// Until is exclusive, matching the rest of meta-cc's time filters.
type Options struct {
	Since *time.Time
	Until *time.Time
}

// Result is the whole-session projection. SessionDuplicateCommandGroups is
// the session-wide counterpart of each row's per-turn groups: it is what
// separates repeated forensics (the same command polled all session) from
// real execution, which a per-turn reading alone cannot show.
type Result struct {
	SessionID                     string         `json:"session_id"`
	Since                         string         `json:"since,omitempty"`
	Until                         string         `json:"until,omitempty"`
	ModelMS                       string         `json:"model_ms"`
	Turns                         []TurnCost     `json:"turns"`
	SessionDuplicateCommandGroups []CommandGroup `json:"session_duplicate_command_groups"`
}

type projector struct {
	entries    []types.SessionEntry
	byUUID     map[string]int
	turnIndex  map[string]int
	toolResult map[string]time.Time
	opts       Options
}

// Project builds the turn-cost rows for sessionID from entries. entries must
// be in transcript (chronological) order, as returned by the session parser.
// The returned rows preserve that order.
func Project(sessionID string, entries []types.SessionEntry, opts Options) Result {
	p := &projector{
		entries:    entries,
		byUUID:     make(map[string]int, len(entries)),
		turnIndex:  turnindex.BuildTurnIndex(entries),
		toolResult: turnindex.ToolResultTimestamps(entries),
		opts:       opts,
	}
	for i := range entries {
		if entries[i].UUID != "" {
			p.byUUID[entries[i].UUID] = i
		}
	}

	result := Result{
		SessionID:                     sessionID,
		ModelMS:                       ModelNotMeasured,
		Turns:                         []TurnCost{},
		SessionDuplicateCommandGroups: []CommandGroup{},
	}
	if opts.Since != nil {
		result.Since = opts.Since.Format(time.RFC3339Nano)
	}
	if opts.Until != nil {
		result.Until = opts.Until.Format(time.RFC3339Nano)
	}

	var sessionCommands []string
	for i := range entries {
		if entries[i].Type != "assistant" {
			continue
		}
		if entries[i].Message != nil {
			sessionCommands = append(sessionCommands, turnCommands(entries[i].Message)...)
		}
		row, ref := p.turn(i, sessionID)
		if !p.inWindow(ref) {
			continue
		}
		result.Turns = append(result.Turns, row)
	}
	result.SessionDuplicateCommandGroups = buildGroups(sessionCommands)
	return result
}

// turn builds one row plus the reference time used for window filtering.
func (p *projector) turn(idx int, sessionID string) (TurnCost, time.Time) {
	entry := &p.entries[idx]

	userTS, userOK := p.userTimestamp(idx)
	nextTS, nextOK := p.nextUserTimestamp(idx)
	firstTS, lastTS, toolsOK := p.toolBounds(idx)
	commands := p.commands(idx)

	row := TurnCost{
		SessionID:              sessionID,
		Turn:                   p.turnIndex[entry.UUID],
		UUID:                   entry.UUID,
		UserTS:                 formatTime(userTS, userOK),
		FirstToolTS:            formatTime(firstTS, toolsOK),
		LastToolTS:             formatTime(lastTS, toolsOK),
		NextUserTS:             formatTime(nextTS, nextOK),
		WallTimeMS:             wallTimeMS(userTS, userOK, nextTS, nextOK),
		ToolCounts:             commands.counts,
		DuplicateCommandGroups: commands.groups,
		OutputTokens:           tokenValue(entry, "output_tokens"),
		CacheRead:              cacheReadValue(entry),
		ModelMS:                ModelNotMeasured,
	}

	ref := userTS
	if !userOK {
		ref, _ = p.entryTimestamp(idx)
	}
	return row, ref
}

func (p *projector) inWindow(ref time.Time) bool {
	if ref.IsZero() {
		// No usable timestamp: keep the row rather than silently dropping a
		// turn whose time cannot be read.
		return true
	}
	if p.opts.Since != nil && ref.Before(*p.opts.Since) {
		return false
	}
	if p.opts.Until != nil && !ref.Before(*p.opts.Until) {
		return false
	}
	return true
}

// userTimestamp finds the prompt that triggered the assistant entry: the
// parent entry when it is a user prompt, otherwise the nearest preceding user
// prompt. Tool-result-only user entries are skipped.
func (p *projector) userTimestamp(assistantIdx int) (time.Time, bool) {
	if parent := p.entries[assistantIdx].ParentUUID; parent != "" {
		if i, ok := p.byUUID[parent]; ok && p.isUserPrompt(i) {
			return p.entryTimestamp(i)
		}
	}
	for i := assistantIdx - 1; i >= 0; i-- {
		if p.isUserPrompt(i) {
			return p.entryTimestamp(i)
		}
	}
	return time.Time{}, false
}

// nextUserTimestamp finds the next genuine user prompt after the assistant
// entry. None means the transcript has not recorded the next turn yet.
func (p *projector) nextUserTimestamp(assistantIdx int) (time.Time, bool) {
	for i := assistantIdx + 1; i < len(p.entries); i++ {
		if p.isUserPrompt(i) {
			return p.entryTimestamp(i)
		}
	}
	return time.Time{}, false
}

// toolBounds gathers every time associated with the turn's tool calls: the
// assistant entry timestamp (when the calls were issued) and the timestamp of
// each correlated tool_result entry (when execution finished). The bounds are
// their min and max. No tool calls (or no parseable time at all) yields ok
// false, never a zero timestamp.
func (p *projector) toolBounds(assistantIdx int) (first, last time.Time, ok bool) {
	entry := &p.entries[assistantIdx]
	if entry.Message == nil || !hasToolUse(entry.Message) {
		return time.Time{}, time.Time{}, false
	}

	var times []time.Time
	if ts, tsOK := p.entryTimestamp(assistantIdx); tsOK {
		times = append(times, ts)
	}
	for _, block := range entry.Message.Content {
		if block.Type != "tool_use" || block.ToolUse == nil {
			continue
		}
		if ts, found := p.toolResult[block.ToolUse.ID]; found {
			times = append(times, ts)
		}
	}
	if len(times) == 0 {
		return time.Time{}, time.Time{}, false
	}
	first, last = times[0], times[0]
	for _, ts := range times[1:] {
		if ts.Before(first) {
			first = ts
		}
		if ts.After(last) {
			last = ts
		}
	}
	return first, last, true
}

type commandScan struct {
	counts map[string]int
	groups []CommandGroup
}

// commands counts tool calls by name and groups repeated normalized shell
// commands within the turn.
func (p *projector) commands(assistantIdx int) commandScan {
	out := commandScan{counts: map[string]int{}, groups: []CommandGroup{}}
	entry := &p.entries[assistantIdx]
	if entry.Message == nil {
		return out
	}
	for _, block := range entry.Message.Content {
		if block.Type == "tool_use" && block.ToolUse != nil {
			out.counts[block.ToolUse.Name]++
		}
	}
	out.groups = buildGroups(turnCommands(entry.Message))
	return out
}

// turnCommands returns the raw shell command of every tool call in message,
// in transcript order.
func turnCommands(message *types.Message) []string {
	var commands []string
	for _, block := range message.Content {
		if block.Type != "tool_use" || block.ToolUse == nil {
			continue
		}
		if raw := commandString(block.ToolUse.Input); raw != "" {
			commands = append(commands, raw)
		}
	}
	return commands
}

// buildGroups groups raw commands by their normalized fingerprint. Only
// groups observed at least twice are reported: a "duplicate_command_group"
// with count 1 is just the command list, which the transcript already exposes
// elsewhere. The first raw command per fingerprint is preserved as Example.
func buildGroups(raws []string) []CommandGroup {
	order := []string{}
	rawByNormalized := map[string]string{}
	countByNormalized := map[string]int{}
	for _, raw := range raws {
		norm := NormalizeCommand(raw)
		if _, seen := rawByNormalized[norm]; !seen {
			rawByNormalized[norm] = raw
			order = append(order, norm)
		}
		countByNormalized[norm]++
	}

	groups := []CommandGroup{}
	for _, norm := range order {
		count := countByNormalized[norm]
		if count < 2 {
			continue
		}
		groups = append(groups, CommandGroup{
			Normalized: norm,
			Count:      count,
			Example:    rawByNormalized[norm],
		})
	}
	sort.SliceStable(groups, func(i, j int) bool {
		if groups[i].Count != groups[j].Count {
			return groups[i].Count > groups[j].Count
		}
		return groups[i].Normalized < groups[j].Normalized
	})
	return groups
}

func (p *projector) isUserPrompt(idx int) bool {
	entry := &p.entries[idx]
	if entry.Type != "user" || entry.Message == nil {
		return false
	}
	for _, block := range entry.Message.Content {
		if block.Type == "tool_result" {
			continue
		}
		if block.Type == "text" && strings.TrimSpace(block.Text) != "" {
			return true
		}
	}
	return false
}

func (p *projector) entryTimestamp(idx int) (time.Time, bool) {
	return turnindex.ParseTimestampTime(p.entries[idx].Timestamp)
}

func hasToolUse(message *types.Message) bool {
	for _, block := range message.Content {
		if block.Type == "tool_use" && block.ToolUse != nil {
			return true
		}
	}
	return false
}

// commandString extracts the command a tool call executed. Bash is the
// expected source; other shells/tools that use the same key are accepted so
// provider-specific spellings do not silently drop the fingerprint.
func commandString(input map[string]interface{}) string {
	if input == nil {
		return ""
	}
	for _, key := range []string{"command", "cmd"} {
		if raw, ok := input[key].(string); ok && strings.TrimSpace(raw) != "" {
			return raw
		}
	}
	return ""
}

func tokenValue(entry *types.SessionEntry, key string) interface{} {
	if entry.Message == nil || entry.Message.Usage == nil {
		return NotEvaluated
	}
	raw, ok := entry.Message.Usage[key]
	if !ok {
		return NotEvaluated
	}
	if n, ok := numeric(raw); ok {
		return n
	}
	return NotEvaluated
}

func cacheReadValue(entry *types.SessionEntry) interface{} {
	if entry.Message == nil || entry.Message.Usage == nil {
		return NotEvaluated
	}
	for _, key := range []string{"cache_read_input_tokens", "cache_read_tokens"} {
		raw, ok := entry.Message.Usage[key]
		if !ok {
			continue
		}
		if n, ok := numeric(raw); ok {
			return n
		}
	}
	return NotEvaluated
}

// numeric accepts the shapes a JSON-decoded count can take. A missing or
// non-numeric value is reported as "not available" rather than coerced to 0.
func numeric(raw interface{}) (int64, bool) {
	switch v := raw.(type) {
	case int:
		return int64(v), true
	case int64:
		return v, true
	case float64:
		return int64(v), true
	case float32:
		return int64(v), true
	default:
		return 0, false
	}
}

func formatTime(ts time.Time, ok bool) interface{} {
	if !ok || ts.IsZero() {
		return NotEvaluated
	}
	return ts.UTC().Format(time.RFC3339Nano)
}

func wallTimeMS(start time.Time, startOK bool, end time.Time, endOK bool) interface{} {
	if !startOK || !endOK || start.IsZero() || end.IsZero() {
		return NotEvaluated
	}
	return end.Sub(start).Milliseconds()
}

// Normalization patterns. Order matters: remove the highest-entropy values
// (paths, UUIDs, run ids, timestamps, pids) before collapsing whitespace, so
// repeated invocations of the same logical command hash to one fingerprint.
var (
	isoTimestampPattern = regexp.MustCompile(`\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:?\d{2})?`)
	uuidPattern         = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)
	runIDPattern        = regexp.MustCompile(`(?i)\b(?:wf|run|task|session)[-_][0-9A-Za-z][0-9A-Za-z_-]{4,}\b`)
	runIDFlagPattern    = regexp.MustCompile(`(?i)(--?(?:run|task|session)[-_]?id)(?:=|\s+)\S+`)
	pidPattern          = regexp.MustCompile(`(?i)\b(pid|pgid|ppid)\s*[=:]?\s*\d+`)
	unixTimePattern     = regexp.MustCompile(`\b1[0-9]{9,12}\b`)
	pathPattern         = regexp.MustCompile(`(?:[A-Za-z]:)?(?:~|\.{1,2})?(?:/[^\s'"|;&<>]+)+`)
)

// NormalizeCommand strips the volatile parts of a shell command — file paths,
// ISO/unix timestamps, pids, and run/session ids — so repeated invocations of
// the same logical command produce the same fingerprint. The first raw
// command is preserved separately as the group example.
func NormalizeCommand(raw string) string {
	s := raw
	s = pathPattern.ReplaceAllString(s, "<path>")
	s = isoTimestampPattern.ReplaceAllString(s, "<ts>")
	s = uuidPattern.ReplaceAllString(s, "<runid>")
	s = runIDFlagPattern.ReplaceAllString(s, "$1=<runid>")
	s = runIDPattern.ReplaceAllString(s, "<runid>")
	s = pidPattern.ReplaceAllString(s, "$1=<pid>")
	s = unixTimePattern.ReplaceAllString(s, "<ts>")
	return strings.Join(strings.Fields(s), " ")
}
