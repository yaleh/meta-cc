// DEPLOY-008: docs/guides/dev-channel.md is the procedure half of the
// per-host devChannel declaration. Nothing else in the suite fails when a host
// is dropped from it or the rollback/authorization sections disappear, so this
// test pins the DoD's recorded set: four hosts, both verbs, dry-run, rollback,
// and the user-authorization warning.
package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDevChannelDocCoversEveryHostAndLifecycleStep(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok, "runtime.Caller could not resolve this test's source path")
	root := filepath.Dir(filepath.Dir(file))

	body, err := os.ReadFile(filepath.Join(root, "docs", "guides", "dev-channel.md"))
	require.NoError(t, err, "docs/guides/dev-channel.md must exist")
	doc := string(body)

	for _, want := range []string{
		"--host claude --dev",
		"--host claude --release",
		"--host codex --dev",
		"--host codex --release",
		"--host agy --dev",
		"--host agy --release",
		"--host codebuddy --dev",
		"--host codebuddy --release",
		"--status",
		"--dry-run",
		"--install-only",
		"explicitly authorized",
		"## Roll back",
		"## Exit codes",
	} {
		require.Contains(t, doc, want, "dev-channel.md must record %q", want)
	}

	// The declaration and the guide must name the same set: every host's
	// docs array carries the guide, so `provider_test`'s existence check also
	// guards the link.
	raw, err := os.ReadFile(filepath.Join(root, "plugin-src", "hosts.json"))
	require.NoError(t, err)
	var manifest struct {
		Hosts map[string]struct {
			Docs []string `json:"docs"`
		} `json:"hosts"`
	}
	require.NoError(t, json.Unmarshal(raw, &manifest))
	require.NotEmpty(t, manifest.Hosts)
	for host, entry := range manifest.Hosts {
		require.Contains(t, entry.Docs, "docs/guides/dev-channel.md",
			"hosts.json host %q must link docs/guides/dev-channel.md", host)
	}
}
