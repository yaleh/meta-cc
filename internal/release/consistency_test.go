// Package release contains offline consistency checks that treat
// internal/version/release.json as the single source of truth for the
// current meta-cc release version, internal/mcp/tools.GetToolDefinitions()
// as the single source of truth for the current MCP tool count, and the
// provider selection/host registries as the source of truth for which hosts
// (Claude Code, Codex, agy) are actually supported. The agy checks also bind
// its shipped plugin manifests and current-facing docs to that registry.
//
// These tests fail (with an actionable message) whenever a shipped manifest,
// server banner, or current-facing doc drifts from either source. They run
// as part of `go test ./...` — no network access is required, and no files
// are rewritten. Historical documents (docs/proposals, docs/plans,
// docs/phases, docs/archive, CHANGELOG.md, plans/, tasks/) intentionally
// describe past states and are NOT checked here.
package release

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/yaleh/meta-cc/internal/config"
	"github.com/yaleh/meta-cc/internal/mcp/tools"
	"github.com/yaleh/meta-cc/internal/provider/selection"
	"github.com/yaleh/meta-cc/internal/testutil"
	"github.com/yaleh/meta-cc/internal/version"
)

type marketplaceFile struct {
	Name    string `json:"name"`
	Plugins []struct {
		Name        string `json:"name"`
		Version     string `json:"version"`
		Description string `json:"description"`
	} `json:"plugins"`
}

type pluginFile struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
}

// The two plugin identities that coexist in this checkout (DEPLOY-002):
//
//   - the RELEASE channel: root .claude-plugin/marketplace.json (name
//     meta-cc-marketplace) + internal/version/release.json + the Codex/agy
//     manifests. Every release carrier is the bare X.Y.Z version — a "-dev"
//     suffix here is always an error.
//   - the DEV channel: plugin-src/.claude-plugin/{plugin,marketplace}.json
//     (name meta-cc-dev), consumed only by this repo's .claude/settings.json
//     as meta-cc@meta-cc-dev. Its version is derived: <release>-dev.
//
// Publishing (scripts/publish-plugin-dist.sh) and `make install-user` stamp
// the assembled copy back to the release identity, so the dev tree can never
// leak into a consumer install.
const (
	releaseChannelMarketplace = "meta-cc-marketplace"
	devChannelMarketplace     = "meta-cc-dev"
	devVersionSuffix          = "-dev"
)

// devChannelVersion derives the dev identity's version from the canonical
// release version: 3.10.0 -> 3.10.0-dev.
func devChannelVersion(release string) string { return release + devVersionSuffix }

// releaseVersionOK reports whether v is a valid release-channel carrier. A
// release surface must be exactly the canonical release version; the "-dev"
// suffix is specifically rejected so a dev marker can never reach consumers.
func releaseVersionOK(v, release string) bool {
	return !strings.HasSuffix(v, devVersionSuffix) && v == release
}

// devVersionOK reports whether v is exactly the derived dev version.
func devVersionOK(v, release string) bool {
	return v == devChannelVersion(release)
}

func readJSON(t *testing.T, path string, v interface{}) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("parsing %s as JSON: %v", path, err)
	}
}

