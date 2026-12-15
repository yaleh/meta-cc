// DEPLOY-003: the dev/release channel switch is the only surface that can
// leave agy/CodeBuddy with two enabled meta-cc rows, and it is shell-only.
// This test rides `go test ./...` (the suite quay's fan-in runs) so the
// single-row invariant and the four-host --status readings cannot regress
// silently just because bats is not installed on the developer host.
package tests

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMetaCCMCPSyncAcceptance(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok, "runtime.Caller could not resolve this test's source path")
	root := filepath.Dir(filepath.Dir(file))

	for _, tool := range []string{"bash", "node", "python3"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is required by the channel-switch acceptance script", tool)
		}
	}

	script := filepath.Join(root, "tests", "scripts", "meta-cc-mcp-sync.test.sh")
	cmd := exec.Command("bash", script)
	cmd.Dir = root
	var out, errOut strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err := cmd.Run()
	require.NoError(t, err,
		"meta-cc-mcp-sync acceptance failed:\n%s\n%s", out.String(), errOut.String())
	require.Contains(t, out.String(), "fail 0",
		"the acceptance script did not report a clean summary:\n%s", out.String())
}
