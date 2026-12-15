#!/usr/bin/env bash
# verify-release-install.sh - real install verification from PUBLISHED artifacts.
#
# "The release object exists" and "the build exited 0" do not answer "a user who
# follows the install docs gets a working version". This script answers the
# second question: it downloads the GitHub Release assets for <version>, verifies
# them against the release's own checksums.txt, installs them into a throwaway
# prefix / isolated HOME through the packaged installer, and then checks:
#
#   * the installed binary's MCP `initialize.serverInfo.version` == <version>;
#   * every shipped version surface in the package == <version> (a released
#     package must carry the BARE release identity, never the "-dev" carrier);
#   * the four host registration rows shipped in the package have the declared
#     shape and pin META_CC_HOST=<host> (claude, codex, agy, codebuddy);
#   * the released launcher those rows point at exists in the package;
#   * the released codebuddy row + launcher + binary list and read a session from
#     the committed fixture through `query_sessions {provider:"codebuddy"}`.
#
# The input is the release artifact, never a source checkout's bin/: the package
# tarball and bare binary are downloaded (or read from a staged release mirror)
# and their SHA256 must equal checksums.txt. Nothing under <repo>/bin or
# <repo>/plugin-src/bin is read.
#
# stdout ends with a machine-readable marker a release ledger can consume:
#   install-verify=success mode=install version=... platform=... ...
#   install-verify=failure            (also on --dry-run payload failures)
# Failures print CAUSE=install-verify-failed: ... on stderr and exit 1; "cannot
# evaluate" (no native host platform, unreachable release) prints
# CAUSE=install-verify-not-evaluable: ... and exits 3.
#
# Usage:
#   bash scripts/release/verify-release-install.sh <version> [options]
#
#   <version>                 vX.Y.Z or X.Y.Z
#   --dry-run                 payload self-check + install plan; no install
#   --release-dir <dir>       read assets from a staged release mirror instead of
#                             the network. <dir> may be the asset directory or
#                             contain a v<version>/ subdirectory.
#   --release-base <url>      release download base
#                             (default https://github.com/yaleh/meta-cc/releases/download)
#   --platform <os-arch>      artifact platform (default: this host)
#   --keep                    keep the temporary install prefix and print its path
#   -h, --help                show this help
#
# Exit codes: 0 pass, 1 failed reading, 2 usage, 3 not evaluable.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"

DEFAULT_RELEASE_BASE="https://github.com/yaleh/meta-cc/releases/download"
VERSION_PATTERN='^[0-9]+\.[0-9]+\.[0-9]+([-+][0-9A-Za-z.+-]+)?$'

usage() {
    sed -n '2,55p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
}

# The conclusion marker is printed on every path, including failures: a caller
# piping it into a release ledger must never get an empty value.
succeed() {
    echo "install-verify=success $*"
    exit 0
}

fail() {
    echo "install-verify=failure"
    echo "CAUSE=install-verify-failed: $*" >&2
    exit 1
}

not_evaluable() {
    echo "install-verify=failure"
    echo "CAUSE=install-verify-not-evaluable: $*" >&2
    exit 3
}

need_value() {
    [ "$#" -ge 2 ] || fail "$1 requires a value"
}

version=""
dry_run=0
release_dir=""
release_base="$DEFAULT_RELEASE_BASE"
platform=""
keep=0

while [ "$#" -gt 0 ]; do
    case "$1" in
        --dry-run) dry_run=1; shift ;;
        --release-dir) need_value "$@"; release_dir="$2"; shift 2 ;;
        --release-base) need_value "$@"; release_base="$2"; shift 2 ;;
        --platform) need_value "$@"; platform="$2"; shift 2 ;;
        --keep) keep=1; shift ;;
        -h|--help) usage; exit 0 ;;
        -*) usage >&2; fail "unknown flag: $1" ;;
        *)
            [ -z "$version" ] || fail "unexpected extra argument: $1"
            version="$1"; shift ;;
    esac
done

[ -n "$version" ] || { usage >&2; echo "CAUSE=usage: version is required" >&2; exit 2; }
version="${version#v}"
printf '%s' "$version" | grep -Eq "$VERSION_PATTERN" \
    || fail "version must look like X.Y.Z, got: $version"

command -v node >/dev/null 2>&1 || not_evaluable "node >= 18 is required (launcher + JSON checks)"
command -v tar >/dev/null 2>&1 || not_evaluable "tar is required"