// TestPluginManifestVersionsMatchReleaseVersion asserts the two coexisting
// channel identities (DEPLOY-002):
//
//   - every RELEASE carrier equals internal/version/release.json exactly and
//     never carries the "-dev" suffix;
//   - every DEV carrier equals <release>-dev, and the dev marketplace is named
//     meta-cc-dev with a plugin entry named meta-cc (so the committed
//     `meta-cc@meta-cc-dev` enablement resolves).
//
// The release channel is the consumer contract; the dev channel is this
// checkout's dogfood identity. They share no file, so neither can overwrite
// the other.
func TestPluginManifestVersionsMatchReleaseVersion(t *testing.T) {
	root := testutil.RepoRoot(t)
	release := version.Version

	var rootMarketplace marketplaceFile
	readJSON(t, filepath.Join(root, ".claude-plugin/marketplace.json"), &rootMarketplace)

	var srcMarketplace marketplaceFile
	readJSON(t, filepath.Join(root, "plugin-src/.claude-plugin/marketplace.json"), &srcMarketplace)

	var claudePlugin pluginFile
	readJSON(t, filepath.Join(root, "plugin-src/.claude-plugin/plugin.json"), &claudePlugin)

	var codexPlugin pluginFile
	readJSON(t, filepath.Join(root, "plugin-src/.codex-plugin/plugin.json"), &codexPlugin)

	var agyPlugin pluginFile
	readJSON(t, filepath.Join(root, "plugin-src/.antigravity-plugin/plugin.json"), &agyPlugin)

	if len(rootMarketplace.Plugins) == 0 || len(srcMarketplace.Plugins) == 0 {
		t.Fatal("marketplace manifest has no plugins[] entry")
	}

	// ── Release channel: bare version only ────────────────────────────────
	if rootMarketplace.Name != releaseChannelMarketplace {
		t.Errorf("root marketplace name = %q, want the release channel name %q (consumers install meta-cc@%s)",
			rootMarketplace.Name, releaseChannelMarketplace, releaseChannelMarketplace)
	}

	releaseSurfaces := []struct {
		surface string
		got     string
	}{
		{".claude-plugin/marketplace.json (plugins[0].version)", rootMarketplace.Plugins[0].Version},
		{"plugin-src/.codex-plugin/plugin.json (version)", codexPlugin.Version},
		{"plugin-src/.antigravity-plugin/plugin.json (version)", agyPlugin.Version},
	}
	if manifestPath := filepath.Join(root, "plugin-src/.codebuddy-plugin/plugin.json"); fileExists(manifestPath) {
		var codebuddyPlugin pluginFile
		readJSON(t, manifestPath, &codebuddyPlugin)
		releaseSurfaces = append(releaseSurfaces, struct {
			surface string
			got     string
		}{"plugin-src/.codebuddy-plugin/plugin.json (version)", codebuddyPlugin.Version})
	}
	for _, c := range releaseSurfaces {
		if !releaseVersionOK(c.got, release) {
			t.Errorf(
				"release-channel version drift: %s = %q, but the release version is %q and release surfaces must never carry the %q suffix.\n"+
					"Fix: run `./scripts/release/bump-plugin-version.sh --version %s --non-interactive` "+
					"(it writes bare versions to release carriers and %q to dev carriers).",
				c.surface, c.got, release, devVersionSuffix, release, devChannelVersion(release),
			)
		}
	}

	// ── Dev channel: derived <release>-dev, separate name ────────────────
	if srcMarketplace.Name != devChannelMarketplace {
		t.Errorf("plugin-src marketplace name = %q, want the dev channel name %q (the repo enables meta-cc@%s)",
			srcMarketplace.Name, devChannelMarketplace, devChannelMarketplace)
	}
	if srcMarketplace.Plugins[0].Name != "meta-cc" {
		t.Errorf("plugin-src marketplace plugin name = %q, want %q so the enabled id resolves", srcMarketplace.Plugins[0].Name, "meta-cc")
	}

	devSurfaces := []struct {
		surface string
		got     string
	}{
		{"plugin-src/.claude-plugin/plugin.json (version)", claudePlugin.Version},
		{"plugin-src/.claude-plugin/marketplace.json (plugins[0].version)", srcMarketplace.Plugins[0].Version},
	}
	for _, c := range devSurfaces {
		if !devVersionOK(c.got, release) {
			t.Errorf(
				"dev-channel version drift: %s = %q, but the derived dev version is %q (release %q + %q).\n"+
					"Fix: run `./scripts/release/bump-plugin-version.sh` or hand-edit the dev carrier to %q.",
				c.surface, c.got, devChannelVersion(release), release, devVersionSuffix, devChannelVersion(release),
			)
		}
	}
}

// TestVersionChannelPredicates pins both directions of the channel policy as
// negative controls, so "allow -dev" cannot silently weaken into "allow -dev
// on release surfaces".
func TestVersionChannelPredicates(t *testing.T) {
	const release = "3.10.0"
	cases := []struct {
		name        string
		version     string
		wantRelease bool
		wantDev     bool
	}{
		{"bare release is a release carrier only", release, true, false},
		{"derived dev is a dev carrier only", release + devVersionSuffix, false, true},
		{"release surface with -dev is rejected", "3.10.0-dev", false, true},
		{"bare version is not a dev carrier", "3.10.0", true, false},
		{"wrong base version is neither", "3.9.0-dev", false, false},
		{"double suffix is neither", "3.10.0-dev-dev", false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := releaseVersionOK(c.version, release); got != c.wantRelease {
				t.Errorf("releaseVersionOK(%q) = %v, want %v", c.version, got, c.wantRelease)
			}
			if got := devVersionOK(c.version, release); got != c.wantDev {
				t.Errorf("devVersionOK(%q) = %v, want %v", c.version, got, c.wantDev)
			}
		})
	}
}

