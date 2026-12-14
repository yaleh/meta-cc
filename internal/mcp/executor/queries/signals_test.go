package queries_test

// CodeBuddy token-signal coverage (CODEBUDDY-003): the provider parses the
// documented model/usage surfaces into Turn.TokenUsage + Session.Model, and
// query_session_signals(type="tokens", provider="codebuddy") projects them
// through the SAME providerrecords.Normalize path every non-Claude provider
// uses. Provider-name resolution for the live MCP surface lands in
// CODEBUDDY-004/005; this test supplies a registry containing only the
// CodeBuddy provider so the projection itself is what is asserted.

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yaleh/meta-cc/internal/conversation"
	cb "github.com/yaleh/meta-cc/internal/locator/codebuddy"
	"github.com/yaleh/meta-cc/internal/mcp/executor/dispatch"
	"github.com/yaleh/meta-cc/internal/mcp/executor/providerquery"
	"github.com/yaleh/meta-cc/internal/mcp/executor/queries"
	mcquery "github.com/yaleh/meta-cc/internal/mcp/query"
	providerpkg "github.com/yaleh/meta-cc/internal/provider"
	codebuddyprovider "github.com/yaleh/meta-cc/internal/provider/codebuddy"
	providerrecords "github.com/yaleh/meta-cc/internal/provider/records"
)

const (
	codebuddyFixtureSessionID = "0b7c9d10-2e3f-4a5b-8c6d-7e8f90123456"
	codebuddyFixtureCWD       = "/workspace/example-project"
)

// tokenSignalFilter is the handler's provider-neutral selector, pinned here so
// a change to the jq shape is a deliberate, reviewable edit.
const tokenSignalFilter = `select(.type == "assistant" and has("message")) | select(.message | has("usage"))`

// codebuddyDispatcher is the production provider-query projection restricted
// to CodeBuddy: it builds the shared canonical record stream from a
// CodeBuddy-only registry and runs the handler's jq over it.
type codebuddyDispatcher struct {
	dispatch.Dispatcher // only DispatchProviderQuery is exercised

	registry    *providerpkg.Registry
	projectPath string
	gotProvider string
	gotFilter   string
}

func (d *codebuddyDispatcher) DispatchProviderQuery(providerName, scope, jqFilter string, limit int, workingDir, sessionID string, tr mcquery.ParsedTimeRange, includeSubagents bool) (mcquery.QueryResult, error) {
	d.gotProvider = providerName
	d.gotFilter = jqFilter

	filters := []conversation.ProviderID{conversation.ProviderCodebuddy}
	var (
		records  []map[string]interface{}
		warnings []string
		err      error
	)
	if sessionID != "" {
		records, warnings, err = providerrecords.BuildForSession(context.Background(), d.registry, filters, sessionID, d.projectPath)
	} else {
		records, warnings, err = providerrecords.Build(context.Background(), d.registry, filters, scope, d.projectPath)
	}
	if err != nil {
		return mcquery.QueryResult{}, err
	}
	results, err := providerquery.RunJQ(records, jqFilter, limit, tr)
	if err != nil {
		return mcquery.QueryResult{}, err
	}
	return mcquery.QueryResult{Entries: results, Warnings: warnings}, nil
}

// newCodebuddyDispatcher installs a transcript at the contract path
// projects/<encoded-cwd>/<sessionId>.jsonl under a temp root and returns a
// dispatcher whose registry contains only the CodeBuddy provider.
func newCodebuddyDispatcher(t *testing.T, sessionID, cwd, body string) *codebuddyDispatcher {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "projects", cb.EncodeProjectDir(cwd))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir fixture dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, sessionID+".jsonl"), []byte(body), 0o644); err != nil {
		t.Fatalf("write fixture transcript: %v", err)
	}
	return &codebuddyDispatcher{
		registry:    providerpkg.NewRegistry(codebuddyprovider.NewProvider(cb.NewLocatorAt(root), cwd)),
		projectPath: cwd,
	}
}

func fixtureDispatcher(t *testing.T) *codebuddyDispatcher {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "tests", "fixtures", "codebuddy", "session-basic.jsonl"))
	if err != nil {
		t.Fatalf("read committed fixture: %v", err)
	}
	return newCodebuddyDispatcher(t, codebuddyFixtureSessionID, codebuddyFixtureCWD, string(data))
}

