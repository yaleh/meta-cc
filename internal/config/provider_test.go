package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// TestLoadProviderConfig is the DIR-073 table-driven contract for the
// central default-provider resolver: META_CC_HOST (injected by the plugin
// manifests) decides which corpus an omitted `provider` argument searches,
// unset means the documented standalone fallback (claude), and anything
// invalid fails Load() visibly instead of silently reading wrong history.
func TestLoadProviderConfig(t *testing.T) {
	tests := []struct {
		name        string
		hostEnv     string
		setEnv      bool
		wantHost    string
		wantDefault string
		wantErr     string // substring of the Load() error; empty means no error
	}{
		{name: "unset falls back to claude", setEnv: false, wantHost: "", wantDefault: "claude"},
		{name: "claude host", hostEnv: "claude", setEnv: true, wantHost: "claude", wantDefault: "claude"},
		{name: "codex host", hostEnv: "codex", setEnv: true, wantHost: "codex", wantDefault: "codex"},
		{name: "agy host", hostEnv: "agy", setEnv: true, wantHost: "agy", wantDefault: "agy"},
		{name: "codebuddy host", hostEnv: "codebuddy", setEnv: true, wantHost: "codebuddy", wantDefault: "codebuddy"},
		{name: "upper case codebuddy host", hostEnv: "CodeBuddy", setEnv: true, wantHost: "codebuddy", wantDefault: "codebuddy"},
		{name: "upper case agy host", hostEnv: "AGY", setEnv: true, wantHost: "agy", wantDefault: "agy"},
		{name: "host value is normalized", hostEnv: "  Codex ", setEnv: true, wantHost: "codex", wantDefault: "codex"},
		{name: "upper case host", hostEnv: "CLAUDE", setEnv: true, wantHost: "claude", wantDefault: "claude"},
		{name: "invalid host fails visibly", hostEnv: "openai", setEnv: true, wantErr: "META_CC_HOST"},
		{name: "all is not a host", hostEnv: "all", setEnv: true, wantErr: "META_CC_HOST"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setEnv {
				t.Setenv(HostEnv, tt.hostEnv)
			} else {
				t.Setenv(HostEnv, "")
			}
			restore := SwapProcessDefault(StandaloneHostFallback)
			defer restore()

			cfg, err := Load()
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("Load() succeeded, want error containing %q", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Load() error %q does not mention %q (must be actionable)", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Load() unexpected error: %v", err)
			}
			if cfg.Provider.Host != tt.wantHost {
				t.Errorf("Provider.Host = %q, want %q", cfg.Provider.Host, tt.wantHost)
			}
			if cfg.Provider.Default != tt.wantDefault {
				t.Errorf("Provider.Default = %q, want %q", cfg.Provider.Default, tt.wantDefault)
			}
			// Load() publishes the validated default as the process-wide
			// source of truth every provider-aware tool reads.
			if got := OmittedProviderDefault(); got != tt.wantDefault {
				t.Errorf("OmittedProviderDefault() = %q, want %q", got, tt.wantDefault)
			}
		})
	}
}

// TestOmittedProviderDefault_StandaloneFallback covers processes that never
// call Load() (library embedding, tests): the default is deterministic.
func TestOmittedProviderDefault_StandaloneFallback(t *testing.T) {
	restore := SwapProcessDefault(StandaloneHostFallback)
	defer restore()
	if got := OmittedProviderDefault(); got != "claude" {
		t.Fatalf("standalone fallback = %q, want %q", got, "claude")
	}
}

// TestSwapProcessDefault proves the test/override seam restores exactly.
func TestSwapProcessDefault(t *testing.T) {
	restore := SwapProcessDefault("codex")
	if got := OmittedProviderDefault(); got != "codex" {
		t.Fatalf("after swap = %q, want codex", got)
	}
	restore()
	if got := OmittedProviderDefault(); got != StandaloneHostFallback {
		t.Fatalf("after restore = %q, want %q", got, StandaloneHostFallback)
	}
}

// TestValidHosts pins the accepted META_CC_HOST set, which Config.Validate
// and the invalid-host diagnostic both derive from. "all" is a provider
// pseudo-name, never a host.
func TestValidHosts(t *testing.T) {
	want := []string{HostClaude, HostCodex, HostAgy, HostCodebuddy}
	got := ValidHosts()
	if len(got) != len(want) {
		t.Fatalf("ValidHosts() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("ValidHosts()[%d] = %q, want %q", i, got[i], want[i])
		}
		if !IsValidHost(want[i]) {
			t.Errorf("IsValidHost(%q) = false, want true", want[i])
		}
	}
	for _, invalid := range []string{"", "all", "openai"} {
		if IsValidHost(invalid) {
			t.Errorf("IsValidHost(%q) = true, want false", invalid)
		}
	}
}