// TestDevChannelWiringIsConsistent asserts the repo-side dev channel is
// enabled and resolvable, and that the consumer-facing docs keep describing
// only the release channel:
//
//   - .claude/settings.json enables meta-cc@meta-cc-dev (and not the release id);
//   - plugin-src/.claude-plugin/marketplace.json declares that marketplace and
//     plugin name;
//   - README/installation/integration never mention the dev channel.
func TestDevChannelWiringIsConsistent(t *testing.T) {
	root := testutil.RepoRoot(t)

	var settings struct {
		EnabledPlugins map[string]bool `json:"enabledPlugins"`
	}
	readJSON(t, filepath.Join(root, ".claude/settings.json"), &settings)
	if !settings.EnabledPlugins["meta-cc@meta-cc-dev"] {
		t.Error(".claude/settings.json does not enable meta-cc@meta-cc-dev; the dev workspace must dogfood the dev channel")
	}
	if settings.EnabledPlugins["meta-cc@meta-cc-marketplace"] {
		t.Error(".claude/settings.json enables the release channel meta-cc@meta-cc-marketplace; the dev workspace must use the dev channel instead")
	}

	var srcMarketplace marketplaceFile
	readJSON(t, filepath.Join(root, "plugin-src/.claude-plugin/marketplace.json"), &srcMarketplace)
	if srcMarketplace.Name != devChannelMarketplace {
		t.Fatalf("plugin-src marketplace name = %q, want %q so meta-cc@%s resolves", srcMarketplace.Name, devChannelMarketplace, devChannelMarketplace)
	}
	if len(srcMarketplace.Plugins) == 0 || srcMarketplace.Plugins[0].Name != "meta-cc" {
		t.Fatalf("plugin-src marketplace does not declare the %q plugin; meta-cc@%s cannot resolve", "meta-cc", devChannelMarketplace)
	}

	for _, rel := range []string{"README.md", "docs/guides/installation.md", "docs/guides/integration.md"} {
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatalf("reading %s: %v", rel, err)
		}
		for _, forbidden := range []string{devChannelMarketplace, "meta-cc@" + devChannelMarketplace} {
			if strings.Contains(string(data), forbidden) {
				t.Errorf("%s mentions %q; consumer-facing docs must describe only the release channel (%s)",
					rel, forbidden, releaseChannelMarketplace)
			}
		}
	}
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// docToolCountCheck names a CURRENT (non-historical) documentation or
// manifest file, plus the regexes that extract tool-count claims from it.
// Only files that make an active capability claim to users/agents today
// belong here. Historical proposals/plans are deliberately excluded per the
// task's design constraint against flagging historical documents.
type docToolCountCheck struct {
	relPath  string
	patterns []*regexp.Regexp
}

var currentToolCountDocs = []docToolCountCheck{
	{
		relPath: "README.md",
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`(\d+)\s+MCP [Tt]ools`),
			regexp.MustCompile(`\((\d+) tools\)`),
		},
	},
	{
		relPath: "CLAUDE.md",
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`\((\d+) tools\)`),
			regexp.MustCompile(`[Pp]rovides (\d+) tools`),
		},
	},
	{
		relPath: "docs/DOCUMENTATION_MAP.md",
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`\((\d+) tools\)`),
		},
	},
	{
		relPath: "docs/guides/integration.md",
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`exposes (\d+) tools`),
		},
	},
	{
		relPath: "docs/guides/mcp.md",
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`registers \*\*(\d+) tools\*\*`),
		},
	},
	{
		relPath: "docs/reference/features.md",
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`exposes (\d+) MCP tools`),
		},
	},
	{
		relPath: ".claude-plugin/marketplace.json",
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`(\d+) MCP tools`),
		},
	},
	{
		relPath: "plugin-src/.claude-plugin/marketplace.json",
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`(\d+) MCP tools`),
		},
	},
	{
		relPath: "plugin-src/.claude-plugin/plugin.json",
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`(\d+) MCP tools`),
		},
	},
}

