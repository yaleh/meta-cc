package rollout

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectSchemaVersion(t *testing.T) {
	if got := detectSchemaVersion([]byte(`{"type":"session_meta"}`)); got != schemaLegacy {
		t.Fatalf("legacy detect failed")
	}
	if got := detectSchemaVersion([]byte(`{"type":"turn.started"}`)); got != schemaNew {
		t.Fatalf("new detect failed")
	}
}

func TestLoadTurnsFromRolloutLegacyAndNew(t *testing.T) {
	legacy, usage, err := ParseFile(filepath.Join("..", "..", "..", "..", "tests", "fixtures", "codex", "rollout-legacy-sample.jsonl"), 100)
	if err != nil {
		t.Fatalf("legacy load: %v", err)
	}
	if len(legacy) != 1 || legacy[0].UserText == "" || len(legacy[0].ToolCalls) != 1 {
		t.Fatalf("unexpected legacy turns: %#v", legacy)
	}
	if usage.InputTokens != 0 {
		t.Fatalf("unexpected legacy usage: %#v", usage)
	}

	newTurns, _, err := ParseFile(filepath.Join("..", "..", "..", "..", "tests", "fixtures", "codex", "rollout-new-sample.jsonl"), 100)
	if err != nil {
		t.Fatalf("new load: %v", err)
	}
	if len(newTurns) != 1 || newTurns[0].AssistantText == "" || len(newTurns[0].ToolCalls) != 1 {
		t.Fatalf("unexpected new turns: %#v", newTurns)
	}
}

func TestLoadTurnsFromRolloutLegacyCustomToolsAndTokenCount(t *testing.T) {
	turns, usage, err := ParseFile(filepath.Join("..", "..", "..", "..", "tests", "fixtures", "codex", "rollout-legacy-rich-sample.jsonl"), 100)
	if err != nil {
		t.Fatalf("rich legacy load: %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("expected one turn, got %#v", turns)
	}
	turn := turns[0]
	if len(turn.ToolCalls) != 2 {
		t.Fatalf("expected function and custom tool calls, got %#v", turn.ToolCalls)
	}
	if turn.ToolCalls[1].Name != "apply_patch" || !turn.ToolCalls[1].IsError || turn.ToolCalls[1].Output != "patch failed" {
		t.Fatalf("custom tool output not normalized: %#v", turn.ToolCalls[1])
	}
	if turn.TokenUsage.InputTokens != 10 || turn.TokenUsage.OutputTokens != 3 || turn.TokenUsage.CacheTokens != 2 {
		t.Fatalf("turn usage mismatch: %#v", turn.TokenUsage)
	}
	if usage.InputTokens != 100 || usage.OutputTokens != 30 || usage.CacheTokens != 20 {
		t.Fatalf("total usage mismatch: %#v", usage)
	}
}

// TestLoadTurnsFromRolloutAccumulatesTokenUsageAcrossCalls is a regression
// test for DIR-065: a tool-using turn makes multiple model API calls, and
// Codex emits one token_count event per call. applyTokenUsage previously
// overwrote b.current.TokenUsage on every event instead of accumulating, so
// only the final call's per-call usage survived — undercounting the turn's
// real consumption by every earlier call. The fixture's single turn carries
// two token_count events reporting last_token_usage {in:100,out:50} then
// {in:80,out:40}; the per-turn usage must be their sum {in:180,out:90}, not
// the last event's {in:80,out:40}. The fixture's total_token_usage on the
// final event already is the cumulative {in:180,out:90}, so this also
// verifies internal consistency: for this single-turn session, sum(per-turn
// usage) must equal the session total.
func TestLoadTurnsFromRolloutAccumulatesTokenUsageAcrossCalls(t *testing.T) {
	turns, total, err := ParseFile(filepath.Join("..", "..", "..", "..", "tests", "fixtures", "codex", "rollout-legacy-multi-tokencount-sample.jsonl"), 100)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("expected one turn, got %#v", turns)
	}
	turn := turns[0]
	if turn.TokenUsage.InputTokens != 180 || turn.TokenUsage.OutputTokens != 90 {
		t.Fatalf("per-turn usage not accumulated across token_count events: got %#v, want {in:180,out:90}", turn.TokenUsage)
	}
	if total.InputTokens != 180 || total.OutputTokens != 90 {
		t.Fatalf("unexpected session total: %#v", total)
	}
	// Single-turn session: sum(per-turn usage) must reconcile with the
	// session total.
	if turn.TokenUsage.InputTokens != total.InputTokens || turn.TokenUsage.OutputTokens != total.OutputTokens {
		t.Fatalf("per-turn usage %#v does not reconcile with session total %#v", turn.TokenUsage, total)
	}
}

