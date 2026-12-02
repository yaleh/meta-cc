package testutil

import (
	"encoding/json"
	"strings"
	"testing"
)

// AssertEstimatedJSONPathsExist verifies that every path advertised in the
// serialized output's estimated_fields actually resolves in that output
// (ADR-007). It is shared by every analyzer test package that guards the
// provenance contract, so a fix to the path walker lands in one place instead
// of silently drifting between copies.
func AssertEstimatedJSONPathsExist(t *testing.T, value interface{}) {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal serialized output: %v", err)
	}
	var root map[string]interface{}
	if err := json.Unmarshal(data, &root); err != nil {
		t.Fatalf("decode serialized output: %v", err)
	}
	fields, _ := root["estimated_fields"].([]interface{})
	for _, raw := range fields {
		path, ok := raw.(string)
		if !ok {
			t.Fatalf("estimated_fields contains non-string %T", raw)
		}
		if !SerializedPathExists(root, strings.Split(path, ".")) {
			t.Errorf("estimated_fields path %q does not exist in serialized output: %s", path, data)
		}
	}
}

// SerializedPathExists reports whether path resolves in a JSON-decoded value.
// A "*" segment matches every child of a map or slice and must match at least
// one child; an empty path resolves trivially.
func SerializedPathExists(value interface{}, path []string) bool {
	if len(path) == 0 {
		return true
	}
	switch current := value.(type) {
	case map[string]interface{}:
		if path[0] == "*" {
			if len(current) == 0 {
				return false
			}
			for _, child := range current {
				if !SerializedPathExists(child, path[1:]) {
					return false
				}
			}
			return true
		}
		child, ok := current[path[0]]
		return ok && SerializedPathExists(child, path[1:])
	case []interface{}:
		if len(current) == 0 {
			return false
		}
		if path[0] == "*" {
			path = path[1:]
		}
		for _, child := range current {
			if !SerializedPathExists(child, path) {
				return false
			}
		}
		return true
	}
	return false
}
