#!/usr/bin/env bash
#
# install-agy-mcp.test.sh - automated acceptance tests for the agy installer.
#
# Covers, against throwaway HOME/config trees:
#   * clean install, verify, repeat install (idempotent), upgrade, uninstall;
#   * unrelated servers / unknown top-level keys are preserved;
#   * a foreign same-named entry is refused without --force and backed up with it;
#   * malformed JSON is refused without being modified;
#   * the workspace (.agents/mcp_config.json) scope behaves the same way;
#   * the native plugin scope validates --strict and survives reinstall/uninstall;
#   * the agy manifest version stays in lockstep with the Claude manifest.
#
# The real agy CLI is used when present (it needs no login for mcp/plugin
# registry operations); tests that need it are skipped with a NOTE otherwise.
# The --live session test is opt-in via META_CC_AGY_LIVE_TEST=1 because it
# writes (and restores) the current user's real agy MCP config.
#
# Usage: bash tests/scripts/install-agy-mcp.test.sh
# Exit: 0 all executed tests passed, 1 one or more failed.

set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
INSTALL="$ROOT/scripts/install/install-agy-mcp.sh"
UNINSTALL="$ROOT/scripts/install/uninstall-agy-mcp.sh"
VERIFY="$ROOT/scripts/install/test-agy-mcp.sh"

TMP="$(mktemp -d "${TMPDIR:-/tmp}/meta-cc-agy-install-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

PASS=0
FAIL=0
SKIP=0

ok()   { PASS=$((PASS + 1)); echo "ok   - $1"; }
bad()  { FAIL=$((FAIL + 1)); echo "FAIL - $1"; [ -n "${2:-}" ] && echo "       $2"; }
skip() { SKIP=$((SKIP + 1)); echo "skip - $1"; }

# A standalone launcher tree that resolves its version from the agy manifest
# only (exercises the launcher's .antigravity-plugin fallback) and never
# downloads anything in --dry-run mode.
make_launcher_tree() {
    local dir="$1" version="$2"
    mkdir -p "$dir/scripts" "$dir/.antigravity-plugin"
    cp "$ROOT/plugin-src/scripts/launch-mcp.js" "$dir/scripts/launch-mcp.js"
    printf '{"name":"meta-cc-test","version":"%s"}\n' "$version" >"$dir/.antigravity-plugin/plugin.json"
}

LAUNCHER_A="$TMP/plugin-a/scripts/launch-mcp.js"
LAUNCHER_B="$TMP/plugin-b/scripts/launch-mcp.js"
make_launcher_tree "$TMP/plugin-a" "9.9.9"
make_launcher_tree "$TMP/plugin-b" "9.9.9"

json_get() {
    node -e '
      const fs = require("node:fs");
      let value;
      try { value = JSON.parse(fs.readFileSync(process.argv[1], "utf8")); } catch { process.exit(0); }
      for (const key of process.argv[2].split(".")) {
        if (value === undefined || value === null) break;
        value = value[key];
      }
      if (value === undefined) process.stdout.write("");
      else if (typeof value === "object") process.stdout.write(JSON.stringify(value));
      else process.stdout.write(String(value));
    ' "$1" "$2"
}

entry_is() { # config name expected-json description
    if node -e '
      const fs = require("node:fs");
      const canon = (v) => Array.isArray(v) ? v.map(canon)
        : v && typeof v === "object"
          ? Object.fromEntries(Object.keys(v).sort().map((k) => [k, canon(v[k])]))
          : v;
      let actual;
      try { actual = JSON.parse(fs.readFileSync(process.argv[1], "utf8")).mcpServers?.[process.argv[2]]; }
      catch { process.exit(1); }
      process.exit(JSON.stringify(canon(actual)) === JSON.stringify(canon(JSON.parse(process.argv[3]))) ? 0 : 1);
    ' "$1" "$2" "$3"; then
        ok "$4"
    else
        bad "$4" "got: $(json_get "$1" "mcpServers.$2")"
    fi
}