// TestLoadTurnsFromRolloutRetainsReasoningOutputTokens is the DIR-071
// regression test for reasoning tokens being dropped. Codex reports
// reasoning_output_tokens on every token_count event, but applyTokenUsage
// previously read it ONLY as part of the non-zero guard and then discarded it,
// so a turn's reasoning cost vanished from every query and reasoning-inclusive
// totals could not be reconciled. The fixture's single turn carries two
// token_count events reporting reasoning 10 then 5; the per-turn usage must
// accumulate them to 15 (DIR-065 accumulation still holding for every
// category), and the cumulative session total must retain reasoning too.
func TestLoadTurnsFromRolloutRetainsReasoningOutputTokens(t *testing.T) {
	turns, total, err := ParseFile(filepath.Join("..", "..", "..", "..", "tests", "fixtures", "codex", "rollout-legacy-reasoning-tokens-sample.jsonl"), 100)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("expected one turn, got %#v", turns)
	}
	turn := turns[0]

	// Per-turn usage accumulates BOTH calls across every category, reasoning
	// included: input 100+80, cache 20+10, output 50+40, reasoning 10+5.
	if turn.TokenUsage.InputTokens != 180 || turn.TokenUsage.CacheTokens != 30 || turn.TokenUsage.OutputTokens != 90 {
		t.Fatalf("per-turn in/cache/out not accumulated: %#v", turn.TokenUsage)
	}
	if turn.TokenUsage.ReasoningOutputTokens != 15 {
		t.Fatalf("per-turn reasoning not accumulated across calls: got %d, want 15 (%#v)", turn.TokenUsage.ReasoningOutputTokens, turn.TokenUsage)
	}

	// The cumulative session total (last total_token_usage) retains reasoning.
	if total.InputTokens != 180 || total.CacheTokens != 30 || total.OutputTokens != 90 || total.ReasoningOutputTokens != 15 {
		t.Fatalf("session total dropped reasoning: %#v", total)
	}

	// Single-turn reconciliation: sum(per-turn) must equal the cumulative
	// total, reasoning included — the difference a caller would otherwise be
	// unable to explain is zero here by construction.
	if turn.TokenUsage != total {
		t.Fatalf("per-turn %#v does not reconcile with session total %#v (reasoning must be on both sides)", turn.TokenUsage, total)
	}
}

