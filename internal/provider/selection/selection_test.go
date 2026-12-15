package selection

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/yaleh/meta-cc/internal/config"
	"github.com/yaleh/meta-cc/internal/conversation"
)

// TestResolveSelectsProviderSet pins the complete name-to-provider-set
// mapping, including declaration order for "all" (which fixes downstream
// warning order) and the empty-name host-default rule (DIR-073).
func TestResolveSelectsProviderSet(t *testing.T) {
	tests := []struct {
		name string
		want []conversation.ProviderID
	}{
		{"claude", []conversation.ProviderID{conversation.ProviderClaude}},
		{"codex", []conversation.ProviderID{conversation.ProviderCodex}},
		{"agy", []conversation.ProviderID{conversation.ProviderAgy}},
		{"codebuddy", []conversation.ProviderID{conversation.ProviderCodebuddy}},
		{"all", []conversation.ProviderID{conversation.ProviderClaude, conversation.ProviderCodex, conversation.ProviderAgy, conversation.ProviderCodebuddy}},
	}
	for _, tt := range tests {
		got, err := Resolve(tt.name)
		if err != nil {
			t.Fatalf("Resolve(%q): unexpected error: %v", tt.name, err)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Resolve(%q) = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// TestResolveOmittedFollowsHostDefault proves an empty name resolves through
// the process host default, never a hard-coded provider.
func TestResolveOmittedFollowsHostDefault(t *testing.T) {
	for _, host := range []string{"codex", "claude", "agy", "codebuddy"} {
		restore := config.SwapProcessDefault(host)
		got, err := Resolve("")
		restore()
		if err != nil {
			t.Fatalf("Resolve(\"\"): unexpected error with host=%s: %v", host, err)
		}
		if want := []conversation.ProviderID{conversation.ProviderID(host)}; !reflect.DeepEqual(got, want) {
			t.Errorf("Resolve(\"\") with host=%s = %v, want %v", host, got, want)
		}
	}
}

// TestResolveAllReturnsCopy proves the "all" result is a fresh slice: a caller
// that sorts or truncates it must not corrupt the canonical set for the next
// call.
func TestResolveAllReturnsCopy(t *testing.T) {
	first, err := Resolve("all")
	if err != nil {
		t.Fatalf("Resolve(all): %v", err)
	}
	first[0] = conversation.ProviderID("mutated")

	second, err := Resolve("all")
	if err != nil {
		t.Fatalf("Resolve(all) after mutation: %v", err)
	}
	want := []conversation.ProviderID{conversation.ProviderClaude, conversation.ProviderCodex, conversation.ProviderAgy, conversation.ProviderCodebuddy}
	if !reflect.DeepEqual(second, want) {
		t.Errorf("Resolve(all) after mutating a previous result = %v, want %v", second, want)
	}
}

// TestResolveRejectsUnknownProvider pins the canonical error message callers
// have always received, so consolidating the resolver did not drift the
// user-visible surface.
func TestResolveRejectsUnknownProvider(t *testing.T) {
	got, err := Resolve("bogus")
	if err == nil {
		t.Fatal("expected error for invalid provider")
	}
	if got != nil {
		t.Errorf("Resolve(bogus) = %v, want nil provider set", got)
	}
	want := `invalid provider "bogus": must be "claude", "codex", "agy", "codebuddy", or "all"`
	if err.Error() != want {
		t.Errorf("error = %q, want %q", err.Error(), want)
	}
}

// TestNames pins the canonical name list, which is what "adding a fourth
// provider" would extend.
func TestNames(t *testing.T) {
	want := []string{"claude", "codex", "agy", "codebuddy"}
	if got := Names(); !reflect.DeepEqual(got, want) {
		t.Errorf("Names() = %v, want %v", got, want)
	}
}

// TestIsAll proves only the all pseudo-provider (or an empty name resolving to
// it) selects the fan-out.
func TestIsAll(t *testing.T) {
	restore := config.SwapProcessDefault("claude")
	defer restore()

	if !IsAll("all") {
		t.Error(`IsAll("all") = false, want true`)
	}
	for _, name := range []string{"claude", "codex", ""} {
		if IsAll(name) {
			t.Errorf("IsAll(%q) = true, want false", name)
		}
	}
}

// TestInvalidErrorIsCanonical pins the shared error helper on its own, so the
// dispatcher can reuse it without a second copy of the message.
func TestInvalidErrorIsCanonical(t *testing.T) {
	want := `invalid provider "gemini": must be "claude", "codex", "agy", "codebuddy", or "all"`
	if got := InvalidError("gemini").Error(); got != want {
		t.Errorf("InvalidError = %q, want %q", got, want)
	}
}

// TestHostsDeclarationMatchesSelectionNames is DEPLOY-001's cross-check: the
// host contract in plugin-src/hosts.json must declare exactly the provider
// names this package resolves, in the same order. Adding, renaming, or
// reordering a provider without updating the declaration (or vice versa) fails
// here instead of drifting silently.
func TestHostsDeclarationMatchesSelectionNames(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed; cannot locate the repository root")
	}
	root := filepath.Dir(file)
	for {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(root)
		if parent == root {
			t.Fatalf("no go.mod above %s; cannot locate the repository root", file)
		}
		root = parent
	}

	data, err := os.ReadFile(filepath.Join(root, "plugin-src", "hosts.json"))
	if err != nil {
		t.Fatalf("read plugin-src/hosts.json: %v", err)
	}
	var declared struct {
		HostOrder []string `json:"hostOrder"`
		Hosts     map[string]struct {
			Provider string `json:"provider"`
		} `json:"hosts"`
	}
	if err := json.Unmarshal(data, &declared); err != nil {
		t.Fatalf("parse plugin-src/hosts.json: %v", err)
	}

	want := Names()
	if !reflect.DeepEqual(declared.HostOrder, want) {
		t.Errorf("hosts.json hostOrder = %v, want selection.Names() = %v", declared.HostOrder, want)
	}
	if len(declared.Hosts) != len(want) {
		t.Errorf("hosts.json declares %d hosts, selection.Names() has %d", len(declared.Hosts), len(want))
	}
	for _, name := range want {
		host, ok := declared.Hosts[name]
		if !ok {
			t.Errorf("hosts.json is missing host %q that selection.Names() resolves", name)
			continue
		}
		if host.Provider != name {
			t.Errorf("hosts.json hosts.%s.provider = %q, want %q", name, host.Provider, name)
		}
		resolved, err := Resolve(name)
		if err != nil {
			t.Errorf("Resolve(%q): unexpected error: %v", name, err)
			continue
		}
		wantSet := []conversation.ProviderID{conversation.ProviderID(name)}
		if !reflect.DeepEqual(resolved, wantSet) {
			t.Errorf("Resolve(%q) = %v, want %v", name, resolved, wantSet)
		}
	}
}