// TestAdvertisedToolCountMatchesRegisteredTools asserts that every
// tool-count claim in current, user-facing documentation and manifests
// equals len(tools.GetToolDefinitions()) — the real, live tools/list count
// (AC: "The current advertised tool count equals the real tools/list
// count"). The count is never hardcoded here as an independent constant;
// it is always read from the actual tool registry.
func TestAdvertisedToolCountMatchesRegisteredTools(t *testing.T) {
	root := testutil.RepoRoot(t)
	actual := len(tools.GetToolDefinitions())
	if actual == 0 {
		t.Fatal("tools.GetToolDefinitions() returned 0 tools — registry looks broken")
	}

	totalMatches := 0
	for _, dc := range currentToolCountDocs {
		path := filepath.Join(root, dc.relPath)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading %s: %v", dc.relPath, err)
		}
		content := string(data)

		for _, re := range dc.patterns {
			matches := re.FindAllStringSubmatch(content, -1)
			for _, m := range matches {
				totalMatches++
				n, convErr := strconv.Atoi(m[1])
				if convErr != nil {
					t.Fatalf("%s: matched %q but could not parse a tool count from it: %v", dc.relPath, m[0], convErr)
				}
				if n != actual {
					t.Errorf(
						"tool-count drift: %s claims %d tools (matched %q), but "+
							"tools.GetToolDefinitions() currently registers %d tools.\n"+
							"Fix: update %s to say %d — or if you intentionally added/removed a "+
							"tool, update every surface listed in currentToolCountDocs "+
							"(internal/release/consistency_test.go) to %d.",
						dc.relPath, n, m[0], actual, dc.relPath, actual, actual,
					)
				}
			}
		}
	}

	if totalMatches == 0 {
		t.Fatal("no tool-count mentions matched any pattern in currentToolCountDocs — " +
			"the docs may have been reworded, or the regexes are stale. Update " +
			"internal/release/consistency_test.go so this check keeps covering real claims.")
	}
}

// liveToolNames returns the set of tool names registered by
// tools.GetToolDefinitions() — the live tools/list source of truth.
func liveToolNames(t *testing.T) map[string]bool {
	t.Helper()
	defs := tools.GetToolDefinitions()
	if len(defs) == 0 {
		t.Fatal("tools.GetToolDefinitions() returned 0 tools — registry looks broken")
	}
	names := make(map[string]bool, len(defs))
	for _, d := range defs {
		names[d.Name] = true
	}
	return names
}

// TestFeatureCatalogMatchesLiveToolRegistry asserts that the "## MCP Tools"
// section of docs/reference/features.md catalogs exactly the registered tool
// set: every tool bullet (`- `name`: ...`) names a live tool (no phantoms),
// every live tool appears (no omissions — e.g. query_sessions), and no tool
// is listed twice, so the per-category bullet lists partition the registry
// and their counts must sum to the live total (DIR-074). Parameter values
// inside descriptions are deliberately ignored — only line-leading tool
// bullets are matched.
func TestFeatureCatalogMatchesLiveToolRegistry(t *testing.T) {
	root := testutil.RepoRoot(t)
	live := liveToolNames(t)

	data, err := os.ReadFile(filepath.Join(root, "docs/reference/features.md"))
	if err != nil {
		t.Fatalf("reading docs/reference/features.md: %v", err)
	}
	section := regexp.MustCompile(`(?ms)^## MCP Tools\n(.*?)^## `).FindStringSubmatch(string(data))
	if section == nil {
		t.Fatal("docs/reference/features.md has no '## MCP Tools' section — " +
			"the feature catalog may have been reworded. Restore the section or " +
			"update internal/release/consistency_test.go to keep covering it.")
	}

	counts := make(map[string]int)
	for _, m := range regexp.MustCompile(`(?m)^- `+"`"+`([a-z][a-z0-9_]*)`+"`"+`:`).FindAllStringSubmatch(section[1], -1) {
		counts[m[1]]++
	}
	if len(counts) == 0 {
		t.Fatal("no '- `tool_name`:' bullets found in the '## MCP Tools' section of " +
			"docs/reference/features.md — the catalog may have been reworded.")
	}

	for name, n := range counts {
		if !live[name] {
			t.Errorf("feature-catalog drift: docs/reference/features.md lists %q, but "+
				"tools.GetToolDefinitions() does not register it. Remove the stale entry "+
				"or register the tool.", name)
		}
		if n > 1 {
			t.Errorf("feature-catalog drift: docs/reference/features.md lists %q %d times; "+
				"each tool must appear in exactly one category so the category counts "+
				"partition the registry and sum to %d.", name, n, len(live))
		}
	}
	for name := range live {
		if counts[name] == 0 {
			t.Errorf("feature-catalog drift: tools.GetToolDefinitions() registers %q, but "+
				"docs/reference/features.md does not catalog it. Add it to the category it "+
				"belongs to; the category lists must sum to the live tool count (%d).",
				name, len(live))
		}
	}
}

