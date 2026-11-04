package dispatch

import (
	"github.com/yaleh/meta-cc/internal/config"
	paramspkg "github.com/yaleh/meta-cc/internal/params"
)

// ProviderParam resolves the `provider` tool argument (DIR-073): an explicit
// claude/codex/all passes through unchanged; an omitted or empty value
// resolves to the host that launched this MCP process via
// config.OmittedProviderDefault — the single source of truth shared with the
// pipeline, stage-1 discovery, raw-file selection, and analysis paths, so no
// handler hard-codes its own omitted-provider default.
func ProviderParam(args map[string]interface{}) string {
	if v, ok := args["provider"].(string); ok && v != "" {
		return v
	}
	return config.OmittedProviderDefault()
}

// The Get*Param coercion helpers are implemented once in internal/params, the
// leaf package that both this family and internal/mcp/response can import
// (response sits below dispatch in the dispatch -> pipeline -> response chain
// and could not otherwise share them). It lives outside internal/mcp so the
// domain layer (internal/analysis) can use it without depending on the MCP
// transport subtree. These wrappers preserve dispatch's long-standing exported
// API and its callers' unqualified references.

// GetStringParam extracts a string parameter from args map.
func GetStringParam(args map[string]interface{}, key, defaultVal string) string {
	return paramspkg.GetStringParam(args, key, defaultVal)
}

// GetBoolParam extracts a bool parameter from args map.
func GetBoolParam(args map[string]interface{}, key string, defaultVal bool) bool {
	return paramspkg.GetBoolParam(args, key, defaultVal)
}

// GetIntParam extracts an int parameter from args map.
func GetIntParam(args map[string]interface{}, key string, defaultVal int) int {
	return paramspkg.GetIntParam(args, key, defaultVal)
}

// GetFloatParam extracts a float64 parameter from args map.
func GetFloatParam(args map[string]interface{}, key string, defaultVal float64) float64 {
	return paramspkg.GetFloatParam(args, key, defaultVal)
}

// GetBoolPtrParam extracts an optional bool parameter, returning nil when
// the key is absent so callers can distinguish "not set" (no constraint)
// from "explicitly false" — GetBoolParam collapses both to its default.
func GetBoolPtrParam(args map[string]interface{}, key string) *bool {
	return paramspkg.GetBoolPtrParam(args, key)
}

// GetStringSliceParam extracts a []string parameter from args map (JSON
// arrays decode as []interface{}; non-string elements are skipped rather
// than erroring, matching this file's other Get*Param helpers' "best
// effort, defaultVal on shape mismatch" convention).
func GetStringSliceParam(args map[string]interface{}, key string) []string {
	return paramspkg.GetStringSliceParam(args, key)
}