native_platform() {
    local os arch
    case "$(uname -s)" in
        Linux) os=linux ;;
        Darwin) os=darwin ;;
        *) return 1 ;;
    esac
    case "$(uname -m)" in
        x86_64|amd64) arch=amd64 ;;
        aarch64|arm64) arch=arm64 ;;
        *) return 1 ;;
    esac
    printf '%s-%s' "$os" "$arch"
}

if [ -z "$platform" ]; then
    platform="$(native_platform)" || not_evaluable "unsupported host platform: $(uname -s)/$(uname -m)"
fi

# Resolve the asset directory: an explicit mirror (optionally version-scoped)
# or the release download base.
assets_dir=""
if [ -n "$release_dir" ]; then
    [ -d "$release_dir" ] || fail "release directory is not a directory: $release_dir"
    if [ -d "$release_dir/v$version" ]; then
        assets_dir="$release_dir/v$version"
    else
        assets_dir="$release_dir"
    fi
    source_label="release-dir:$assets_dir"
else
    source_label="release-base:$release_base/v$version"
fi

run_dir="$(mktemp -d "${TMPDIR:-/tmp}/meta-cc-verify-release.XXXXXX")" \
    || not_evaluable "cannot create a temporary directory"
downloads="$run_dir/downloads"
prefix="$run_dir/prefix"
iso_home="$run_dir/home"
unpack="$run_dir/unpack"
mkdir -p "$downloads" "$prefix" "$iso_home" "$unpack"

cleanup() {
    if [ "$keep" -eq 1 ]; then
        echo "kept temporary directory: $run_dir"
    else
        rm -rf "$run_dir"
    fi
}
trap cleanup EXIT INT TERM

sha256_of() {
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$1" | awk '{print $1}'
    else
        shasum -a 256 "$1" | awk '{print $1}'
    fi
}

# Return a local path for a release asset, downloading it on demand. A missing
# asset is a release failure, not "cannot evaluate": the release exists but is
# incomplete.
asset_path() { # $1=name
    local name="$1" dest="$downloads/$1"
    if [ -n "$assets_dir" ]; then
        [ -f "$assets_dir/$name" ] || fail "release artifact missing from ${source_label}: $name"
        printf '%s' "$assets_dir/$name"
        return 0
    fi
    [ -f "$dest" ] && { printf '%s' "$dest"; return 0; }
    command -v curl >/dev/null 2>&1 || not_evaluable "curl is required to download release artifacts"
    curl -fsSL --retry 3 --retry-delay 2 --connect-timeout 20 \
        "$release_base/v$version/$name" -o "$dest" 2>"$run_dir/curl.err" \
        || fail "cannot download $release_base/v$version/$name: $(tail -1 "$run_dir/curl.err" 2>/dev/null)"
    printf '%s' "$dest"
}

checksum_for() { # $1=name
    awk -v name="$1" '$2 == name || $2 == "*" name { print $1; exit }' "$checksums"
}

# The versioned artifacts a release's checksums.txt is expected to cover. The
# convenience copies carry no ${VERSION} and are created AFTER checksums.txt,
# so they are deliberately not required here. ${VERSION} expands to the TAG
# form (vX.Y.Z): that is what .github/workflows/release.yml actually names the
# assets (GITHUB_REF#refs/tags/).
expected_checksum_names() {
    node -e '
      const fs = require("node:fs");
      const [manifestPath, version] = process.argv.slice(1);
      let manifest;
      try { manifest = JSON.parse(fs.readFileSync(manifestPath, "utf8")); }
      catch { process.exit(0); }
      const names = new Set();
      for (const artifact of manifest.artifacts || []) {
        if (!String(artifact.pattern).includes("${VERSION}")) continue;
        const platforms = artifact.platformSet ? (manifest.platformSets[artifact.platformSet] || []) : [null];
        for (const p of platforms) {
          let name = String(artifact.pattern).replace(/\$\{VERSION\}/g, version);
          if (p) name = name.replace(/\$\{PLATFORM\}/g, p);
          names.add(name);
        }
      }
      process.stdout.write([...names].sort().join("\n") + (names.size ? "\n" : ""));
    ' "$REPO_ROOT/delivery-manifest.json" "v$version"
}