run_expect_rc() { # expected-rc description command...
    local want="$1" desc="$2"; shift 2
    "$@" >"$TMP/cmd.out" 2>&1
    local got=$?
    if [ "$got" -eq "$want" ]; then ok "$desc (exit $got)"; else bad "$desc" "want exit $want, got $got: $(tail -3 "$TMP/cmd.out")"; fi
}

# ---------------------------------------------------------------------------
# Repo hygiene: the agy manifest must track the canonical plugin version.
# The agy manifest is a RELEASE carrier (bare X.Y.Z); in a checkout the Claude
# manifest is the derived DEV carrier (X.Y.Z-dev, DEPLOY-002), so parity is
# asserted on the release number, not on the raw string.
# ---------------------------------------------------------------------------
claude_ver="$(json_get "$ROOT/plugin-src/.claude-plugin/plugin.json" version)"
claude_release_ver="${claude_ver%-dev}"
agy_ver="$(json_get "$ROOT/plugin-src/.antigravity-plugin/plugin.json" version)"
if [ -n "$agy_ver" ] && [ "$agy_ver" = "$claude_release_ver" ]; then
    ok "agy plugin manifest version matches the Claude release version ($agy_ver)"
else
    bad "agy plugin manifest version parity" "claude-release=$claude_release_ver agy=$agy_ver"
fi

# ---------------------------------------------------------------------------
# 1. Clean user-scope install, verification, idempotence, upgrade.
# ---------------------------------------------------------------------------
H1="$TMP/home1"; CFG1="$H1/.gemini/config/mcp_config.json"
mkdir -p "$H1"
run_expect_rc 0 "clean user install" env HOME="$H1" "$INSTALL" --launcher "$LAUNCHER_A"
entry_is "$CFG1" meta-cc "{\"args\":[\"$LAUNCHER_A\"],\"command\":\"node\",\"disabled\":false,\"env\":{\"META_CC_HOST\":\"agy\"}}" "installed entry shape"
[ -f "$CFG1" ] && ok "user config file created" || bad "user config file created"

run_expect_rc 0 "verify clean install" env HOME="$H1" "$VERIFY"
cp "$CFG1" "$TMP/cfg1.first"
run_expect_rc 0 "repeat install is a no-op" env HOME="$H1" "$INSTALL" --launcher "$LAUNCHER_A"
cmp -s "$TMP/cfg1.first" "$CFG1" && ok "repeat install left the file byte-identical" || bad "repeat install left the file byte-identical"

run_expect_rc 0 "upgrade (launcher path changed)" env HOME="$H1" "$INSTALL" --launcher "$LAUNCHER_B"
entry_is "$CFG1" meta-cc "{\"args\":[\"$LAUNCHER_B\"],\"command\":\"node\",\"disabled\":false,\"env\":{\"META_CC_HOST\":\"agy\"}}" "upgrade updated the launcher path"

run_expect_rc 0 "uninstall" env HOME="$H1" "$UNINSTALL"
[ "$(json_get "$CFG1" "mcpServers.meta-cc")" = "" ] && ok "uninstall removed the managed entry" || bad "uninstall removed the managed entry"
run_expect_rc 0 "second uninstall is a no-op" env HOME="$H1" "$UNINSTALL"
run_expect_rc 5 "verify after uninstall fails" env HOME="$H1" "$VERIFY"