// numericInt normalizes the numeric types that can survive gojq evaluation.
func numericInt(v interface{}) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int64:
		return int(n), true
	case float64:
		return int(n), true
	default:
		return 0, false
	}
}

func usageInt(t *testing.T, usage map[string]interface{}, key string) int {
	t.Helper()
	got, ok := numericInt(usage[key])
	if !ok {
		t.Fatalf("usage[%q] = %#v, want a number", key, usage[key])
	}
	return got
}

// TestCodebuddyTokenSignalUsesNormalizedPath is AC2: a tokens signal for
// provider="codebuddy" returns non-empty records whose model/usage readings
// match the fixture contract, through the shared Normalize projection.
func TestCodebuddyTokenSignalUsesNormalizedPath(t *testing.T) {
	d := fixtureDispatcher(t)

	res, err := queries.HandleQueryTokenUsage(d, "project", map[string]interface{}{
		"type": "tokens", "provider": "codebuddy",
	})
	if err != nil {
		t.Fatalf("query_session_signals(tokens): %v", err)
	}
	if d.gotProvider != "codebuddy" {
		t.Errorf("dispatched provider = %q, want codebuddy", d.gotProvider)
	}
	if d.gotFilter != tokenSignalFilter {
		t.Errorf("jq filter = %q, want the canonical provider-neutral tokens selector", d.gotFilter)
	}
	// Normalize projects each turn's content phases into one assistant
	// record, so the fixture's two turns produce two token records, each
	// carrying that turn's accumulated usage.
	if len(res.Entries) != 2 {
		t.Fatalf("tokens entries = %d, want 2: %#v (warnings: %v)", len(res.Entries), res.Entries, res.Warnings)
	}

	// Expected per-turn totals (tests/fixtures/codebuddy/conversation-schema.json
	// perStepTokens, deduped by messageId).
	wantByTurn := map[int]struct {
		input, output, cache, reasoning int
	}{
		0: {input: 2800, output: 200, cache: 1536, reasoning: 64},
		1: {input: 900, output: 60, cache: 256, reasoning: 12},
	}
	seenTurns := map[int]int{}
	for _, raw := range res.Entries {
		entry, ok := raw.(map[string]interface{})
		if !ok {
			t.Fatalf("entry shape = %#v", raw)
		}
		if entry["type"] != "assistant" || entry["provider"] != conversation.ProviderCodebuddy || entry["session_id"] != codebuddyFixtureSessionID {
			t.Fatalf("entry identity = %#v", entry)
		}
		turnIndex, ok := numericInt(entry["turn_index"])
		if !ok {
			t.Fatalf("entry turn_index = %#v", entry["turn_index"])
		}
		want, ok := wantByTurn[turnIndex]
		if !ok {
			t.Fatalf("unexpected turn_index %d", turnIndex)
		}
		seenTurns[turnIndex]++

		message, _ := entry["message"].(map[string]interface{})
		if message["model"] != "hy4-flash-free" {
			t.Errorf("turn %d message.model = %v, want hy4-flash-free", turnIndex, message["model"])
		}
		usage, ok := message["usage"].(map[string]interface{})
		if !ok {
			t.Fatalf("turn %d message.usage missing: %#v", turnIndex, message)
		}
		if got := usageInt(t, usage, "input_tokens"); got != want.input {
			t.Errorf("turn %d usage.input_tokens = %d, want %d", turnIndex, got, want.input)
		}
		if got := usageInt(t, usage, "output_tokens"); got != want.output {
			t.Errorf("turn %d usage.output_tokens = %d, want %d", turnIndex, got, want.output)
		}
		if got := usageInt(t, usage, "cache_tokens"); got != want.cache {
			t.Errorf("turn %d usage.cache_tokens = %d, want %d", turnIndex, got, want.cache)
		}
		if got := usageInt(t, usage, "reasoning_output_tokens"); got != want.reasoning {
			t.Errorf("turn %d usage.reasoning_output_tokens = %d, want %d", turnIndex, got, want.reasoning)
		}
	}
	if seenTurns[0] != 1 || seenTurns[1] != 1 {
		t.Errorf("records per turn = %v, want one per turn", seenTurns)
	}
}