# Read the installed binary's MCP initialize response. This is the version the
# server actually self-reports, not a manifest claim.
probe_serverinfo_version() { # $1=binary $2=host-marker
    node -e '
      const { spawnSync } = require("node:child_process");
      const [binary, host] = process.argv.slice(1);
      const env = { ...process.env };
      if (host) env.META_CC_HOST = host;
      const request = JSON.stringify({
        jsonrpc: "2.0", id: 1, method: "initialize",
        params: { protocolVersion: "2024-11-05", capabilities: {}, clientInfo: { name: "verify-release-install", version: "1" } },
      }) + "\n";
      const result = spawnSync(binary, [], { input: request, encoding: "utf8", timeout: 30000, env });
      if (result.error) { process.stderr.write(`${result.error.message}\n`); process.exit(1); }
      const line = String(result.stdout || "").split("\n").find((l) => l.trim());
      if (!line) { process.stderr.write(`no stdout; stderr: ${String(result.stderr || "").slice(-400)}\n`); process.exit(1); }
      try {
        const response = JSON.parse(line);
        const got = response?.result?.serverInfo?.version;
        if (!got) throw new Error("initialize response has no serverInfo.version");
        process.stdout.write(String(got));
      } catch (error) {
        process.stderr.write(`${error.message}\n`);
        process.exit(1);
      }
    ' "$1" "${2:-}"
}

# Assert the package's version surfaces and the four host registration rows.
# Prints one line per host so the reading stays auditable.
check_package_contract() { # $1=package-root
    node -e '
      const fs = require("node:fs");
      const path = require("node:path");
      const [root, version] = process.argv.slice(1);
      const errors = [];
      const readJson = (rel) => {
        try { return JSON.parse(fs.readFileSync(path.join(root, rel), "utf8")); }
        catch (error) { errors.push(`${rel}: ${error.message}`); return null; }
      };
      const expectVersion = (rel, getter, required = true) => {
        if (!fs.existsSync(path.join(root, rel))) {
          if (required) errors.push(`missing version surface ${rel}`);
          return;
        }
        const data = readJson(rel);
        if (!data) return;
        const got = getter(data);
        if (got !== version) errors.push(`${rel} version ${JSON.stringify(got)} != ${version}`);
      };
      expectVersion(".claude-plugin/plugin.json", (d) => d.version);
      expectVersion(".claude-plugin/marketplace.json", (d) => d?.plugins?.[0]?.version, false);
      expectVersion(".codex-plugin/plugin.json", (d) => d.version);
      expectVersion(".antigravity-plugin/plugin.json", (d) => d.version);
      expectVersion(".codebuddy-plugin/plugin.json", (d) => d.version, false);
      expectVersion("plugin.json", (d) => d.version, false);
      expectVersion("dist-manifest.json", (d) => d.version, false);

      const launcher = path.join(root, "scripts", "launch-mcp.js");
      if (!fs.existsSync(launcher)) errors.push("missing scripts/launch-mcp.js (the host rows point at it)");
      const launcherArg = (row) => Array.isArray(row?.args) ? String(row.args[0] || "") : "";
      const pointsAtLauncher = (arg) => arg === "./scripts/launch-mcp.js" || arg === "${CLAUDE_PLUGIN_ROOT}/scripts/launch-mcp.js" || path.resolve(root, arg) === launcher;
      const pointsAtShippedBinary = (command) => {
        const value = String(command || "");
        return value.startsWith("./") && fs.existsSync(path.join(root, value));
      };

      const row = (rel, extract) => {
        const data = readJson(rel);
        if (!data) return null;
        const value = extract(data);
        if (!value) errors.push(`${rel}: no meta-cc row`);
        return value;
      };
      const expectRow = (host, rel, extract, extra = () => {}) => {
        const value = row(rel, extract);
        if (!value) return;
        if (value.type !== undefined && value.type !== "stdio") errors.push(`${rel}: type ${JSON.stringify(value.type)} != "stdio"`);
        const hostEnv = value.env?.META_CC_HOST;
        if (hostEnv !== host) errors.push(`${rel}: env.META_CC_HOST ${JSON.stringify(hostEnv)} != ${host}`);
        const arg = launcherArg(value);
        if (!pointsAtLauncher(arg) && !pointsAtShippedBinary(value.command)) {
          errors.push(`${rel}: neither args[0] ${JSON.stringify(arg)} nor command ${JSON.stringify(value.command)} resolves to a shipped launcher/binary`);
        }
        extra(value);
        if (!errors.some((e) => e.startsWith(rel))) console.log(`host=${host} row=ok META_CC_HOST=${host}`);
      };

      expectRow("claude", ".mcp.json", (d) => d["meta-cc"], (value) => {
        if (value.command !== "node") errors.push(`.mcp.json: command ${JSON.stringify(value.command)} != "node"`);
      });
      expectRow("codex", ".codex-mcp.json", (d) => d?.mcpServers?.["meta-cc"], (value) => {
        const command = String(value.command || "");
        const resolved = command.startsWith("./") ? path.join(root, command) : command;
        if (command.startsWith("./") && !fs.existsSync(resolved)) errors.push(`.codex-mcp.json: command ${command} is not shipped`);
      });
      expectRow("agy", "mcp_config.json", (d) => d?.mcpServers?.["meta-cc"], (value) => {
        if (value.command !== "node") errors.push(`mcp_config.json: command ${JSON.stringify(value.command)} != "node"`);
      });
      expectRow("codebuddy", ".codebuddy-mcp.json", (d) => d?.mcpServers?.["meta-cc"], (value) => {
        if (value.type !== "stdio") errors.push(".codebuddy-mcp.json: type must be \"stdio\"");
        if (value.command !== "node") errors.push(`.codebuddy-mcp.json: command ${JSON.stringify(value.command)} != "node"`);
      });

      if (errors.length) {
        for (const error of errors) process.stderr.write(`package-contract: ${error}\n`);
        process.exit(1);
      }
    ' "$1" "$version"
}