# ---------------------------------------------------------------------------
# 2. Unrelated configuration is preserved through install/upgrade/uninstall.
# ---------------------------------------------------------------------------
H2="$TMP/home2"; CFG2="$H2/.gemini/config/mcp_config.json"
mkdir -p "$(dirname "$CFG2")"
cat >"$CFG2" <<'JSON'
{
  "mcpServers": {
    "unrelated": {"command": "npx", "args": ["-y", "foo"], "disabled": false}
  },
  "topLevelUnknown": {"keep": true}
}
JSON
UNRELATED_BEFORE="$(json_get "$CFG2" "mcpServers.unrelated")"
run_expect_rc 0 "install beside unrelated config" env HOME="$H2" "$INSTALL" --launcher "$LAUNCHER_A"
[ "$(json_get "$CFG2" "mcpServers.unrelated")" = "$UNRELATED_BEFORE" ] && ok "unrelated server preserved" || bad "unrelated server preserved"
[ "$(json_get "$CFG2" "topLevelUnknown.keep")" = "true" ] && ok "unknown top-level key preserved" || bad "unknown top-level key preserved"
if command -v agy >/dev/null 2>&1; then
    run_expect_rc 0 "agy registry lists the entry" env HOME="$H2" agy mcp list
    grep -q 'meta-cc' "$TMP/cmd.out" && ok "agy mcp list shows meta-cc" || bad "agy mcp list shows meta-cc" "$(cat "$TMP/cmd.out")"
else
    skip "agy mcp list registry check (agy CLI not on PATH)"
fi
run_expect_rc 0 "uninstall beside unrelated config" env HOME="$H2" "$UNINSTALL"
[ "$(json_get "$CFG2" "mcpServers.unrelated")" = "$UNRELATED_BEFORE" ] && ok "uninstall preserved the unrelated server" || bad "uninstall preserved the unrelated server"
[ "$(json_get "$CFG2" "topLevelUnknown.keep")" = "true" ] && ok "uninstall preserved the unknown top-level key" || bad "uninstall preserved the unknown top-level key"

# ---------------------------------------------------------------------------
# 3. Foreign entry protection + --force backup.
# ---------------------------------------------------------------------------
H3="$TMP/home3"; CFG3="$H3/.gemini/config/mcp_config.json"
mkdir -p "$(dirname "$CFG3")"
cat >"$CFG3" <<'JSON'
{"mcpServers": {"meta-cc": {"command": "python3", "args": ["foreign.py"]}}}
JSON
cp "$CFG3" "$TMP/cfg3.foreign"
run_expect_rc 3 "foreign entry is refused" env HOME="$H3" "$INSTALL" --launcher "$LAUNCHER_A"
cmp -s "$TMP/cfg3.foreign" "$CFG3" && ok "refused install did not modify the file" || bad "refused install did not modify the file"
run_expect_rc 3 "foreign entry is refused on uninstall" env HOME="$H3" "$UNINSTALL"
run_expect_rc 0 "--force replaces the foreign entry" env HOME="$H3" "$INSTALL" --launcher "$LAUNCHER_A" --force
ls "$CFG3".meta-cc-backup-* >/dev/null 2>&1 && ok "--force wrote a timestamped backup" || bad "--force wrote a timestamped backup"
entry_is "$CFG3" meta-cc "{\"args\":[\"$LAUNCHER_A\"],\"command\":\"node\",\"disabled\":false,\"env\":{\"META_CC_HOST\":\"agy\"}}" "forced entry is now managed"
run_expect_rc 0 "uninstall the forced entry" env HOME="$H3" "$UNINSTALL"

# ---------------------------------------------------------------------------
# 4. Malformed config is refused without modification.
# ---------------------------------------------------------------------------
H4="$TMP/home4"; CFG4="$H4/.gemini/config/mcp_config.json"
mkdir -p "$(dirname "$CFG4")"
printf '{ not json\n' >"$CFG4"
cp "$CFG4" "$TMP/cfg4.bad"
run_expect_rc 2 "invalid JSON is refused" env HOME="$H4" "$INSTALL" --launcher "$LAUNCHER_A"
cmp -s "$TMP/cfg4.bad" "$CFG4" && ok "invalid JSON file was not modified" || bad "invalid JSON file was not modified"

