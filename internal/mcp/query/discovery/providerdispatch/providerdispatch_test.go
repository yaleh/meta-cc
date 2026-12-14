package providerdispatch

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// recordingBuilder returns a Builder that appends name to calls and produces
// the given result/error, so a test can prove which provider actually ran and
// in what order.
func recordingBuilder(name string, calls *[]string, result map[string]interface{}, err error) Builder {
	return func(ctx context.Context) (map[string]interface{}, error) {
		if ctx == nil {
			panic("builder received a nil context")
		}
		*calls = append(*calls, name)
		return result, err
	}
}

func twoProviders(calls *[]string, codexErr error) []Provider {
	return []Provider{
		{Name: "claude", Build: recordingBuilder("claude", calls, map[string]interface{}{"from": "claude"}, nil)},
		{Name: "codex", Build: recordingBuilder("codex", calls, map[string]interface{}{"from": "codex"}, codexErr)},
	}
}

// TestDispatchSelectsNamedProvider pins that a concrete provider runs only its
// own builder and returns that builder's result untouched.
func TestDispatchSelectsNamedProvider(t *testing.T) {
	var calls []string
	got, err := Dispatch(context.Background(), "codex", "project", twoProviders(&calls, nil), nil)
	if err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	if len(calls) != 1 || calls[0] != "codex" {
		t.Fatalf("builders called = %v, want [codex]", calls)
	}
	if got["from"] != "codex" {
		t.Errorf("result = %v, want the codex builder's result", got)
	}
}

// TestDispatchRejectsInvalidProvider pins the exact error message callers have
// always received, now derived from the declared provider names.
func TestDispatchRejectsInvalidProvider(t *testing.T) {
	var calls []string
	_, err := Dispatch(context.Background(), "bogus", "project", twoProviders(&calls, nil), nil)
	if err == nil {
		t.Fatal("expected error for invalid provider")
	}
	want := `invalid provider "bogus": must be "claude", "codex", "agy", "codebuddy", or "all"`
	if err.Error() != want {
		t.Errorf("error = %q, want %q", err.Error(), want)
	}
	if len(calls) != 0 {
		t.Errorf("builders called = %v, want none", calls)
	}
}

// TestDispatchAllFansOutInDeclaredOrder pins the all-provider envelope and that
// providers are visited in declaration order (which fixes warning order).
func TestDispatchAllFansOutInDeclaredOrder(t *testing.T) {
	var calls []string
	got, err := Dispatch(context.Background(), "all", "project", twoProviders(&calls, nil), nil)
	if err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	if want := []string{"claude", "codex"}; strings.Join(calls, ",") != strings.Join(want, ",") {
		t.Fatalf("builders called = %v, want %v", calls, want)
	}
	if got["provider"] != "all" || got["scope"] != "project" {
		t.Errorf("envelope = %v, want provider=all scope=project", got)
	}
	providers, ok := got["providers"].(map[string]interface{})
	if !ok || len(providers) != 2 || providers["claude"] == nil || providers["codex"] == nil {
		t.Errorf("providers = %v, want both providers present", got["providers"])
	}

	// A healthy fan-out must keep serializing warnings as JSON null (a nil
	// slice), exactly as the pre-shared copies did — an empty array would be a
	// silent response-shape change.
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal envelope: %v", err)
	}
	if !strings.Contains(string(encoded), `"warnings":null`) {
		t.Errorf("envelope JSON = %s, want warnings:null", encoded)
	}
}

// TestDispatchAllPartialFailure pins that a failing provider is reported as a
// warning while the surviving provider still reaches the caller.
func TestDispatchAllPartialFailure(t *testing.T) {
	var calls []string
	got, err := Dispatch(context.Background(), "all", "project", twoProviders(&calls, errors.New("boom")), nil)
	if err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	providers := got["providers"].(map[string]interface{})
	if len(providers) != 1 || providers["claude"] == nil {
		t.Errorf("providers = %v, want only claude", providers)
	}
	warnings := got["warnings"].([]string)
	if len(warnings) != 1 || warnings[0] != "codex: boom" {
		t.Errorf("warnings = %v, want [codex: boom]", warnings)
	}
}

// TestDispatchAllTotalFailure pins that the fan-out fails only when no provider
// produced data, naming every provider's error.
func TestDispatchAllTotalFailure(t *testing.T) {
	var calls []string
	providers := []Provider{
		{Name: "claude", Build: recordingBuilder("claude", &calls, nil, errors.New("boom-claude"))},
		{Name: "codex", Build: recordingBuilder("codex", &calls, nil, errors.New("boom-codex"))},
	}
	_, err := Dispatch(context.Background(), "all", "project", providers, nil)
	if err == nil {
		t.Fatal("expected error when every provider fails")
	}
	want := "no session data available for any provider: claude: boom-claude; codex: boom-codex"
	if err.Error() != want {
		t.Errorf("error = %q, want %q", err.Error(), want)
	}
}

// TestDispatchAllMergesExtra pins that tool-specific envelope fields (metadata
// adds a timestamp, directory does not) survive the shared fan-out.
func TestDispatchAllMergesExtra(t *testing.T) {
	var calls []string
	got, err := Dispatch(context.Background(), "all", "project", twoProviders(&calls, nil), map[string]interface{}{
		"timestamp": "2026-11-27T00:00:00Z",
	})
	if err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	if got["timestamp"] != "2026-11-27T00:00:00Z" {
		t.Errorf("timestamp = %v, want the extra field merged in", got["timestamp"])
	}
	if got["provider"] != "all" {
		t.Errorf("provider = %v, want all", got["provider"])
	}
}