// TestReadmeCategoryBreakdownSumsToLiveCount asserts that every README
// category breakdown of the form "N session discovery + N consolidated query
// + N two-stage + N analysis + N cleanup" sums to the live registered tool
// count, so the overview arithmetic cannot silently drift (DIR-074).
func TestReadmeCategoryBreakdownSumsToLiveCount(t *testing.T) {
	root := testutil.RepoRoot(t)
	actual := len(tools.GetToolDefinitions())

	data, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatalf("reading README.md: %v", err)
	}
	re := regexp.MustCompile(`(\d+) session discovery \+ (\d+) consolidated query \+ (\d+) two-stage(?: \([^)]*\))? \+ (\d+) analysis \+ (\d+) cleanup`)
	matches := re.FindAllStringSubmatch(string(data), -1)
	if len(matches) == 0 {
		t.Fatal("README.md has no category breakdown of the form " +
			"'N session discovery + N consolidated query + N two-stage + N analysis + N cleanup'. " +
			"Restore the breakdown or update internal/release/consistency_test.go to keep covering it.")
	}
	for _, m := range matches {
		sum := 0
		for _, g := range m[1:] {
			n, convErr := strconv.Atoi(g)
			if convErr != nil {
				t.Fatalf("README.md: matched %q but could not parse %q as a count: %v", m[0], g, convErr)
			}
			sum += n
		}
		if sum != actual {
			t.Errorf("README category breakdown drift: %q sums to %d, but "+
				"tools.GetToolDefinitions() currently registers %d tools. Fix the counts "+
				"in README.md so the breakdown sums to %d.", m[0], sum, actual, actual)
		}
	}
}

// TestReadmeGoRequirementMatchesGoMod asserts that the Go prerequisite in
// README.md states the same major.minor toolchain as the go directive in
// go.mod, so the documented requirement cannot silently drift (DIR-074).
func TestReadmeGoRequirementMatchesGoMod(t *testing.T) {
	root := testutil.RepoRoot(t)

	gomod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatalf("reading go.mod: %v", err)
	}
	wantMatch := regexp.MustCompile(`(?m)^go (\d+\.\d+)`).FindStringSubmatch(string(gomod))
	if wantMatch == nil {
		t.Fatal("go.mod has no 'go X.Y' directive — cannot derive the required toolchain")
	}
	want := wantMatch[1]

	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatalf("reading README.md: %v", err)
	}
	matches := regexp.MustCompile(`Go (\d+\.\d+) or later`).FindAllStringSubmatch(string(readme), -1)
	if len(matches) == 0 {
		t.Fatal("README.md has no 'Go X.Y or later' prerequisite — the requirement " +
			"may have been reworded. Restore it or update internal/release/consistency_test.go.")
	}
	for _, m := range matches {
		if m[1] != want {
			t.Errorf("Go requirement drift: README.md says 'Go %s or later', but go.mod "+
				"requires Go %s. Update README.md prerequisites to match go.mod.", m[1], want)
		}
	}
}

// agyPluginManifest is the subset of plugin-src/.antigravity-plugin/plugin.json
// that the release checks bind to the canonical version and provider set.
type agyPluginManifest struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
}

