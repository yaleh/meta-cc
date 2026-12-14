package config

import (
	"os"
	"strings"
	"sync"
)

// HostEnv is the narrowly scoped environment contract (DIR-073) the plugin
// manifests use to tell the MCP binary which agent host launched it:
// "claude" for Claude Code, "codex" for the Codex CLI, "agy" for the Google
// Antigravity CLI, "codebuddy" for the CodeBuddy CLI. Manual/standalone
// installations may leave it unset (documented claude fallback) or set it
// explicitly to change the omitted-provider default without touching query
// arguments.
const HostEnv = "META_CC_HOST"

// Validated META_CC_HOST values — one per supported agent host.
const (
	HostClaude    = "claude"
	HostCodex     = "codex"
	HostAgy       = "agy"
	HostCodebuddy = "codebuddy"
)

// validHosts is the canonical set of accepted META_CC_HOST values, in
// declaration order. Config.Validate and its error text both derive from it,
// so adding a host lands once instead of drifting between the validation and
// its diagnostic. "all" is deliberately excluded: it is a provider-selection
// pseudo-name, not a launch host.
var validHosts = []string{HostClaude, HostCodex, HostAgy, HostCodebuddy}

// ValidHosts returns a copy of the accepted META_CC_HOST values in
// declaration order. Callers must not mutate the canonical set.
func ValidHosts() []string {
	return append([]string(nil), validHosts...)
}

// IsValidHost reports whether host is one of the accepted META_CC_HOST
// values.
func IsValidHost(host string) bool {
	for _, candidate := range validHosts {
		if candidate == host {
			return true
		}
	}
	return false
}

// StandaloneHostFallback is the deterministic default for processes with no
// META_CC_HOST: the pre-DIR-073 Claude-only behavior, preserved so manual
// MCP installations keep working unchanged.
const StandaloneHostFallback = HostClaude

// ProviderConfig holds the resolved host/default-provider pair.
type ProviderConfig struct {
	// Host is the normalized META_CC_HOST value ("" when unset).
	Host string

	// Default is the provider name every provider-aware tool resolves an
	// omitted/empty `provider` argument to: Host when set, otherwise
	// StandaloneHostFallback. Always a valid provider name (validated by
	// Config.Validate).
	Default string
}

// loadProviderConfig reads and normalizes META_CC_HOST. Validation happens
// in Config.Validate so an invalid host fails the whole Load() visibly.
func loadProviderConfig() ProviderConfig {
	host := strings.ToLower(strings.TrimSpace(os.Getenv(HostEnv)))
	def := host
	if def == "" {
		def = StandaloneHostFallback
	}
	return ProviderConfig{Host: host, Default: def}
}

var (
	processMu      sync.RWMutex
	processDefault = StandaloneHostFallback
)

// OmittedProviderDefault is the single source of truth every provider-aware
// tool (executor handlers, pipeline, stage-1 discovery, raw-file selection,
// analysis dispatch, query_sessions) uses to resolve an omitted/empty
// `provider` argument. It returns the value Load() validated and published
// at startup, or StandaloneHostFallback before/without Load().
func OmittedProviderDefault() string {
	processMu.RLock()
	defer processMu.RUnlock()
	return processDefault
}

// ResolveProvider applies the DIR-073 omitted-provider rule to a raw
// `provider` tool argument value: an explicit claude/codex/agy/all string
// passes through unchanged, while an omitted, empty, or non-string value
// resolves to OmittedProviderDefault — the host that launched this MCP
// process.
//
// This is the one implementation of that rule. The executor dispatch family
// (dispatch.ProviderParam) and Stage-1 discovery (stage.stageProviderArg)
// extract their own `args["provider"]` value and delegate the decision here,
// so the omitted-provider default can never drift between the two surfaces.
func ResolveProvider(value interface{}) string {
	if v, ok := value.(string); ok && v != "" {
		return v
	}
	return OmittedProviderDefault()
}

// applyProcessDefault publishes the validated default after a successful
// Load(). Kept unexported: production processes get exactly one source of
// truth (the validated config); tests use SwapProcessDefault.
func applyProcessDefault(def string) {
	processMu.Lock()
	processDefault = def
	processMu.Unlock()
}

// SwapProcessDefault replaces the process-wide omitted-provider default and
// returns a restore function. It is the override seam for tests and for
// embedding processes that manage configuration outside Load().
func SwapProcessDefault(def string) (restore func()) {
	processMu.Lock()
	prev := processDefault
	processDefault = def
	processMu.Unlock()
	return func() { applyProcessDefault(prev) }
}
