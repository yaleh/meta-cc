// Package selection owns the single provider-name resolver shared by every
// surface that accepts a `provider` tool argument. It maps a provider name to
// the provider set that name selects and owns the canonical invalid-provider
// error, so adding a provider — or fixing the error text — lands once instead
// of drifting between copies (finding dup-provider-dispatch-and-validation).
//
// The provider dispatcher (internal/mcp/query/discovery/providerdispatch) and
// raw-file selection (internal/provider/rawfiles) both delegate here; only the
// per-provider body work (how each provider's result is shaped) stays local to
// its tool.
package selection

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/yaleh/meta-cc/internal/config"
	"github.com/yaleh/meta-cc/internal/conversation"
)

// AllName is the pseudo-provider that selects every registered provider.
const AllName = "all"

// providers is the canonical provider set, in declaration order. It is the
// single source of truth for which providers exist: adding one here teaches
// every call site at once, and the canonical error text is derived from it.
var providers = []conversation.ProviderID{
	conversation.ProviderClaude,
	conversation.ProviderCodex,
	conversation.ProviderAgy,
	conversation.ProviderCodebuddy,
}

// Names returns the canonical provider names ("claude", "codex", "agy",
// "codebuddy") in declaration order.
func Names() []string {
	names := make([]string, len(providers))
	for i, p := range providers {
		names[i] = string(p)
	}
	return names
}

// Normalize applies the DIR-073 omitted-provider rule: an empty name resolves
// to the process host default (config.OmittedProviderDefault — claude for a
// Claude Code launched server, codex for a Codex launched one), an explicit
// name passes through unchanged.
func Normalize(name string) string {
	if name == "" {
		return config.OmittedProviderDefault()
	}
	return name
}

// IsAll reports whether name (after applying the omitted-provider rule)
// selects every provider.
func IsAll(name string) bool {
	return Normalize(name) == AllName
}

// Resolve maps a provider name to the provider set it selects. An omitted or
// empty name resolves to the host default; "all" returns every provider in
// declaration order (as a fresh slice, so callers cannot mutate the canonical
// set); an unknown name returns the canonical invalid-provider error and a nil
// set rather than silently falling back to Claude.
func Resolve(name string) ([]conversation.ProviderID, error) {
	name = Normalize(name)
	if name == AllName {
		return append([]conversation.ProviderID(nil), providers...), nil
	}
	for _, p := range providers {
		if string(p) == name {
			return []conversation.ProviderID{p}, nil
		}
	}
	return nil, InvalidError(name)
}

// InvalidError is the canonical "invalid provider" error every surface returns
// for an unknown provider name. The accepted names are derived from providers,
// so the message cannot drift from the set that is actually accepted.
func InvalidError(name string) error {
	quoted := make([]string, len(providers))
	for i, p := range providers {
		quoted[i] = strconv.Quote(string(p))
	}
	return fmt.Errorf("invalid provider %q: must be %s, or %q", name, strings.Join(quoted, ", "), AllName)
}
