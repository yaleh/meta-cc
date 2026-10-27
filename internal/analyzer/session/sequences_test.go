package session

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	mcerrors "github.com/yaleh/meta-cc/internal/errors"
	"github.com/yaleh/meta-cc/internal/parser"
	"github.com/yaleh/meta-cc/internal/types"
)

// This file pins the canonical output of the single tool-sequence engine.
// It merges the cases that used to live in the now-deleted duplicate at
// internal/query/sequences and asserts pattern, occurrence, and time-span
// output together, so the two divergent implementations cannot be
// reintroduced unnoticed.

type seqCall struct {
	tool   string
	offset time.Duration
	input  map[string]interface{}
}

func seqAt(minutes int, tool string) seqCall {
	return seqCall{tool: tool, offset: time.Duration(minutes) * time.Minute}
}

func buildSeqEntries(start time.Time, calls []seqCall) []types.SessionEntry {
	entries := make([]types.SessionEntry, 0, len(calls))
	for i, call := range calls {
		input := call.input
		if input == nil {
			input = map[string]interface{}{}
		}
		uuid := fmt.Sprintf("seq-%d", i)
		entries = append(entries, types.SessionEntry{
			UUID:      uuid,
			Type:      "assistant",
			Timestamp: start.Add(call.offset).Format(time.RFC3339Nano),
			Message: &parser.Message{
				Role: "assistant",
				Content: []parser.ContentBlock{
					{
						Type: "tool_use",
						ToolUse: &parser.ToolUse{
							ID:    uuid + "-tool",
							Name:  call.tool,
							Input: input,
						},
					},
				},
			},
		})
	}
	return entries
}

type seqToolView struct {
	tool    string
	file    string
	command string
}

type seqOccView struct {
	startTurn int
	endTurn   int
	tools     []seqToolView
}

type seqView struct {
	pattern     string
	length      int
	count       int
	timeSpanMin int
	occurrences []seqOccView
}

func viewSequences(seqs []types.SequencePattern) []seqView {
	if len(seqs) == 0 {
		return nil
	}
	views := make([]seqView, 0, len(seqs))
	for _, seq := range seqs {
		occ := make([]seqOccView, 0, len(seq.Occurrences))
		for _, o := range seq.Occurrences {
			tools := make([]seqToolView, 0, len(o.Tools))
			for _, ti := range o.Tools {
				tools = append(tools, seqToolView{tool: ti.Tool, file: ti.File, command: ti.Command})
			}
			occ = append(occ, seqOccView{startTurn: o.StartTurn, endTurn: o.EndTurn, tools: tools})
		}
		views = append(views, seqView{
			pattern:     seq.Pattern,
			length:      seq.Length,
			count:       seq.Count,
			timeSpanMin: seq.TimeSpanMin,
			occurrences: occ,
		})
	}
	return views
}