// TestResolveProvider is the DIR-073 contract for the single shared resolver:
// an explicit provider always wins; an omitted/empty/non-string value falls
// back to the process default. The test swaps the default away from the
// standalone fallback so a passing case proves the resolver actually reads it
// rather than hard-coding "claude".
func TestResolveProvider(t *testing.T) {
	restore := SwapProcessDefault("codex")
	defer restore()

	tests := []struct {
		name  string
		value interface{}
		want  string
	}{
		{name: "explicit provider passes through", value: "claude", want: "claude"},
		{name: "explicit agy passes through", value: "agy", want: "agy"},
		{name: "explicit all passes through", value: "all", want: "all"},
		{name: "empty provider falls back to default", value: "", want: "codex"},
		{name: "nil provider falls back to default", value: nil, want: "codex"},
		{name: "non-string provider falls back to default", value: 42, want: "codex"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ResolveProvider(tt.value); got != tt.want {
				t.Errorf("ResolveProvider(%v) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// DEPLOY-001: plugin-src/hosts.json is the single per-host deployment
// declaration. These tests keep it machine-honest: the declared host set and
// order must equal ValidHosts(), every declared deployment surface must be
// present and non-empty (unknown hosts and missing fields fail closed), and
// the tracked registration/install/verify paths it names must actually exist.
// ---------------------------------------------------------------------------

const hostsDeclarationRelPath = "plugin-src/hosts.json"

// hostsDeclaration is the top-level shape. Hosts is kept raw so an unknown
// host key can be rejected by name rather than silently ignored by decoding.
type hostsDeclaration struct {
	HostOrder []string                   `json:"hostOrder"`
	Hosts     map[string]json.RawMessage `json:"hosts"`
}

type hostConfigDeclaration struct {
	Path         string   `json:"path"`
	Scopes       []string `json:"scopes"`
	Shape        string   `json:"shape"`
	HostEnvKey   string   `json:"hostEnvKey"`
	HostEnvValue string   `json:"hostEnvValue"`
	Launcher     string   `json:"launcher"`
}

type hostSkillsDeclaration struct {
	Set      []string `json:"set"`
	Delivery string   `json:"delivery"`
	Source   *string  `json:"source"`
}

type hostUserInstallDeclaration struct {
	Kind       string `json:"kind"`
	Command    string `json:"command"`
	ConfigFile string `json:"configFile"`
	Script     string `json:"script"`
	PathSuffix string `json:"pathSuffix"`
}

type hostDevChannelDeclaration struct {
	Kind    string   `json:"kind"`
	Command string   `json:"command"`
	Writes  []string `json:"writes"`
	Script  string   `json:"script"`
	Why     string   `json:"why"`
}

type hostVerifyDeclaration struct {
	Cmd    string `json:"cmd"`
	Exit   string `json:"exit"`
	Script string `json:"script"`
}

// hostDeclaration is one host's contract. Pointer/raw fields distinguish
// "absent" from a legitimate false/false-y value (projectScoped: false must be
// declared, not omitted).
type hostDeclaration struct {
	Provider      string                      `json:"provider"`
	Role          string                      `json:"role"`
	Invocation    string                      `json:"invocation"`
	Config        *hostConfigDeclaration      `json:"config"`
	ProjectScoped *bool                       `json:"projectScoped"`
	Skills        *hostSkillsDeclaration      `json:"skills"`
	UserInstall   *hostUserInstallDeclaration `json:"userInstall"`
	DevChannel    *hostDevChannelDeclaration  `json:"devChannel"`
	Verify        *hostVerifyDeclaration      `json:"verify"`
	Docs          []string                    `json:"docs"`
}

// validateHostsDeclaration parses the declaration and enforces the contract:
// hostOrder == validHosts (set AND order), no unknown host keys, and every
// host carries the readable config/scope/dev/verify surfaces. A malformed or
// incomplete declaration returns an error instead of yielding an empty map.
func validateHostsDeclaration(data []byte, validHosts []string) (map[string]hostDeclaration, error) {
	var decl hostsDeclaration
	if err := json.Unmarshal(data, &decl); err != nil {
		return nil, fmt.Errorf("parse hosts declaration: %w", err)
	}
	if len(decl.Hosts) == 0 {
		return nil, fmt.Errorf("hosts: no hosts declared")
	}
	if !reflect.DeepEqual(decl.HostOrder, validHosts) {
		return nil, fmt.Errorf("hostOrder = %v, want ValidHosts() = %v", decl.HostOrder, validHosts)
	}
	accepted := make(map[string]bool, len(validHosts))
	for _, name := range validHosts {
		accepted[name] = true
	}
	for name := range decl.Hosts {
		if !accepted[name] {
			return nil, fmt.Errorf("hosts.%s: unknown host (not in ValidHosts())", name)
		}
	}

	parsed := make(map[string]hostDeclaration, len(validHosts))
	for _, name := range validHosts {
		raw, ok := decl.Hosts[name]
		if !ok {
			return nil, fmt.Errorf("hosts.%s: missing (hostOrder declares it)", name)
		}
		var host hostDeclaration
		if err := json.Unmarshal(raw, &host); err != nil {
			return nil, fmt.Errorf("hosts.%s: %w", name, err)
		}
		if err := host.validate(name); err != nil {
			return nil, fmt.Errorf("hosts.%s: %w", name, err)
		}
		parsed[name] = host
	}
	return parsed, nil
}

func (h hostDeclaration) validate(name string) error {
	if h.Provider != name {
		return fmt.Errorf("provider = %q, want the host key %q", h.Provider, name)
	}
	if strings.TrimSpace(h.Role) == "" {
		return fmt.Errorf("role is empty")
	}
	if strings.TrimSpace(h.Invocation) == "" {
		return fmt.Errorf("invocation is empty")
	}
	if h.Config == nil {
		return fmt.Errorf("config is missing")
	}
	if strings.TrimSpace(h.Config.Path) == "" {
		return fmt.Errorf("config.path is empty")
	}
	if len(h.Config.Scopes) == 0 {
		return fmt.Errorf("config.scopes is empty")
	}
	if h.Config.HostEnvKey != HostEnv {
		return fmt.Errorf("config.hostEnvKey = %q, want %q", h.Config.HostEnvKey, HostEnv)
	}
	if h.Config.HostEnvValue != name {
		return fmt.Errorf("config.hostEnvValue = %q, want %q", h.Config.HostEnvValue, name)
	}
	if strings.TrimSpace(h.Config.Launcher) == "" {
		return fmt.Errorf("config.launcher is empty")
	}
	if h.ProjectScoped == nil {
		return fmt.Errorf("projectScoped is missing (declare false rather than omitting it)")
	}
	if h.Skills == nil {
		return fmt.Errorf("skills is missing")
	}
	if strings.TrimSpace(h.Skills.Delivery) == "" {
		return fmt.Errorf("skills.delivery is empty")
	}
	if h.Skills.Delivery != "none" {
		if len(h.Skills.Set) == 0 {
			return fmt.Errorf("skills.set is empty for delivery %q", h.Skills.Delivery)
		}
		if h.Skills.Source == nil || strings.TrimSpace(*h.Skills.Source) == "" {
			return fmt.Errorf("skills.source is empty for delivery %q", h.Skills.Delivery)
		}
	}
	if h.UserInstall == nil {
		return fmt.Errorf("userInstall is missing")
	}
	for key, value := range map[string]string{
		"userInstall.kind":       h.UserInstall.Kind,
		"userInstall.command":    h.UserInstall.Command,
		"userInstall.configFile": h.UserInstall.ConfigFile,
		"userInstall.script":     h.UserInstall.Script,
		"userInstall.pathSuffix": h.UserInstall.PathSuffix,
	} {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("%s is empty", key)
		}
	}
	if h.DevChannel == nil {
		return fmt.Errorf("devChannel is missing")
	}
	if strings.TrimSpace(h.DevChannel.Kind) == "" {
		return fmt.Errorf("devChannel.kind is empty")
	}
	if strings.TrimSpace(h.DevChannel.Command) == "" {
		return fmt.Errorf("devChannel.command is empty")
	}
	if len(h.DevChannel.Writes) == 0 {
		return fmt.Errorf("devChannel.writes is empty")
	}
	if strings.TrimSpace(h.DevChannel.Script) == "" {
		return fmt.Errorf("devChannel.script is empty")
	}
	if strings.TrimSpace(h.DevChannel.Why) == "" {
		return fmt.Errorf("devChannel.why is empty")
	}
	if h.Verify == nil {
		return fmt.Errorf("verify is missing")
	}
	if strings.TrimSpace(h.Verify.Cmd) == "" {
		return fmt.Errorf("verify.cmd is empty")
	}
	if strings.TrimSpace(h.Verify.Exit) == "" {
		return fmt.Errorf("verify.exit is empty (state the exit-code contract)")
	}
	if strings.TrimSpace(h.Verify.Script) == "" {
		return fmt.Errorf("verify.script is empty")
	}
	if len(h.Docs) == 0 {
		return fmt.Errorf("docs is empty")
	}
	return nil
}

// repoRootFromTest resolves the checkout root from this test file, so the
// declaration is read from the worktree/checkout the test belongs to.
func repoRootFromTest(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed; cannot locate the repository root")
	}
	dir := filepath.Dir(file)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("no go.mod above %s; cannot locate the repository root", file)
		}
		dir = parent
	}
}

func readHostsDeclaration(t *testing.T) (string, []byte) {
	t.Helper()
	root := repoRootFromTest(t)
	data, err := os.ReadFile(filepath.Join(root, hostsDeclarationRelPath))
	if err != nil {
		t.Fatalf("read %s: %v", hostsDeclarationRelPath, err)
	}
	return root, data
}

// TestHostsDeclarationMatchesValidHosts is the good-path check: the
// declaration is complete, its order equals ValidHosts(), and every host name
// is accepted by the runtime host set.
func TestHostsDeclarationMatchesValidHosts(t *testing.T) {
	root, data := readHostsDeclaration(t)
	parsed, err := validateHostsDeclaration(data, ValidHosts())
	if err != nil {
		t.Fatalf("hosts declaration is invalid: %v", err)
	}
	if len(parsed) != len(ValidHosts()) {
		t.Fatalf("parsed %d hosts, want %d", len(parsed), len(ValidHosts()))
	}
	for name := range parsed {
		if !IsValidHost(name) {
			t.Errorf("declared host %q is not in ValidHosts()", name)
		}
	}
	// The file must be the tracked one in this checkout, not a stray copy.
	if _, err := os.Stat(filepath.Join(root, hostsDeclarationRelPath)); err != nil {
		t.Fatalf("declaration is not tracked in this checkout: %v", err)
	}
}

// TestHostsDeclarationFailsClosed proves the contract cannot be loosened by
// editing the declaration: an unknown host, a reordered/missing host, or any
// missing deployment field is an error rather than a silent skip.
func TestHostsDeclarationFailsClosed(t *testing.T) {
	_, data := readHostsDeclaration(t)

	mutate := func(t *testing.T, edit func(doc map[string]any)) []byte {
		t.Helper()
		var doc map[string]any
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatalf("unmarshal base declaration: %v", err)
		}
		edit(doc)
		out, err := json.Marshal(doc)
		if err != nil {
			t.Fatalf("marshal mutated declaration: %v", err)
		}
		return out
	}
	hostsOf := func(t *testing.T, doc map[string]any) map[string]any {
		t.Helper()
		hosts, ok := doc["hosts"].(map[string]any)
		if !ok {
			t.Fatal("base declaration has no hosts object")
		}
		return hosts
	}
	agyOf := func(t *testing.T, doc map[string]any) map[string]any {
		t.Helper()
		agy, ok := hostsOf(t, doc)["agy"].(map[string]any)
		if !ok {
			t.Fatal("base declaration has no hosts.agy object")
		}
		return agy
	}

	tests := []struct {
		name string
		edit func(t *testing.T, doc map[string]any)
	}{
		{"unknown host is rejected", func(t *testing.T, doc map[string]any) {
			hosts := hostsOf(t, doc)
			hosts["openai"] = agyOf(t, doc)
		}},
		{"missing host is rejected", func(t *testing.T, doc map[string]any) {
			delete(hostsOf(t, doc), "agy")
		}},
		{"reordered hostOrder is rejected", func(t *testing.T, doc map[string]any) {
			doc["hostOrder"] = []any{"claude", "codex", "codebuddy", "agy"}
		}},
		{"missing hostOrder entry is rejected", func(t *testing.T, doc map[string]any) {
			doc["hostOrder"] = []any{"claude", "codex", "agy"}
		}},
		{"missing config is rejected", func(t *testing.T, doc map[string]any) {
			delete(agyOf(t, doc), "config")
		}},
		{"empty config.scopes is rejected", func(t *testing.T, doc map[string]any) {
			agyOf(t, doc)["config"].(map[string]any)["scopes"] = []any{}
		}},
		{"missing projectScoped is rejected", func(t *testing.T, doc map[string]any) {
			delete(agyOf(t, doc), "projectScoped")
		}},
		{"mismatched provider is rejected", func(t *testing.T, doc map[string]any) {
			agyOf(t, doc)["provider"] = "codex"
		}},
		{"missing devChannel is rejected", func(t *testing.T, doc map[string]any) {
			delete(agyOf(t, doc), "devChannel")
		}},
		{"empty verify.exit is rejected", func(t *testing.T, doc map[string]any) {
			agyOf(t, doc)["verify"].(map[string]any)["exit"] = ""
		}},
		{"empty userInstall.pathSuffix is rejected", func(t *testing.T, doc map[string]any) {
			agyOf(t, doc)["userInstall"].(map[string]any)["pathSuffix"] = ""
		}},
		{"missing docs is rejected", func(t *testing.T, doc map[string]any) {
			agyOf(t, doc)["docs"] = []any{}
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mutated := mutate(t, func(doc map[string]any) { tt.edit(t, doc) })
			if _, err := validateHostsDeclaration(mutated, ValidHosts()); err == nil {
				t.Fatal("validateHostsDeclaration accepted an invalid declaration; it must fail closed")
			}
		})
	}
}