# ---------------------------------------------------------------------------
# 5. Workspace scope.
# ---------------------------------------------------------------------------
H5="$TMP/home5"; WS5="$TMP/ws5"; CFG5="$WS5/.agents/mcp_config.json"
mkdir -p "$H5" "$WS5"
run_expect_rc 0 "workspace install" env HOME="$H5" "$INSTALL" --scope workspace --workspace "$WS5" --launcher "$LAUNCHER_A"
[ -f "$CFG5" ] && ok "workspace config written to .agents/mcp_config.json" || bad "workspace config written to .agents/mcp_config.json"
entry_is "$CFG5" meta-cc "{\"args\":[\"$LAUNCHER_A\"],\"command\":\"node\",\"disabled\":false,\"env\":{\"META_CC_HOST\":\"agy\"}}" "workspace entry shape"
cp "$CFG5" "$TMP/cfg5.first"
run_expect_rc 0 "workspace repeat install" env HOME="$H5" "$INSTALL" --scope workspace --workspace "$WS5" --launcher "$LAUNCHER_A"
cmp -s "$TMP/cfg5.first" "$CFG5" && ok "workspace repeat install is byte-identical" || bad "workspace repeat install is byte-identical"
run_expect_rc 0 "workspace verify" env HOME="$H5" "$VERIFY" --scope workspace --workspace "$WS5"
run_expect_rc 0 "workspace uninstall" env HOME="$H5" "$UNINSTALL" --scope workspace --workspace "$WS5"
[ "$(json_get "$CFG5" "mcpServers.meta-cc")" = "" ] && ok "workspace uninstall removed the entry" || bad "workspace uninstall removed the entry"

# ---------------------------------------------------------------------------
# 6. Dry run never writes.
# ---------------------------------------------------------------------------
H6="$TMP/home6"; CFG6="$H6/.gemini/config/mcp_config.json"
mkdir -p "$H6"
run_expect_rc 0 "dry-run install" env HOME="$H6" "$INSTALL" --launcher "$LAUNCHER_A" --dry-run
[ ! -e "$CFG6" ] && ok "dry-run created no config file" || bad "dry-run created no config file"

# ---------------------------------------------------------------------------
# 7. Native plugin scope (needs the agy CLI; no login required).
# ---------------------------------------------------------------------------
if command -v agy >/dev/null 2>&1; then
    H7="$TMP/home7"; mkdir -p "$H7"
    run_expect_rc 0 "plugin install validates --strict and installs" env HOME="$H7" "$INSTALL" --scope plugin
    listed="$(env HOME="$H7" agy plugin list --json | node -e '
      let b = ""; process.stdin.on("data", (d) => { b += d; }); process.stdin.on("end", () => {
        try { const p = JSON.parse(b).find((x) => x.name === "meta-cc"); process.stdout.write(p && (p.mcpServers || []).includes("meta-cc") ? "yes" : "no"); } catch { process.stdout.write("no"); }
      });')"
    [ "$listed" = "yes" ] && ok "agy plugin list shows meta-cc + its MCP server" || bad "agy plugin list shows meta-cc + its MCP server"
    run_expect_rc 0 "plugin verify" env HOME="$H7" "$VERIFY" --scope plugin
    run_expect_rc 0 "plugin reinstall is idempotent" env HOME="$H7" "$INSTALL" --scope plugin
    run_expect_rc 0 "plugin uninstall" env HOME="$H7" "$UNINSTALL" --scope plugin
    run_expect_rc 0 "plugin uninstall is idempotent" env HOME="$H7" "$UNINSTALL" --scope plugin
else
    skip "native plugin tests (agy CLI not on PATH)"
fi

# ---------------------------------------------------------------------------
# 8. Opt-in live session (writes and restores the real user agy config).
# ---------------------------------------------------------------------------
if [ "${META_CC_AGY_LIVE_TEST:-0}" = "1" ]; then
    if command -v agy >/dev/null 2>&1; then
        run_expect_rc 0 "live agy session: spawn env + initialize/tools/list + read-only call" \
            env META_CC_MCP_BINARY="${META_CC_MCP_BINARY:-}" "$VERIFY" --live
    else
        skip "live agy session (agy CLI not on PATH)"
    fi
else
    skip "live agy session (set META_CC_AGY_LIVE_TEST=1 to run; it snapshots/restores the real config)"
fi

echo
echo "agy install tests: pass $PASS fail $FAIL skip $SKIP"
[ "$FAIL" -eq 0 ]