// agyMCPRow is one entry of plugin-src/mcp_config.json, the file agy loads when
// the plugin scope is installed.
type agyMCPRow struct {
	Type    string            `json:"type"`
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
}

type agyMCPConfig struct {
	MCPServers map[string]agyMCPRow `json:"mcpServers"`
}

// TestAgyPluginConfigRegistersManagedHost asserts that the shipped agy plugin
// manifest and its MCP config agree with what the installer and the docs claim:
// the plugin is named meta-cc, it registers exactly one MCP server named
// meta-cc, that row runs `node` with a launcher path that resolves inside the
// plugin tree, and it pins META_CC_HOST=agy (the host-default source of truth).
func TestAgyPluginConfigRegistersManagedHost(t *testing.T) {
	root := testutil.RepoRoot(t)

	var manifest agyPluginManifest
	readJSON(t, filepath.Join(root, "plugin-src/.antigravity-plugin/plugin.json"), &manifest)
	if manifest.Name != "meta-cc" {
		t.Errorf("agy plugin manifest name = %q, want %q", manifest.Name, "meta-cc")
	}
	if strings.TrimSpace(manifest.Description) == "" {
		t.Error("agy plugin manifest has an empty description; agy uses it in `agy plugin list`")
	}

	var cfg agyMCPConfig
	readJSON(t, filepath.Join(root, "plugin-src/mcp_config.json"), &cfg)
	row, ok := cfg.MCPServers["meta-cc"]
	if !ok {
		t.Fatalf("plugin-src/mcp_config.json has no %q MCP row (rows: %v)", "meta-cc", mapKeys(cfg.MCPServers))
	}
	if row.Command != "node" {
		t.Errorf("agy MCP row command = %q, want %q", row.Command, "node")
	}
	if got := row.Env["META_CC_HOST"]; got != "agy" {
		t.Errorf("agy MCP row env META_CC_HOST = %q, want %q (the host default depends on it)", got, "agy")
	}
	if len(row.Args) == 0 {
		t.Fatal("agy MCP row has no args; expected the plugin-relative launcher path")
	}
	if row.Args[0] != "./scripts/launch-mcp.js" {
		t.Errorf("agy MCP row launcher = %q, want the plugin-relative %q", row.Args[0], "./scripts/launch-mcp.js")
	}
	launcher := filepath.Join(root, "plugin-src", filepath.FromSlash(strings.TrimPrefix(row.Args[0], "./")))
	if _, err := os.Stat(launcher); err != nil {
		t.Errorf("agy MCP row points at a missing launcher %s: %v", launcher, err)
	}
}

// TestAgySupportClaimsMatchProviderRegistry binds the current-facing agy docs
// to the code: agy must be a registered provider and a valid META_CC_HOST, and
// the docs must advertise that support without re-introducing the stale
// "not a session provider" claim. It also requires the data-privacy statement
// that the end-to-end support acceptance calls for.
func TestAgySupportClaimsMatchProviderRegistry(t *testing.T) {
	root := testutil.RepoRoot(t)

	if !containsString(selection.Names(), string(config.HostAgy)) {
		t.Fatalf("provider selection names = %v, want them to include agy", selection.Names())
	}
	if !config.IsValidHost(string(config.HostAgy)) {
		t.Fatalf("config.IsValidHost(%q) = false; META_CC_HOST=agy must be accepted", config.HostAgy)
	}

	readDoc := func(rel string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatalf("reading %s: %v", rel, err)
		}
		return string(data)
	}

	readme := readDoc("README.md")
	if !strings.Contains(strings.ToLower(readme), "antigravity") {
		t.Error("README.md no longer mentions Google Antigravity (agy); the host-support badge/list drifted from the provider registry")
	}

	integration := readDoc("docs/guides/integration.md")
	if strings.Contains(integration, "not yet a session provider") {
		t.Error("docs/guides/integration.md still says agy is \"not yet a session provider\"; update the claim to match the registered agy provider")
	}
	for _, want := range []string{`provider: "agy"`, "is a session provider"} {
		if !strings.Contains(integration, want) {
			t.Errorf("docs/guides/integration.md does not contain %q; the agy support claim drifted from the code", want)
		}
	}
	for _, want := range []string{"Data privacy requirements", "META_CC_AGY_ROOT"} {
		if !strings.Contains(integration, want) {
			t.Errorf("docs/guides/integration.md does not document %q", want)
		}
	}

	installation := readDoc("docs/guides/installation.md")
	for _, want := range []string{"META_CC_HOST=agy", "tests/integration/agy-e2e.sh", "## Data privacy"} {
		if !strings.Contains(installation, want) {
			t.Errorf("docs/guides/installation.md does not document %q", want)
		}
	}

	history := readDoc("docs/reference/agy-history-model.md")
	for _, want := range []string{"META_CC_AGY_ROOT", "search_schema_version", "PRAGMA user_version"} {
		if !strings.Contains(history, want) {
			t.Errorf("docs/reference/agy-history-model.md does not document %q", want)
		}
	}

	if _, err := os.Stat(filepath.Join(root, "tests/integration/agy-e2e.sh")); err != nil {
		t.Errorf("the acceptance script referenced by the docs is missing: tests/integration/agy-e2e.sh: %v", err)
	}
}

