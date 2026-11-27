// Package providerdispatch owns the single provider-selection dispatcher and
// the single all-provider fan-out shared by the discovery tools that answer
// per-provider: get_session_directory (discovery) and get_session_metadata
// (discovery/metadata).
//
// Before this package each tool carried its own copy of the same provider
// switch and the same all-provider fan-out loop, so every provider-dispatch
// change — a new provider, a changed warning shape, a fixed error message — had
// to land twice and could silently drift (finding
// arch-dup-discovery-provider-dispatch). The shared code lives here, below both
// callers, so discovery -> metadata stays acyclic.
//
// The provider *name set* and the canonical invalid-provider error are owned by
// internal/provider/selection, the same resolver the raw-file selection surface
// uses, so the dispatcher never re-implements the claude/codex/all switch
// (finding dup-provider-dispatch-and-validation).
package providerdispatch

import (
	"context"
	"fmt"
	"strings"

	"github.com/yaleh/meta-cc/internal/provider/selection"
)

// Builder produces one provider's shaped result. The context is the caller's
// request context; a builder that needs no I/O may ignore it.
type Builder func(ctx context.Context) (map[string]interface{}, error)

// Provider binds a provider name to the builder that shapes that provider's
// result. Declaration order is the fan-out order, and therefore the order
// warnings appear in.
type Provider struct {
	Name  string
	Build Builder
}

// Dispatch runs the builder selected by providerName. The special name "all"
// fans out to every declared provider through FanOut. An omitted/empty name
// resolves through the shared provider-selection rule, and an unknown name is
// rejected with the canonical message every surface uses.
func Dispatch(ctx context.Context, providerName, scope string, providers []Provider, extra map[string]interface{}) (map[string]interface{}, error) {
	providerName = selection.Normalize(providerName)
	if selection.IsAll(providerName) {
		return FanOut(ctx, scope, providers, extra)
	}
	for _, p := range providers {
		if p.Name == providerName {
			return p.Build(ctx)
		}
	}
	return nil, selection.InvalidError(providerName)
}

// FanOut runs every declared provider's builder, keeping the results that
// succeeded and recording the failures as warnings. It fails outright only when
// *no* provider produced data, so a provider that legitimately has no data for
// this scope never hides the others. extra (optional) is merged into the
// envelope for tool-specific fields such as get_session_metadata's timestamp.
func FanOut(ctx context.Context, scope string, providers []Provider, extra map[string]interface{}) (map[string]interface{}, error) {
	results := map[string]interface{}{}
	var warnings []string

	for _, p := range providers {
		result, err := p.Build(ctx)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %v", p.Name, err))
			continue
		}
		results[p.Name] = result
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no session data available for any provider: %s", strings.Join(warnings, "; "))
	}

	envelope := map[string]interface{}{
		"provider":  "all",
		"scope":     scope,
		"providers": results,
		// nil (not empty) when every provider succeeded: the pre-shared copies
		// serialized this as JSON null, and callers may depend on that shape.
		"warnings": warnings,
	}
	for key, value := range extra {
		envelope[key] = value
	}
	return envelope, nil
}