# ---------------------------------------------------------------------------
# Payload self-check (both modes): checksums.txt is the release's own manifest
# of what it shipped; every versioned artifact must appear with a digest.
# ---------------------------------------------------------------------------
checksums_path="$(asset_path checksums.txt)" || exit 1
checksums="$checksums_path"
[ -s "$checksums" ] || fail "checksums.txt is empty"

expected_names="$(expected_checksum_names)"
if [ -n "$expected_names" ]; then
    missing=""
    while IFS= read -r name; do
        [ -n "$name" ] || continue
        [ -n "$(checksum_for "$name")" ] || missing="$missing $name"
    done <<< "$expected_names"
    [ -z "$missing" ] || fail "checksums.txt does not cover:${missing}"
fi

plugin_asset="meta-cc-plugin-v$version-$platform.tar.gz"
binary_asset="meta-cc-mcp-v$version-$platform"
if [ "$platform" = "windows-amd64" ]; then
    binary_asset="$binary_asset.exe"
fi
plugin_digest="$(checksum_for "$plugin_asset")"
binary_digest="$(checksum_for "$binary_asset")"
[ -n "$plugin_digest" ] || fail "checksums.txt has no entry for $plugin_asset"
[ -n "$binary_digest" ] || fail "checksums.txt has no entry for $binary_asset"

if [ "$dry_run" -eq 1 ]; then
    # With a staging mirror, also prove the bytes match the checksums; a remote
    # dry run stays a name/coverage check so it never downloads the payload.
    if [ -n "$assets_dir" ]; then
        plugin_path="$(asset_path "$plugin_asset")" || exit 1
        binary_path="$(asset_path "$binary_asset")" || exit 1
        [ "$(sha256_of "$plugin_path")" = "$plugin_digest" ] \
            || fail "checksum mismatch for $plugin_asset"
        [ "$(sha256_of "$binary_path")" = "$binary_digest" ] \
            || fail "checksum mismatch for $binary_asset"
    fi
    echo "install plan for $version ($platform):"
    echo "  source:   $source_label"
    echo "  package:  $plugin_asset (sha256 $plugin_digest)"
    echo "  binary:   $binary_asset (sha256 $binary_digest)"
    echo "  install:  package install.sh into a throwaway prefix + isolated HOME"
    echo "  assert:   serverInfo.version, four host rows, META_CC_HOST, codebuddy fixture read"
    succeed "mode=dry-run version=$version platform=$platform artifacts=$(printf '%s\n' "$expected_names" | grep -c .)"
fi

# A real install executes the released binary, so only the host's own platform
# can be judged here. Cross-platform payloads are a --dry-run reading.
[ "$platform" = "$(native_platform)" ] \
    || not_evaluable "real install verification needs the host platform ($(native_platform)), not $platform"

# ---------------------------------------------------------------------------
# Download + verify the released bytes.
# ---------------------------------------------------------------------------
plugin_path="$(asset_path "$plugin_asset")" || exit 1
binary_path="$(asset_path "$binary_asset")" || exit 1
plugin_sha="$(sha256_of "$plugin_path")"
binary_sha="$(sha256_of "$binary_path")"
[ "$plugin_sha" = "$plugin_digest" ] || fail "checksum mismatch for $plugin_asset (expected $plugin_digest, got $plugin_sha)"
[ "$binary_sha" = "$binary_digest" ] || fail "checksum mismatch for $binary_asset (expected $binary_digest, got $binary_sha)"