// TestCodebuddyMCPConfigRegistersManagedHost binds the packaged CodeBuddy
// registration (plugin-src/.codebuddy-mcp.json) to what the installer, the
// e2e script and the docs claim: a stdio server named meta-cc that runs node
// with the plugin-relative launcher and pins META_CC_HOST=codebuddy. Without
// the marker an omitted provider silently falls back to claude, and without
// the launcher the row points at a binary CodeBuddy cannot start.
func TestCodebuddyMCPConfigRegistersManagedHost(t *testing.T) {
	root := testutil.RepoRoot(t)

	var cfg agyMCPConfig
	readJSON(t, filepath.Join(root, "plugin-src/.codebuddy-mcp.json"), &cfg)
	row, ok := cfg.MCPServers["meta-cc"]
	if !ok {
		t.Fatalf("plugin-src/.codebuddy-mcp.json has no %q MCP row (rows: %v)", "meta-cc", mapKeys(cfg.MCPServers))
	}
	if row.Type != "stdio" {
		t.Errorf("CodeBuddy MCP row type = %q, want %q (CodeBuddy's documented registration form)", row.Type, "stdio")
	}
	if row.Command != "node" {
		t.Errorf("CodeBuddy MCP row command = %q, want %q", row.Command, "node")
	}
	if got := row.Env["META_CC_HOST"]; got != "codebuddy" {
		t.Errorf("CodeBuddy MCP row env META_CC_HOST = %q, want %q (the omitted-provider default depends on it)", got, "codebuddy")
	}
	if len(row.Args) == 0 {
		t.Fatal("CodeBuddy MCP row has no args; expected the plugin-relative launcher path")
	}
	if row.Args[0] != "./scripts/launch-mcp.js" {
		t.Errorf("CodeBuddy MCP row launcher = %q, want the plugin-relative %q", row.Args[0], "./scripts/launch-mcp.js")
	}
	launcher := filepath.Join(root, "plugin-src", filepath.FromSlash(strings.TrimPrefix(row.Args[0], "./")))
	if _, err := os.Stat(launcher); err != nil {
		t.Errorf("CodeBuddy MCP row points at a missing launcher %s: %v", launcher, err)
	}
}

