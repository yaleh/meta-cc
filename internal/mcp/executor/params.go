package executor

import (
	"github.com/yaleh/meta-cc/internal/mcp/executor/dispatch"
)

// Parameter coercion lives in the dispatch package so the per-family
// subpackages can read tool arguments too. These wrappers keep the executor's
// long-standing exported helpers (and this package's callers/tests) intact.

// GetStringParam extracts a string parameter from args map.
func GetStringParam(args map[string]interface{}, key, defaultVal string) string {
	return dispatch.GetStringParam(args, key, defaultVal)
}

// GetBoolParam extracts a bool parameter from args map.
func GetBoolParam(args map[string]interface{}, key string, defaultVal bool) bool {
	return dispatch.GetBoolParam(args, key, defaultVal)
}

// GetIntParam extracts an int parameter from args map.
func GetIntParam(args map[string]interface{}, key string, defaultVal int) int {
	return dispatch.GetIntParam(args, key, defaultVal)
}

// GetFloatParam extracts a float64 parameter from args map.
func GetFloatParam(args map[string]interface{}, key string, defaultVal float64) float64 {
	return dispatch.GetFloatParam(args, key, defaultVal)
}

// GetBoolPtrParam extracts an optional bool parameter (nil when absent).
func GetBoolPtrParam(args map[string]interface{}, key string) *bool {
	return dispatch.GetBoolPtrParam(args, key)
}

// GetStringSliceParam extracts a []string parameter from args map.
func GetStringSliceParam(args map[string]interface{}, key string) []string {
	return dispatch.GetStringSliceParam(args, key)
}