tar -xzf "$plugin_path" -C "$unpack" 2>"$run_dir/tar.err" \
    || fail "cannot unpack $plugin_asset: $(tail -1 "$run_dir/tar.err" 2>/dev/null)"
pkg_root="$(find "$unpack" -mindepth 1 -maxdepth 1 -type d -print -quit)"
[ -n "$pkg_root" ] || fail "$plugin_asset has no top-level directory"

# The package and the bare binary are two faces of the same release; a package
# built from different bytes than the checksummed bare binary is a release bug.
pkg_binary="$pkg_root/bin/meta-cc-mcp"
[ -f "$pkg_binary" ] || fail "$plugin_asset does not ship bin/meta-cc-mcp"
[ "$(sha256_of "$pkg_binary")" = "$binary_sha" ] \
    || fail "$plugin_asset's bin/meta-cc-mcp differs from $binary_asset"

# ---------------------------------------------------------------------------
# Install through the package's own installers (the documented path), into a
# throwaway prefix and an isolated HOME.
# ---------------------------------------------------------------------------
install_log="$run_dir/install.log"
( cd "$pkg_root" && \
  HOME="$iso_home" INSTALL_DIR="$prefix/bin" CLAUDE_DIR="$prefix/claude" \
  CODEX_HOME="$prefix/codex" PLUGIN_DATA_DIR="$prefix/share/meta-cc" \
  bash ./install.sh ) >"$install_log" 2>&1 \
    || { tail -30 "$install_log" >&2; fail "release package install.sh failed"; }
installed_binary="$prefix/bin/meta-cc-mcp"
[ -x "$installed_binary" ] || fail "install.sh did not install an executable $installed_binary"
[ "$(sha256_of "$installed_binary")" = "$binary_sha" ] \
    || fail "installed binary is not the checksummed release asset"

mcp_install_log="$run_dir/install-mcp.log"
( cd "$pkg_root" && HOME="$iso_home" INSTALL_DIR="$prefix/mcp-bin" \
  bash ./install-mcp.sh "$binary_path" ) >"$mcp_install_log" 2>&1 \
    || { tail -30 "$mcp_install_log" >&2; fail "release package install-mcp.sh failed"; }
[ "$(sha256_of "$prefix/mcp-bin/meta-cc-mcp")" = "$binary_sha" ] \
    || fail "bare-binary install (PATH channel) is not the checksummed release asset"

# ---------------------------------------------------------------------------
# Version + four-host registration contract, read from the released package.
# ---------------------------------------------------------------------------
reported="$(probe_serverinfo_version "$installed_binary" claude)" \
    || fail "installed binary did not answer initialize"
[ "$reported" = "$version" ] \
    || fail "installed binary self-reports version $reported, expected $version"

contract_out="$run_dir/package-contract.log"
if ! check_package_contract "$pkg_root" >"$contract_out" 2>&1; then
    cat "$contract_out" >&2
    fail "released package does not carry the four-host registration contract"
fi
cat "$contract_out"

# ---------------------------------------------------------------------------
# Functional probe: the released codebuddy row + launcher + binary must list and
# read a session from the committed fixture.
# ---------------------------------------------------------------------------
e2e="$REPO_ROOT/tests/integration/codebuddy-e2e.sh"
[ -f "$e2e" ] || not_evaluable "tests/integration/codebuddy-e2e.sh is missing"
probe_log="$run_dir/codebuddy-probe.log"
env -u META_CC_MCP_BINARY -u META_CC_CODEBUDDY_ROOT \
    bash "$e2e" --release-package "$pkg_root" --expect-version "$version" \
    >"$probe_log" 2>&1
probe_rc=$?
if [ "$probe_rc" -ne 0 ]; then
    tail -40 "$probe_log" >&2
    [ "$probe_rc" -eq 6 ] && not_evaluable "codebuddy probe prerequisites are missing"
    fail "released package failed the codebuddy install probe (exit $probe_rc)"
fi
grep -q '^PASS: codebuddy released-package e2e$' "$probe_log" \
    || fail "codebuddy probe did not print its pass marker"
grep -E '^(OK: (using|released|omitted|provider|read|linked|token|working|isolated))' "$probe_log" | tail -8 || true

succeed "mode=install version=$version platform=$platform binary-sha256=$binary_sha hosts=claude,codex,agy,codebuddy codebuddy-probe=pass source=release-artifact"