func TestDetectToolSequencesQuery_CanonicalOutput(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	readEditBash := []seqCall{
		seqAt(0, "Read"), seqAt(1, "Edit"), seqAt(2, "Bash"),
		seqAt(10, "Read"), seqAt(11, "Edit"), seqAt(12, "Bash"),
		seqAt(20, "Read"), seqAt(21, "Edit"), seqAt(22, "Bash"),
	}

	tests := []struct {
		name  string
		calls []seqCall
		opts  ToolSequenceOptions
		want  []seqView
	}{
		{
			name:  "repeated pattern reports count, occurrences and span",
			calls: readEditBash,
			opts:  ToolSequenceOptions{MinLength: 3, MinOccurrences: 3, IncludeBuiltin: true},
			want: []seqView{{
				pattern:     "Read → Edit → Bash",
				length:      3,
				count:       3,
				timeSpanMin: 22,
				occurrences: []seqOccView{
					{startTurn: 0, endTurn: 2, tools: []seqToolView{{tool: "Read"}, {tool: "Edit"}, {tool: "Bash"}}},
					{startTurn: 3, endTurn: 5, tools: []seqToolView{{tool: "Read"}, {tool: "Edit"}, {tool: "Bash"}}},
					{startTurn: 6, endTurn: 8, tools: []seqToolView{{tool: "Read"}, {tool: "Edit"}, {tool: "Bash"}}},
				},
			}},
		},
		{
			name:  "specific pattern accepts ASCII arrows and keeps the quoted form",
			calls: readEditBash,
			opts:  ToolSequenceOptions{MinLength: 2, MinOccurrences: 2, Pattern: "Read -> Edit -> Bash", IncludeBuiltin: true},
			want: []seqView{{
				pattern:     "Read -> Edit -> Bash",
				length:      3,
				count:       3,
				timeSpanMin: 22,
				occurrences: []seqOccView{
					{startTurn: 0, endTurn: 2, tools: []seqToolView{{tool: "Read"}, {tool: "Edit"}, {tool: "Bash"}}},
					{startTurn: 3, endTurn: 5, tools: []seqToolView{{tool: "Read"}, {tool: "Edit"}, {tool: "Bash"}}},
					{startTurn: 6, endTurn: 8, tools: []seqToolView{{tool: "Read"}, {tool: "Edit"}, {tool: "Bash"}}},
				},
			}},
		},
		{
			name: "builtin filtering keeps only server-provided tools",
			calls: []seqCall{
				seqAt(0, "Bash"), seqAt(1, "mcp__a"), seqAt(2, "mcp__b"),
				seqAt(10, "Bash"), seqAt(11, "mcp__a"), seqAt(12, "mcp__b"),
				seqAt(20, "Bash"), seqAt(21, "mcp__a"), seqAt(22, "mcp__b"),
			},
			opts: ToolSequenceOptions{MinLength: 2, MinOccurrences: 3, IncludeBuiltin: false},
			want: []seqView{{
				pattern:     "mcp__a → mcp__b",
				length:      2,
				count:       3,
				timeSpanMin: 21,
				occurrences: []seqOccView{
					{startTurn: 1, endTurn: 2, tools: []seqToolView{{tool: "mcp__a"}, {tool: "mcp__b"}}},
					{startTurn: 4, endTurn: 5, tools: []seqToolView{{tool: "mcp__a"}, {tool: "mcp__b"}}},
					{startTurn: 7, endTurn: 8, tools: []seqToolView{{tool: "mcp__a"}, {tool: "mcp__b"}}},
				},
			}},
		},
		{
			name: "occurrences carry per-tool file and command detail",
			calls: []seqCall{
				{tool: "Read", offset: 0, input: map[string]interface{}{"file_path": "a.go"}},
				{tool: "Bash", offset: time.Minute, input: map[string]interface{}{"command": "go test ./...\ngo vet"}},
				{tool: "Read", offset: 5 * time.Minute, input: map[string]interface{}{"file_path": "b.go"}},
				{tool: "Bash", offset: 6 * time.Minute, input: map[string]interface{}{"command": "go build ./..."}},
			},
			opts: ToolSequenceOptions{MinLength: 2, MinOccurrences: 2, IncludeBuiltin: true},
			want: []seqView{{
				pattern:     "Read → Bash",
				length:      2,
				count:       2,
				timeSpanMin: 6,
				occurrences: []seqOccView{
					{startTurn: 0, endTurn: 1, tools: []seqToolView{
						{tool: "Read", file: "a.go"},
						{tool: "Bash", command: "go test ./..."},
					}},
					{startTurn: 2, endTurn: 3, tools: []seqToolView{
						{tool: "Read", file: "b.go"},
						{tool: "Bash", command: "go build ./..."},
					}},
				},
			}},
		},
		{
			name: "no patterns when below the occurrence threshold",
			calls: []seqCall{
				seqAt(0, "Read"), seqAt(1, "Edit"), seqAt(2, "Read"), seqAt(3, "Edit"),
			},
			opts: ToolSequenceOptions{MinLength: 2, MinOccurrences: 3, IncludeBuiltin: true},
			want: nil,
		},
		{
			name: "time span covers only the pattern occurrences, not unrelated calls",
			calls: []seqCall{
				seqAt(0, "Bash"),
				seqAt(1, "Read"), seqAt(2, "Edit"),
				seqAt(10, "Read"), seqAt(11, "Edit"),
				seqAt(20, "Read"), seqAt(21, "Edit"),
				seqAt(100, "Bash"),
			},
			opts: ToolSequenceOptions{MinLength: 2, MinOccurrences: 3, IncludeBuiltin: true},
			want: []seqView{{
				pattern:     "Read → Edit",
				length:      2,
				count:       3,
				timeSpanMin: 20,
				occurrences: []seqOccView{
					{startTurn: 1, endTurn: 2, tools: []seqToolView{{tool: "Read"}, {tool: "Edit"}}},
					{startTurn: 3, endTurn: 4, tools: []seqToolView{{tool: "Read"}, {tool: "Edit"}}},
					{startTurn: 5, endTurn: 6, tools: []seqToolView{{tool: "Read"}, {tool: "Edit"}}},
				},
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entries := buildSeqEntries(base, tt.calls)
			result, err := DetectToolSequencesQuery(entries, tt.opts)
			if err != nil {
				t.Fatalf("DetectToolSequencesQuery() error = %v", err)
			}
			got := viewSequences(result.Sequences)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("DetectToolSequencesQuery() sequences mismatch\n got: %#v\nwant: %#v", got, tt.want)
			}
		})
	}
}

func TestDetectToolSequencesQuery_RejectsInvalidThresholds(t *testing.T) {
	entries := buildSeqEntries(time.Now(), []seqCall{seqAt(0, "Read"), seqAt(1, "Edit")})

	tests := []struct {
		name string
		opts ToolSequenceOptions
	}{
		{
			name: "min occurrences below one",
			opts: ToolSequenceOptions{MinLength: 2, MinOccurrences: 0, IncludeBuiltin: true},
		},
		{
			name: "min length below one",
			opts: ToolSequenceOptions{MinLength: 0, MinOccurrences: 2, IncludeBuiltin: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := DetectToolSequencesQuery(entries, tt.opts); !errors.Is(err, mcerrors.ErrInvalidInput) {
				t.Errorf("DetectToolSequencesQuery() error = %v, want ErrInvalidInput", err)
			}
		})
	}
}