// TestCodebuddySupportClaimsMatchProviderRegistry binds the current-facing
// CodeBuddy docs and acceptance entry points to the code: codebuddy must be a
// registered provider and a valid META_CC_HOST, the docs must advertise the
// provider (with its root override and privacy boundary), and the scripts the
// docs name must exist and be executable. A drift here would make AC-002
// point at a file that no longer runs.
func TestCodebuddySupportClaimsMatchProviderRegistry(t *testing.T) {
	root := testutil.RepoRoot(t)

	if !containsString(selection.Names(), string(config.HostCodebuddy)) {
		t.Fatalf("provider selection names = %v, want them to include codebuddy", selection.Names())
	}
	if !config.IsValidHost(string(config.HostCodebuddy)) {
		t.Fatalf("config.IsValidHost(%q) = false; META_CC_HOST=codebuddy must be accepted", config.HostCodebuddy)
	}

	readDoc := func(rel string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatalf("reading %s: %v", rel, err)
		}
		return string(data)
	}

	readme := readDoc("README.md")
	if !strings.Contains(readme, "CodeBuddy") {
		t.Error("README.md no longer mentions CodeBuddy; the host-support list drifted from the provider registry")
	}

	integration := readDoc("docs/guides/integration.md")
	for _, want := range []string{`provider: "codebuddy"`, "is a session provider", "CodeBuddy Integration Contract", "META_CC_CODEBUDDY_ROOT", "Data privacy requirements"} {
		if !strings.Contains(integration, want) {
			t.Errorf("docs/guides/integration.md does not document %q; the CodeBuddy support claim drifted from the code", want)
		}
	}

	installation := readDoc("docs/guides/installation.md")
	for _, want := range []string{"META_CC_HOST=codebuddy", "tests/integration/codebuddy-e2e.sh", "codebuddy-support-acceptance.sh", "## Data privacy"} {
		if !strings.Contains(installation, want) {
			t.Errorf("docs/guides/installation.md does not document %q", want)
		}
	}

	history := readDoc("docs/reference/codebuddy-history-model.md")
	for _, want := range []string{"META_CC_CODEBUDDY_ROOT", "No metadata database", "unknowns"} {
		if !strings.Contains(history, want) {
			t.Errorf("docs/reference/codebuddy-history-model.md does not document %q", want)
		}
	}

	for _, rel := range []string{
		"tests/integration/codebuddy-e2e.sh",
		"scripts/codebuddy-support-acceptance.sh",
		"scripts/install/install-codebuddy-mcp.sh",
		"scripts/install/uninstall-codebuddy-mcp.sh",
		"scripts/install/test-codebuddy-mcp.sh",
	} {
		info, err := os.Stat(filepath.Join(root, rel))
		if err != nil {
			t.Errorf("the CodeBuddy integration references a missing script %s: %v", rel, err)
			continue
		}
		if info.Mode()&0o111 == 0 {
			t.Errorf("%s is not executable; the acceptance chain invokes it directly", rel)
		}
	}
}

// TestCodebuddyVersionSurfaceIsCovered keeps the CodeBuddy version surface in
// the release tooling even though no CodeBuddy plugin manifest ships today
// (CodeBuddy has no published local-plugin contract). The agy manifest was
// missing from the bump script until v3.10.0, which made the release gate
// unpassable; this test fails if a CodeBuddy manifest appears without being
// bound to the canonical version, or if the release tooling forgets the
// surface.
func TestCodebuddyVersionSurfaceIsCovered(t *testing.T) {
	root := testutil.RepoRoot(t)
	want := version.Version

	manifestRel := "plugin-src/.codebuddy-plugin/plugin.json"
	manifestPath := filepath.Join(root, filepath.FromSlash(manifestRel))
	if _, err := os.Stat(manifestPath); err == nil {
		var manifest pluginFile
		readJSON(t, manifestPath, &manifest)
		if manifest.Version != want {
			t.Errorf(
				"version drift: %s = %q, but internal/version/release.json = %q.\n"+
					"Fix: teach scripts/release/bump-plugin-version.sh about this manifest and resync it.",
				manifestRel, manifest.Version, want,
			)
		}
	} else if !os.IsNotExist(err) {
		t.Fatalf("stat %s: %v", manifestRel, err)
	}

	bump, err := os.ReadFile(filepath.Join(root, "scripts/release/bump-plugin-version.sh"))
	if err != nil {
		t.Fatalf("reading bump-plugin-version.sh: %v", err)
	}
	if !strings.Contains(string(bump), ".codebuddy-plugin/plugin.json") {
		t.Error("scripts/release/bump-plugin-version.sh no longer covers plugin-src/.codebuddy-plugin/plugin.json; " +
			"if a CodeBuddy plugin manifest ships, a release would leave it at the old version")
	}

	pre, err := os.ReadFile(filepath.Join(root, "scripts/release/pre-release-check.sh"))
	if err != nil {
		t.Fatalf("reading pre-release-check.sh: %v", err)
	}
	if !strings.Contains(strings.ToLower(string(pre)), "codebuddy") {
		t.Error("scripts/release/pre-release-check.sh has no CodeBuddy integration check")
	}
}

func containsString(haystack []string, needle string) bool {
	for _, s := range haystack {
		if s == needle {
			return true
		}
	}
	return false
}

func mapKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