// TestHostsDeclarationPinsTrackedSurfaces stops the declaration from becoming
// prose: every registration file it names must exist, carry the declared
// META_CC_HOST marker and launcher, and every install/verify/dev script and
// doc it names must exist. The user-install path suffix must appear in the
// script that writes it, so an installer cannot silently hard-code a different
// location than the declaration.
func TestHostsDeclarationPinsTrackedSurfaces(t *testing.T) {
	root, data := readHostsDeclaration(t)
	parsed, err := validateHostsDeclaration(data, ValidHosts())
	if err != nil {
		t.Fatalf("hosts declaration is invalid: %v", err)
	}

	for name, host := range parsed {
		t.Run(name, func(t *testing.T) {
			// 1. The declared registration source exists and is really meta-cc's.
			configPath := filepath.Join(root, host.Config.Path)
			configBytes, err := os.ReadFile(configPath)
			if err != nil {
				t.Fatalf("config.path %s does not exist: %v", host.Config.Path, err)
			}
			var document map[string]json.RawMessage
			if err := json.Unmarshal(configBytes, &document); err != nil {
				t.Fatalf("%s is not valid JSON: %v", host.Config.Path, err)
			}
			servers := document
			if wrapped, ok := document["mcpServers"]; ok {
				if err := json.Unmarshal(wrapped, &servers); err != nil {
					t.Fatalf("%s mcpServers is not an object: %v", host.Config.Path, err)
				}
			}
			entryRaw, ok := servers["meta-cc"]
			if !ok {
				t.Fatalf("%s does not declare the meta-cc server", host.Config.Path)
			}
			var entry struct {
				Command string            `json:"command"`
				Args    []string          `json:"args"`
				Env     map[string]string `json:"env"`
			}
			if err := json.Unmarshal(entryRaw, &entry); err != nil {
				t.Fatalf("%s meta-cc entry is not an object: %v", host.Config.Path, err)
			}
			if got := entry.Env[host.Config.HostEnvKey]; got != name {
				t.Errorf("%s meta-cc env %s = %q, want %q", host.Config.Path, host.Config.HostEnvKey, got, name)
			}
			launcherFound := entry.Command == host.Config.Launcher
			for _, arg := range entry.Args {
				if arg == host.Config.Launcher {
					launcherFound = true
				}
			}
			if !launcherFound {
				t.Errorf("%s meta-cc command/args do not name the declared launcher %q (command=%q args=%v)",
					host.Config.Path, host.Config.Launcher, entry.Command, entry.Args)
			}

			// 2. The install script writes the declared user-level location.
			installScript, err := os.ReadFile(filepath.Join(root, host.UserInstall.Script))
			if err != nil {
				t.Fatalf("userInstall.script %s does not exist: %v", host.UserInstall.Script, err)
			}
			if !strings.Contains(string(installScript), host.UserInstall.PathSuffix) {
				t.Errorf("%s does not mention the declared user-install path suffix %q",
					host.UserInstall.Script, host.UserInstall.PathSuffix)
			}

			// 3. Verify and dev-channel scripts exist where declared.
			for label, script := range map[string]string{
				"verify.script":     host.Verify.Script,
				"devChannel.script": host.DevChannel.Script,
			} {
				if _, err := os.Stat(filepath.Join(root, script)); err != nil {
					t.Errorf("%s %s does not exist: %v", label, script, err)
				}
			}

			// 4. Every doc it points at exists.
			for _, doc := range host.Docs {
				if _, err := os.Stat(filepath.Join(root, doc)); err != nil {
					t.Errorf("docs entry %s does not exist: %v", doc, err)
				}
			}
		})
	}
}