// TestCodebuddyTokenSignalExactSession covers the exact-session fast path:
// GetSession (model + cumulative session usage) -> LoadTurns -> Normalize.
func TestCodebuddyTokenSignalExactSession(t *testing.T) {
	d := fixtureDispatcher(t)

	res, err := queries.HandleQueryTokenUsage(d, "project", map[string]interface{}{
		"type": "tokens", "provider": "codebuddy", "session_id": codebuddyFixtureSessionID,
	})
	if err != nil {
		t.Fatalf("query_session_signals(tokens, session_id): %v", err)
	}
	if len(res.Entries) != 2 {
		t.Fatalf("exact-session tokens entries = %d, want 2: %#v (warnings: %v)", len(res.Entries), res.Entries, res.Warnings)
	}
}

// TestCodebuddyTokenSignalCorruptFailsClosed proves a damaged token value is
// never silently reported as zero usage at the signal layer: a listing query
// yields no entries (the corrupt session is skipped, its line-numbered
// diagnostic recorded on the provider — see
// TestListSessionsWarnsOnCorruptToken), and an exact-session query fails
// closed rather than returning an empty result. The line-numbered diagnostic
// itself is asserted at the provider surface
// (TestNonNumericTokenFailsClosedWithLine); BuildForSession summarizes any
// GetSession error as "not found" for every provider.
func TestCodebuddyTokenSignalCorruptFailsClosed(t *testing.T) {
	body := strings.Join([]string{
		`{"type":"message","role":"user","id":"u1","timestamp":1000,"cwd":"/workspace/example-project","content":[{"type":"input_text","text":"hi"}]}`,
		`{"type":"message","role":"assistant","id":"a1","timestamp":2000,"cwd":"/workspace/example-project","content":[{"type":"output_text","text":"ok"}],"providerData":{"messageId":"m1","model":"hy4","rawUsage":{"prompt_tokens":"1200","completion_tokens":80}}}`,
	}, "\n") + "\n"
	d := newCodebuddyDispatcher(t, "aaaaaaaa-0000-4000-8000-000000000001", codebuddyFixtureCWD, body)

	res, err := queries.HandleQueryTokenUsage(d, "project", map[string]interface{}{
		"type": "tokens", "provider": "codebuddy",
	})
	if err != nil {
		t.Fatalf("listing must tolerate one corrupt session, got error: %v", err)
	}
	if len(res.Entries) != 0 {
		t.Fatalf("corrupt session produced token entries: %#v", res.Entries)
	}

	if _, err := queries.HandleQueryTokenUsage(d, "project", map[string]interface{}{
		"type": "tokens", "provider": "codebuddy", "session_id": "aaaaaaaa-0000-4000-8000-000000000001",
	}); err == nil {
		t.Fatal("exact-session token query accepted a corrupt transcript")
	}
}

// TestCodebuddyTokenSignalMissingUsageIsZero covers the "缺失 usage 为零值"
// arm: a turn that reports no usage produces no token record at all rather
// than a fabricated zero-valued one.
func TestCodebuddyTokenSignalMissingUsageIsZero(t *testing.T) {
	body := strings.Join([]string{
		`{"type":"message","role":"user","id":"u1","timestamp":1000,"cwd":"/workspace/example-project","content":[{"type":"input_text","text":"hi"}]}`,
		`{"type":"message","role":"assistant","id":"a1","timestamp":2000,"cwd":"/workspace/example-project","content":[{"type":"output_text","text":"ok"}],"providerData":{"messageId":"m1","model":"hy4"}}`,
	}, "\n") + "\n"
	d := newCodebuddyDispatcher(t, "bbbbbbbb-0000-4000-8000-000000000002", codebuddyFixtureCWD, body)

	res, err := queries.HandleQueryTokenUsage(d, "project", map[string]interface{}{
		"type": "tokens", "provider": "codebuddy",
	})
	if err != nil {
		t.Fatalf("query_session_signals(tokens): %v", err)
	}
	if len(res.Entries) != 0 {
		t.Fatalf("usage-less turn produced token entries: %#v", res.Entries)
	}
}