// TestLoadTurnsFromRolloutMultiTurnReconcilesWithSessionTotal is the DIR-071
// turn-vs-session reconciliation proof for a MULTI-turn session: the cumulative
// total_token_usage (session total) must equal the sum of every turn's
// per-turn usage across ALL categories, reasoning included. Because reasoning
// tokens are now retained on both sides (not dropped on the per-turn side),
// the two reconcile exactly — the reasoning component that previously made
// them disagree is present on both. This is the invariant a caller relies on
// to explain any session-total-vs-sum-of-turns difference: when it is non-zero,
// the cause is a real signal (compaction / missing events), not dropped
// reasoning.
func TestLoadTurnsFromRolloutMultiTurnReconcilesWithSessionTotal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "multi-turn-reconcile.jsonl")
	content := `{"timestamp":"2026-06-14T09:00:00Z","type":"session_meta","payload":{"id":"sess-mt","cwd":"/tmp/project","model":"gpt-5"}}
{"timestamp":"2026-06-14T09:00:01Z","type":"turn_context","payload":{"turn_id":"turn-1"}}
{"timestamp":"2026-06-14T09:00:02Z","type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"first"}]}}
{"timestamp":"2026-06-14T09:00:03Z","type":"event_msg","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":100,"output_tokens":50,"reasoning_output_tokens":10},"total_token_usage":{"input_tokens":100,"output_tokens":50,"reasoning_output_tokens":10}}}}
{"timestamp":"2026-06-14T09:00:04Z","type":"turn_context","payload":{"turn_id":"turn-2"}}
{"timestamp":"2026-06-14T09:00:05Z","type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"second"}]}}
{"timestamp":"2026-06-14T09:00:06Z","type":"event_msg","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":60,"output_tokens":30,"reasoning_output_tokens":5},"total_token_usage":{"input_tokens":160,"output_tokens":80,"reasoning_output_tokens":15}}}}
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	turns, total, err := ParseFile(path, 100)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(turns) != 2 {
		t.Fatalf("expected 2 turns, got %d: %#v", len(turns), turns)
	}

	// Sum every turn's per-turn usage across all categories.
	var sumIn, sumOut, sumCache, sumReasoning int
	for _, turn := range turns {
		sumIn += turn.TokenUsage.InputTokens
		sumOut += turn.TokenUsage.OutputTokens
		sumCache += turn.TokenUsage.CacheTokens
		sumReasoning += turn.TokenUsage.ReasoningOutputTokens
	}

	// Reconciliation: sum(per-turn) == cumulative session total, reasoning
	// included on both sides.
	if sumIn != total.InputTokens || sumOut != total.OutputTokens || sumCache != total.CacheTokens || sumReasoning != total.ReasoningOutputTokens {
		t.Fatalf("per-turn sums {in:%d out:%d cache:%d reasoning:%d} do not reconcile with session total %#v",
			sumIn, sumOut, sumCache, sumReasoning, total)
	}
	if total.ReasoningOutputTokens != 15 || sumReasoning != 15 {
		t.Fatalf("reasoning must reconcile to 15 on both sides: sum=%d total=%#v", sumReasoning, total)
	}
}

// TestLoadTurnsFromRolloutDedupesAssistantSegments is a regression test for
// the duplicate-assistant-text defect (DIR-027): live Codex CLI 0.145
// rollouts record the same assistant utterance through BOTH the legacy
// event_msg.agent_message channel and the response_item message(role
// assistant) channel. The fixture pairs both channels for the same segment
// within a turn (turn-1), repeats the identical text again in a distinct
// turn (turn-2, which must NOT be collapsed into turn-1 — legitimately
// repeated text across turns is preserved), and within a single turn
// (turn-3) emits two distinct assistant segments — separated by a tool
// call — each duplicated across both channels, verifying that dedup is
// scoped per-position and does not cross-collapse distinct segments.
func TestLoadTurnsFromRolloutDedupesAssistantSegments(t *testing.T) {
	turns, _, err := ParseFile(filepath.Join("..", "..", "..", "..", "tests", "fixtures", "codex", "rollout-legacy-dedup-sample.jsonl"), 100)
	if err != nil {
		t.Fatalf("dedup load: %v", err)
	}
	if len(turns) != 3 {
		t.Fatalf("expected 3 turns, got %d: %#v", len(turns), turns)
	}

	if turns[0].AssistantText != "Summary: done." {
		t.Fatalf("turn-1: expected single deduped assistant segment, got %q", turns[0].AssistantText)
	}
	if turns[1].AssistantText != "Summary: done." {
		t.Fatalf("turn-2: expected identical text to turn-1 to be preserved (not collapsed across turns), got %q", turns[1].AssistantText)
	}
	if turns[2].AssistantText != "Starting task\nTask complete" {
		t.Fatalf("turn-3: expected two distinct deduped segments joined, got %q", turns[2].AssistantText)
	}
	if len(turns[2].ToolCalls) != 1 || turns[2].ToolCalls[0].Output != "file.txt" {
		t.Fatalf("turn-3: tool call unaffected by text dedup, got %#v", turns[2].ToolCalls)
	}

	for i, turn := range turns {
		if turn.UserText == "" {
			t.Fatalf("turn %d: expected non-empty user text, got %#v", i, turn)
		}
	}
}
