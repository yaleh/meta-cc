package testutil

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// FixtureDir returns the fixtures directory path
func FixtureDir() string {
	// Try to find the fixtures directory by checking multiple potential locations
	candidates := []string{
		"../../tests/fixtures", // From internal/ packages
		"../tests/fixtures",    // From cmd/ package
		"tests/fixtures",       // From root
	}

	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}

	// Default to relative path from internal/
	return "../../tests/fixtures"
}

// LoadFixture loads test fixture file content
func LoadFixture(t *testing.T, filename string) []byte {
	t.Helper()

	path := filepath.Join(FixtureDir(), filename)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("Failed to load fixture %s: %v", filename, err)
	}

	return data
}

// ReadNonEmptyFixture returns the contents of one committed fixture file,
// failing the test when the file cannot be read or is blank. dir is supplied by
// the caller so each test package keeps its own path anchoring; this is the
// single reader shared by fixture-driven packages.
func ReadNonEmptyFixture(t testing.TB, dir, name string) string {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	if strings.TrimSpace(string(raw)) == "" {
		t.Fatalf("fixture %s is empty", name)
	}
	return string(raw)
}

// TempSessionFile creates a temporary session file for testing
func TempSessionFile(t *testing.T, content string) string {
	t.Helper()

	tmpFile, err := os.CreateTemp("", "session-*.jsonl")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatalf("Failed to write temp file: %v", err)
	}

	tmpFile.Close()
	t.Cleanup(func() { os.Remove(tmpFile.Name()) })

	return tmpFile.Name()
}
