package techdebt

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// writeFile is a test helper that writes content to a file path, failing the test on error.
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	err := os.WriteFile(path, []byte(content), 0644)
	require.NoError(t, err)
}

// itoa is a minimal decimal formatter used by the tech-debt fixture builders.
// The production package no longer carries one (the quality domain owns that
// helper), so the subpackage test keeps its own copy.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	buf := make([]byte, 0, 10)
	for n > 0 {
		buf = append([]byte{byte('0' + n%10)}, buf...)
		n /= 10
	}
	return string(buf)
}

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// assertEstimatedJSONPathsExist verifies that every path advertised in
// estimated_fields actually resolves in the serialized result (ADR-007).
func assertEstimatedJSONPathsExist(t *testing.T, value interface{}) {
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
		if !serializedPathExists(root, strings.Split(path, ".")) {
			t.Errorf("estimated_fields path %q does not exist in serialized output: %s", path, data)
		}
	}
}

func serializedPathExists(value interface{}, path []string) bool {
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
				if !serializedPathExists(child, path[1:]) {
					return false
				}
			}
			return true
		}
		child, ok := current[path[0]]
		return ok && serializedPathExists(child, path[1:])
	case []interface{}:
		if len(current) == 0 {
			return false
		}
		if path[0] == "*" {
			path = path[1:]
		}
		for _, child := range current {
			if !serializedPathExists(child, path) {
				return false
			}
		}
		return true
	}
	return false
}
