package techdebt

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// writeFile is a test helper that writes content to a file path, failing the test on error.
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	err := os.WriteFile(path, []byte(content), 0644)
	require.NoError(t, err)
}
