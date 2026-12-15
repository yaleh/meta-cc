#!/usr/bin/env bash
#
# meta-cc-mcp-sync.test.sh - acceptance tests for the dev/release channel switch.
#
# Runs entirely against throwaway HOME/config trees and a throwaway checkout
# root, so no real host registration is read or written.  Covers:
#   * four-host --status readings (dev/release/ambiguous/none/not-evaluated);
#   * agy dev -> release -> dev: exactly one enabled meta-cc row at every step,
#     the dev row pins META_CC_MCP_BINARY at the HEAD build, the release row
#     points at the stable launcher, unrelated entries survive, and switching
#     is reversible;
#   * the same for CodeBuddy's single user-scope row;
#   * the single-row invariant is restored from a deliberately ambiguous state;
#   * a foreign meta-cc row is refused (exit 3) unless --force;
#   * claude/codex --dev/--release delegate to the documented make targets and
#     the codex release leg removes the project dev block (dry-run plan).
#
# Usage: bash tests/scripts/meta-cc-mcp-sync.test.sh
# Exit:  0 all executed assertions passed, 1 one or more failed.

set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
SYNC="$ROOT/scripts/install/meta-cc-mcp-sync.sh"
CODEX_CONFIGURE="$ROOT/scripts/install/configure-codex-dev.py"

TMP="$(mktemp -d "${TMPDIR:-/tmp}/meta-cc-mcp-sync-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

PASS=0
FAIL=0
SKIP=0

ok()   { PASS=$((PASS + 1)); echo "ok   - $1"; }
bad()  { FAIL=$((FAIL + 1)); echo "FAIL - $1"; [ -n "${2:-}" ] && echo "       $2"; }
skip() { SKIP=$((SKIP + 1)); echo "skip - $1"; }

for tool in node python3; do
    command -v "$tool" >/dev/null 2>&1 || { echo "meta-cc-mcp-sync tests: $tool is required" >&2; exit 1; }
done
python3 -c 'import tomllib' >/dev/null 2>&1 || { echo "meta-cc-mcp-sync tests: Python 3.11+ (tomllib) is required" >&2; exit 1; }

# ---------------------------------------------------------------------------
# Fixture: throwaway HOME + checkout root + stable install tree.
# ---------------------------------------------------------------------------
export HOME="$TMP/home"
mkdir -p "$HOME"

CHECKOUT="$TMP/checkout"
mkdir -p "$CHECKOUT/plugin-src/scripts" "$CHECKOUT/plugin-src/bin" "$CHECKOUT/plugin-src/.claude-plugin"
cp "$ROOT/plugin-src/scripts/launch-mcp.js" "$CHECKOUT/plugin-src/scripts/launch-mcp.js"
cp "$ROOT/plugin-src/.claude-plugin/plugin.json" "$CHECKOUT/plugin-src/.claude-plugin/plugin.json"
printf '#!/bin/sh\nexit 0\n' >"$CHECKOUT/plugin-src/bin/meta-cc-mcp"
chmod +x "$CHECKOUT/plugin-src/bin/meta-cc-mcp"
DEV_BINARY="$CHECKOUT/plugin-src/bin/meta-cc-mcp"
DEV_LAUNCHER="$CHECKOUT/plugin-src/scripts/launch-mcp.js"

RELEASE_ROOT="$HOME/.local/share/meta-cc"
mkdir -p "$RELEASE_ROOT/scripts" "$RELEASE_ROOT/bin" "$RELEASE_ROOT/.claude-plugin"
cp "$ROOT/plugin-src/scripts/launch-mcp.js" "$RELEASE_ROOT/scripts/launch-mcp.js"
cp "$ROOT/plugin-src/.claude-plugin/plugin.json" "$RELEASE_ROOT/.claude-plugin/plugin.json"
printf '#!/bin/sh\nexit 0\n' >"$RELEASE_ROOT/bin/meta-cc-mcp"
chmod +x "$RELEASE_ROOT/bin/meta-cc-mcp"
RELEASE_LAUNCHER="$RELEASE_ROOT/scripts/launch-mcp.js"

WORKSPACE="$TMP/workspace"
mkdir -p "$WORKSPACE/.agents"
AGY_USER="$HOME/.gemini/config/mcp_config.json"
AGY_WORKSPACE="$WORKSPACE/.agents/mcp_config.json"
CB_CONFIG="$HOME/.codebuddy/.mcp.json"

mkdir -p "$(dirname "$AGY_USER")" "$(dirname "$CB_CONFIG")"

write_json() { # path body
    mkdir -p "$(dirname "$1")"
    printf '%s\n' "$2" >"$1"
}

json_get() { # path dotted-key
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

canon() { # json-string
    node -e '
      const canon = (v) => Array.isArray(v) ? v.map(canon)
        : v && typeof v === "object"
          ? Object.fromEntries(Object.keys(v).sort().map((k) => [k, canon(v[k])]))
          : v;
      process.stdout.write(JSON.stringify(canon(JSON.parse(process.argv[1]))));
    ' "$1"
}

count_enabled_rows() { # host file...
    local host="$1"; shift
    node -e '
      const fs = require("node:fs");
      const host = process.argv[1];
      let count = 0;
      for (const file of process.argv.slice(2)) {
        let cfg;
        try { cfg = JSON.parse(fs.readFileSync(file, "utf8")); } catch { continue; }
        const servers = cfg && cfg.mcpServers;
        const entry = servers && servers["meta-cc"];
        if (!entry || entry.disabled === true) continue;
        if (Array.isArray(cfg.disabledMcpServers) && cfg.disabledMcpServers.includes("meta-cc")) continue;
        if (entry.command === "node" && Array.isArray(entry.args) && entry.args.length > 0 &&
            entry.env && entry.env.META_CC_HOST === host) count += 1;
      }
      process.stdout.write(String(count));
    ' "$host" "$@"
}

run_sync() { # args...
    "$SYNC" "$@" >"$TMP/sync.out" 2>"$TMP/sync.err"
    SYNC_RC=$?
    SYNC_OUT="$(cat "$TMP/sync.out")"
    SYNC_ERR="$(cat "$TMP/sync.err")"
}

expect_rc() { # expected description
    local want="$1" desc="$2"
    if [ "$SYNC_RC" -eq "$want" ]; then ok "$desc (exit $SYNC_RC)"
    else bad "$desc" "want exit $want, got $SYNC_RC; stderr: $(tail -3 "$TMP/sync.err")"; fi
}

expect_eq() { # expected actual description
    if [ "$1" = "$2" ]; then ok "$3"; else bad "$3" "want: $1
       got:  $2"; fi
}

expect_contains() { # needle description
    case "$SYNC_OUT" in
        *"$1"*) ok "$2" ;;
        *) bad "$2" "output does not contain: $1
       output: $SYNC_OUT" ;;
    esac
}

expect_err_contains() { # needle description
    case "$SYNC_ERR" in
        *"$1"*) ok "$2" ;;
        *) bad "$2" "stderr does not contain: $1
       stderr: $SYNC_ERR" ;;
    esac
}

sha_of() { # path
    node -e '
      const crypto = require("node:crypto");
      const fs = require("node:fs");
      process.stdout.write(crypto.createHash("sha256").update(fs.readFileSync(process.argv[1])).digest("hex"));
    ' "$1"
}

sha_or_absent() { # path
    if [ -f "$1" ]; then sha_of "$1"; else printf 'absent'; fi
}

expect_not_contains() { # needle description
    case "$SYNC_OUT" in
        *"$1"*) bad "$2" "output unexpectedly contains: $1" ;;
        *) ok "$2" ;;
    esac
}

status_of() { # host
    "$SYNC" --host "$1" --status --root "$CHECKOUT" --workspace "$WORKSPACE" 2>/dev/null | awk -v h="$1" '$1 == h { print $2 }'
}

# ---------------------------------------------------------------------------
# Seed unrelated configuration that must survive every switch verbatim.
# ---------------------------------------------------------------------------
UNRELATED_AGY='{"command":"node","args":["/opt/other.js"],"env":{"OTHER":"1"},"disabled":false}'
UNKNOWN_TOP='{"keep":true,"nested":{"x":1}}'
write_json "$AGY_USER" "{\"mcpServers\":{\"other\":$UNRELATED_AGY},\"unknownTopLevel\":$UNKNOWN_TOP}"
write_json "$AGY_WORKSPACE" "{\"mcpServers\":{\"other\":$UNRELATED_AGY},\"unknownTopLevel\":$UNKNOWN_TOP}"
WRITE_UNRELATED='{"type":"stdio","command":"node","args":["/opt/other.js"],"env":{"OTHER":"1"}}'
write_json "$CB_CONFIG" "{\"mcpServers\":{\"other\":$WRITE_UNRELATED},\"disabledMcpServers\":[\"other-off\"],\"unknownTopLevel\":$UNKNOWN_TOP}"

AGY_USER_OTHER_BEFORE="$(canon "$(json_get "$AGY_USER" mcpServers.other)")"
AGY_WS_OTHER_BEFORE="$(canon "$(json_get "$AGY_WORKSPACE" mcpServers.other)")"
CB_OTHER_BEFORE="$(canon "$(json_get "$CB_CONFIG" mcpServers.other)")"
CB_UNKNOWN_BEFORE="$(canon "$(json_get "$CB_CONFIG" unknownTopLevel)")"

# ===========================================================================
# 1. agy: none -> dev -> release -> dev, one row at every instant
# ===========================================================================
expect_eq "none" "$(status_of agy)" "agy starts with no meta-cc row"

run_sync --host agy --dev --root "$CHECKOUT" --workspace "$WORKSPACE" --no-build
expect_rc 0 "agy --dev"
expect_eq "$DEV_LAUNCHER" "$(json_get "$AGY_WORKSPACE" mcpServers.meta-cc.args.0)" "agy dev row uses the checkout launcher"
expect_eq "agy" "$(json_get "$AGY_WORKSPACE" mcpServers.meta-cc.env.META_CC_HOST)" "agy dev row pins META_CC_HOST=agy"
expect_eq "$DEV_BINARY" "$(json_get "$AGY_WORKSPACE" mcpServers.meta-cc.env.META_CC_MCP_BINARY)" "agy dev row runs the HEAD build via META_CC_MCP_BINARY"
expect_eq "" "$(json_get "$AGY_WORKSPACE" mcpServers.meta-cc.env.META_CC_STABLE_ROOT)" "agy dev row carries no stable-root pin"
expect_eq "" "$(json_get "$AGY_USER" mcpServers.meta-cc)" "agy --dev removed the user-scope row"
expect_eq "1" "$(count_enabled_rows agy "$AGY_USER" "$AGY_WORKSPACE")" "agy has exactly one enabled meta-cc row after --dev"
expect_eq "dev" "$(status_of agy)" "agy --status reads dev"
expect_eq "$AGY_USER_OTHER_BEFORE" "$(canon "$(json_get "$AGY_USER" mcpServers.other)")" "agy user unrelated server preserved"
expect_eq "$AGY_WS_OTHER_BEFORE" "$(canon "$(json_get "$AGY_WORKSPACE" mcpServers.other)")" "agy workspace unrelated server preserved"
expect_eq "$(canon "$UNKNOWN_TOP")" "$(canon "$(json_get "$AGY_USER" unknownTopLevel)")" "agy user unknown top-level key preserved"

run_sync --host agy --release --root "$CHECKOUT" --workspace "$WORKSPACE" --no-build
expect_rc 0 "agy --release"
expect_eq "$RELEASE_LAUNCHER" "$(json_get "$AGY_USER" mcpServers.meta-cc.args.0)" "agy release row uses the stable launcher"
expect_eq "" "$(json_get "$AGY_USER" mcpServers.meta-cc.env.META_CC_MCP_BINARY)" "agy release row carries no dev binary marker"
expect_eq "$RELEASE_ROOT" "$(json_get "$AGY_USER" mcpServers.meta-cc.env.META_CC_STABLE_ROOT)" "agy release row pins the stable root"
expect_eq "" "$(json_get "$AGY_WORKSPACE" mcpServers.meta-cc)" "agy --release removed the workspace row"
expect_eq "1" "$(count_enabled_rows agy "$AGY_USER" "$AGY_WORKSPACE")" "agy has exactly one enabled meta-cc row after --release"
expect_eq "release" "$(status_of agy)" "agy --status reads release"
expect_eq "$AGY_WS_OTHER_BEFORE" "$(canon "$(json_get "$AGY_WORKSPACE" mcpServers.other)")" "agy workspace unrelated server preserved across release"

run_sync --host agy --dev --root "$CHECKOUT" --workspace "$WORKSPACE" --no-build
expect_rc 0 "agy --dev again (switch is reversible)"
expect_eq "dev" "$(status_of agy)" "agy --status reads dev after the round trip"
expect_eq "1" "$(count_enabled_rows agy "$AGY_USER" "$AGY_WORKSPACE")" "agy still has exactly one enabled meta-cc row"

# Deliberately create the two-row state and prove --release collapses it.
run_sync --host agy --release --root "$CHECKOUT" --workspace "$WORKSPACE" --no-build
expect_rc 0 "agy --release before the ambiguous-state probe"
AGY_RELEASE_ROW="$(json_get "$AGY_USER" mcpServers.meta-cc)"
AGY_DEV_ROW="{\"args\":[\"$DEV_LAUNCHER\"],\"command\":\"node\",\"disabled\":false,\"env\":{\"META_CC_HOST\":\"agy\",\"META_CC_MCP_BINARY\":\"$DEV_BINARY\"}}"
write_json "$AGY_WORKSPACE" "{\"mcpServers\":{\"other\":$UNRELATED_AGY,\"meta-cc\":$AGY_DEV_ROW},\"unknownTopLevel\":$UNKNOWN_TOP}"
expect_eq "ambiguous" "$(status_of agy)" "agy --status reports ambiguous with two enabled rows"
run_sync --host agy --release --root "$CHECKOUT" --workspace "$WORKSPACE" --no-build
expect_rc 0 "agy --release from the ambiguous state"
expect_eq "1" "$(count_enabled_rows agy "$AGY_USER" "$AGY_WORKSPACE")" "agy --release restored the single-row invariant"

# A foreign meta-cc row is never silently removed.
write_json "$AGY_USER" "{\"mcpServers\":{\"other\":$UNRELATED_AGY,\"meta-cc\":{\"command\":\"other\",\"args\":[\"/x\"],\"env\":{\"META_CC_HOST\":\"agy\"}}}}"
run_sync --host agy --dev --root "$CHECKOUT" --workspace "$WORKSPACE" --no-build
expect_rc 3 "agy --dev refuses a foreign user-scope meta-cc row"
expect_eq "other" "$(json_get "$AGY_USER" mcpServers.meta-cc.command)" "foreign row left untouched"
run_sync --host agy --dev --root "$CHECKOUT" --workspace "$WORKSPACE" --no-build --force
expect_rc 0 "agy --dev --force replaces the foreign row"
expect_eq "node" "$(json_get "$AGY_WORKSPACE" mcpServers.meta-cc.command)" "forced dev row installed on the workspace surface"

# ===========================================================================
# 2. CodeBuddy: dev <-> release on the single user row
# ===========================================================================
run_sync --host codebuddy --dev --root "$CHECKOUT" --workspace "$WORKSPACE" --no-build
expect_rc 0 "codebuddy --dev"
expect_eq "$DEV_LAUNCHER" "$(json_get "$CB_CONFIG" mcpServers.meta-cc.args.0)" "codebuddy dev row uses the checkout launcher"
expect_eq "$DEV_BINARY" "$(json_get "$CB_CONFIG" mcpServers.meta-cc.env.META_CC_MCP_BINARY)" "codebuddy dev row runs the HEAD build via META_CC_MCP_BINARY"
expect_eq "codebuddy" "$(json_get "$CB_CONFIG" mcpServers.meta-cc.env.META_CC_HOST)" "codebuddy dev row pins META_CC_HOST=codebuddy"
expect_eq "1" "$(count_enabled_rows codebuddy "$CB_CONFIG")" "codebuddy has exactly one enabled meta-cc row"
expect_eq "dev" "$(status_of codebuddy)" "codebuddy --status reads dev"
expect_eq "$CB_OTHER_BEFORE" "$(canon "$(json_get "$CB_CONFIG" mcpServers.other)")" "codebuddy unrelated server preserved"
expect_eq "$CB_UNKNOWN_BEFORE" "$(canon "$(json_get "$CB_CONFIG" unknownTopLevel)")" "codebuddy unknown top-level key preserved"
expect_eq "[\"other-off\"]" "$(json_get "$CB_CONFIG" disabledMcpServers)" "codebuddy disabledMcpServers preserved"

run_sync --host codebuddy --release --root "$CHECKOUT" --workspace "$WORKSPACE" --no-build
expect_rc 0 "codebuddy --release"
expect_eq "$RELEASE_LAUNCHER" "$(json_get "$CB_CONFIG" mcpServers.meta-cc.args.0)" "codebuddy release row uses the stable launcher"
expect_eq "" "$(json_get "$CB_CONFIG" mcpServers.meta-cc.env.META_CC_MCP_BINARY)" "codebuddy release row carries no dev binary marker"
expect_eq "$RELEASE_ROOT" "$(json_get "$CB_CONFIG" mcpServers.meta-cc.env.META_CC_STABLE_ROOT)" "codebuddy release row pins the stable root"
expect_eq "1" "$(count_enabled_rows codebuddy "$CB_CONFIG")" "codebuddy still has exactly one enabled meta-cc row"
expect_eq "release" "$(status_of codebuddy)" "codebuddy --status reads release"
expect_eq "$CB_OTHER_BEFORE" "$(canon "$(json_get "$CB_CONFIG" mcpServers.other)")" "codebuddy unrelated server preserved across release"

# Switching that row back to dev drops the stable-root pin; META_CC_MCP_BINARY
# then wins, so a dev build never silently resolves a release binary.
run_sync --host codebuddy --dev --root "$CHECKOUT" --workspace "$WORKSPACE" --no-build
expect_rc 0 "codebuddy --dev after a release row"
expect_eq "" "$(json_get "$CB_CONFIG" mcpServers.meta-cc.env.META_CC_STABLE_ROOT)" "codebuddy dev row drops the stable-root pin"
expect_eq "dev" "$(status_of codebuddy)" "codebuddy --status reads dev after the reverse switch"
run_sync --host codebuddy --release --root "$CHECKOUT" --no-build
expect_rc 0 "codebuddy --release restored"

# ===========================================================================
# 3. claude / codex status readings (synthetic settings, no real install)
# ===========================================================================
CLAUDE_LOCAL="$CHECKOUT/.claude/settings.local.json"
CLAUDE_USER_FILE="$HOME/.claude/settings.json"
CODEX_PROJECT="$CHECKOUT/.codex/config.toml"
CODEX_USER_FILE="$HOME/.codex/config.toml"

expect_eq "none" "$(status_of claude)" "claude --status reads none before any registration"
write_json "$CLAUDE_LOCAL" '{"enabledPlugins":{"meta-cc@meta-cc-dev":true}}'
expect_eq "dev" "$(status_of claude)" "claude --status reads dev from project-local settings"
write_json "$CLAUDE_USER_FILE" '{"enabledPlugins":{"meta-cc@meta-cc-marketplace":true}}'
expect_eq "dev" "$(status_of claude)" "claude project-local dev takes precedence over the user release"
write_json "$CLAUDE_LOCAL" '{"enabledPlugins":{"meta-cc@meta-cc-dev":true,"meta-cc@meta-cc-marketplace":true}}'
expect_eq "ambiguous" "$(status_of claude)" "claude --status reads ambiguous when both ids are enabled in one file"
rm -f "$CLAUDE_LOCAL"
expect_eq "release" "$(status_of claude)" "claude --status reads release from the user settings"
printf '{not json\n' >"$CLAUDE_LOCAL"
expect_eq "not-evaluated" "$(status_of claude)" "claude --status reads not-evaluated on malformed settings"
rm -f "$CLAUDE_LOCAL" "$CLAUDE_USER_FILE"

expect_eq "none" "$(status_of codex)" "codex --status reads none before any registration"
python3 "$CODEX_CONFIGURE" --root "$CHECKOUT" >/dev/null 2>&1
expect_eq "dev" "$(status_of codex)" "codex --status reads dev from the project block"
write_json "$CODEX_USER_FILE" '[plugins."meta-cc@meta-cc-marketplace"]
enabled = true
'
expect_eq "dev" "$(status_of codex)" "codex project dev block takes precedence over the user release"
python3 "$CODEX_CONFIGURE" --root "$CHECKOUT" --remove >/dev/null 2>&1
expect_eq "release" "$(status_of codex)" "codex --status reads release after the dev block is removed"
rm -f "$CODEX_USER_FILE"

# ===========================================================================
# 4. claude/codex --dev/--release delegate to the documented mechanisms
# ===========================================================================
run_sync --host claude --dev --root "$CHECKOUT" --dry-run
expect_rc 0 "claude --dev --dry-run"
expect_contains "make -C $CHECKOUT install-local" "claude dev delegates to make install-local"

run_sync --host claude --release --root "$CHECKOUT" --dry-run
expect_rc 0 "claude --release --dry-run"
expect_contains "make -C $CHECKOUT uninstall-local" "claude release removes the local dev channel"
expect_contains "make -C $CHECKOUT install-user" "claude release installs the user-scope channel"

run_sync --host codex --dev --root "$CHECKOUT" --dry-run
expect_rc 0 "codex --dev --dry-run"
expect_contains "make -C $CHECKOUT dev-codex" "codex dev delegates to make dev-codex"

run_sync --host codex --release --root "$CHECKOUT" --dry-run
expect_rc 0 "codex --release --dry-run"
expect_contains "make -C $CHECKOUT install-user-codex" "codex release installs the user-scope plugin"
expect_contains "configure-codex-dev.py --remove" "codex release removes the project dev block"

# ===========================================================================
# 5. Four-host --status --json is machine-readable
# ===========================================================================
run_sync --host all --status --root "$CHECKOUT" --workspace "$WORKSPACE" --json
expect_rc 0 "all --status --json"
expect_contains '"claude"' "json status names claude"
expect_contains '"codex"' "json status names codex"
expect_contains '"agy"' "json status names agy"
expect_contains '"codebuddy"' "json status names codebuddy"

# A malformed agy config makes the reading honest instead of guessing.
printf '{broken\n' >"$AGY_USER"
run_sync --host agy --status --root "$CHECKOUT" --workspace "$WORKSPACE"
expect_rc 2 "agy --status exits 2 when the config cannot be read"
expect_contains "not-evaluated" "agy --status reports not-evaluated for an unreadable config"

# ===========================================================================
# 6. Stable install + verify (DEPLOY-004)
#
# The stable path is version-independent; --install-only writes the bytes and
# reads them back; --verify-install fails closed on missing/empty/tampered/
# unreadable copies; an upgrade replaces only the target content.
# ===========================================================================
write_json "$AGY_USER" "{\"mcpServers\":{\"other\":$UNRELATED_AGY},\"unknownTopLevel\":$UNKNOWN_TOP}"

STABLE_BIN="$RELEASE_ROOT/meta-cc-mcp"
STABLE_VERSION="$STABLE_BIN.version"
STABLE_SHA="$STABLE_BIN.sha256"
SOURCE_BIN="$CHECKOUT/plugin-src/bin/meta-cc-mcp"
MANIFEST_VERSION="$(json_get "$CHECKOUT/plugin-src/.claude-plugin/plugin.json" version)"

# --install-only with an explicit source + version (the release-asset case).
printf '#!/bin/sh\nprintf "v1\\n"\n' >"$SOURCE_BIN"
chmod +x "$SOURCE_BIN"
SRC_SHA="$(sha_of "$SOURCE_BIN")"
run_sync --install-only --root "$CHECKOUT" --binary "$SOURCE_BIN" --version 9.9.9
expect_rc 0 "--install-only"
expect_eq "$SRC_SHA" "$(sha_of "$STABLE_BIN")" "stable binary holds the source bytes at the version-independent path"
expect_eq "9.9.9" "$(tr -d '[:space:]' <"$STABLE_VERSION")" "--install-only wrote the version sidecar"
expect_eq "$SRC_SHA" "$(tr -d '[:space:]' <"$STABLE_SHA")" "--install-only wrote the digest sidecar"
expect_eq "$(sha_of "$DEV_LAUNCHER")" "$(sha_of "$RELEASE_ROOT/scripts/launch-mcp.js")" "--install-only installed the stable launcher"
expect_contains "readback OK" "--install-only reads the installed bytes/version back"
if [ -e "$RELEASE_ROOT/meta-cc-mcp-9.9.9" ] || [ -e "$RELEASE_ROOT/meta-cc-mcp-v9.9.9" ]; then
    bad "stable path is version-independent" "a versioned path was created beside $STABLE_BIN"
else
    ok "stable path is version-independent"
fi

# Version resolution defaults to the checkout manifest when --version is absent.
run_sync --install-only --root "$CHECKOUT"
expect_rc 0 "--install-only without --version"
expect_eq "$MANIFEST_VERSION" "$(tr -d '[:space:]' <"$STABLE_VERSION")" "--install-only resolves the version from the checkout manifest"

# A correct copy verifies (source defaults to <root>/plugin-src/bin/meta-cc-mcp).
printf '#!/bin/sh\nprintf "v1\\n"\n' >"$SOURCE_BIN"
chmod +x "$SOURCE_BIN"
run_sync --install-only --root "$CHECKOUT" --version 9.9.9
expect_rc 0 "--install-only before verify"
run_sync --verify-install --root "$CHECKOUT"
expect_rc 0 "--verify-install on a correct copy"
expect_contains "verified" "--verify-install reports the verified reading"

# Upgrade: only the target content changes; the registration row does not.
run_sync --host codebuddy --release --root "$CHECKOUT" --no-build
expect_rc 0 "codebuddy --release before the upgrade"
ROW_BEFORE="$(json_get "$CB_CONFIG" mcpServers.meta-cc)"
printf '#!/bin/sh\nprintf "v2\\n"\n' >"$SOURCE_BIN"
chmod +x "$SOURCE_BIN"
NEW_SHA="$(sha_of "$SOURCE_BIN")"
run_sync --install-only --root "$CHECKOUT" --binary "$SOURCE_BIN" --version 9.9.10
expect_rc 0 "--install-only upgrade"
expect_eq "$ROW_BEFORE" "$(json_get "$CB_CONFIG" mcpServers.meta-cc)" "upgrade leaves the registration row byte-identical"
expect_eq "9.9.10" "$(tr -d '[:space:]' <"$STABLE_VERSION")" "upgrade updates the version readback"
expect_eq "$NEW_SHA" "$(sha_of "$STABLE_BIN")" "upgrade replaced the stable binary content"
run_sync --verify-install --root "$CHECKOUT"
expect_rc 0 "--verify-install after the upgrade"

# Fail-closed arms: tampered, empty, missing, unreadable version, no source.
printf 'tampered\n' >>"$STABLE_BIN"
run_sync --verify-install --root "$CHECKOUT"
expect_rc 2 "--verify-install rejects a tampered copy"
expect_err_contains "tampered" "tampered copy names the digest mismatch"

: >"$STABLE_BIN"
run_sync --verify-install --root "$CHECKOUT"
expect_rc 2 "--verify-install rejects an empty copy"

rm -f "$STABLE_BIN"
run_sync --verify-install --root "$CHECKOUT"
expect_rc 2 "--verify-install rejects a missing copy"

run_sync --install-only --root "$CHECKOUT" --binary "$SOURCE_BIN" --version 9.9.11
expect_rc 0 "--install-only restores the stable copy"
rm -f "$STABLE_VERSION"
run_sync --verify-install --root "$CHECKOUT"
expect_rc 2 "--verify-install rejects an unreadable version sidecar"

run_sync --install-only --root "$CHECKOUT" --binary "$TMP/absent-binary"
expect_rc 4 "--install-only fails closed when the source binary is missing"

# The other stable-install shape: a stable binary that no longer matches the
# source build is still a verify failure even with an intact digest sidecar.
run_sync --install-only --root "$CHECKOUT" --binary "$SOURCE_BIN" --version 9.9.12
expect_rc 0 "--install-only before the source-drift probe"
printf '#!/bin/sh\nprintf "v3\\n"\n' >"$SOURCE_BIN"
chmod +x "$SOURCE_BIN"
run_sync --verify-install --root "$CHECKOUT"
expect_rc 2 "--verify-install rejects an install that drifted from the source"
expect_err_contains "differs from source" "source drift is named explicitly"

# ===========================================================================
# 7. dev on one host and release on another coexist without conflict
# ===========================================================================
run_sync --install-only --root "$CHECKOUT" --binary "$SOURCE_BIN" --version 9.9.12
expect_rc 0 "--install-only before the coexistence arm"
run_sync --host agy --dev --root "$CHECKOUT" --workspace "$WORKSPACE" --no-build
expect_rc 0 "agy --dev while codebuddy is release"
run_sync --host codebuddy --release --root "$CHECKOUT" --no-build
expect_rc 0 "codebuddy --release while agy is dev"
expect_eq "dev" "$(status_of agy)" "agy reads dev"
expect_eq "release" "$(status_of codebuddy)" "codebuddy reads release"
expect_eq "1" "$(count_enabled_rows agy "$AGY_USER" "$AGY_WORKSPACE")" "agy still has exactly one enabled row"
expect_eq "1" "$(count_enabled_rows codebuddy "$CB_CONFIG")" "codebuddy still has exactly one enabled row"
expect_eq "$DEV_BINARY" "$(json_get "$AGY_WORKSPACE" mcpServers.meta-cc.env.META_CC_MCP_BINARY)" "agy dev row keeps its HEAD-build marker"
expect_eq "" "$(json_get "$CB_CONFIG" mcpServers.meta-cc.env.META_CC_MCP_BINARY)" "codebuddy release row carries no dev marker"

# ===========================================================================
# 8. --dry-run writes no user configuration (DEPLOY-008 AC1)
#
# Every path a real run could touch is hashed before and after a dry run of
# both verbs on all four hosts. The dry run must print the plan and leave
# every byte identical.
# ===========================================================================
DRY_FILES=(
    "$CB_CONFIG"
    "$AGY_USER"
    "$AGY_WORKSPACE"
    "$HOME/.claude/settings.json"
    "$CHECKOUT/.claude/settings.local.json"
    "$HOME/.codex/config.toml"
    "$CHECKOUT/.codex/config.toml"
)
dry_before=""
for file in "${DRY_FILES[@]}"; do dry_before="$dry_before$(sha_or_absent "$file") "; done

run_sync --host all --dev --root "$CHECKOUT" --workspace "$WORKSPACE" --no-build --dry-run
expect_rc 0 "all hosts --dev --dry-run"
expect_contains "+ make -C $CHECKOUT install-local" "dry run prints the claude dev plan"
expect_contains "+ make -C $CHECKOUT dev-codex" "dry run prints the codex dev plan"
expect_contains "+ node" "dry run prints the agy/codebuddy engine plans"

run_sync --host all --release --root "$CHECKOUT" --workspace "$WORKSPACE" --no-build --dry-run
expect_rc 0 "all hosts --release --dry-run"
expect_contains "+ make -C $CHECKOUT install-user" "dry run prints the claude release plan"
expect_contains "configure-codex-dev.py --remove" "dry run prints the codex release plan"

dry_after=""
for file in "${DRY_FILES[@]}"; do dry_after="$dry_after$(sha_or_absent "$file") "; done
expect_eq "$dry_before" "$dry_after" "--dry-run left every user/project config byte-identical"

# ===========================================================================
# 9. The release launcher recognizes its stable root through a symlinked HOME
#
# Node resolves the launcher's own root to its realpath, while
# META_CC_STABLE_ROOT keeps the spelling it was given. A symlinked home
# (/home/u -> /data/home/u) must not make the release launcher fall back to a
# stale bundled binary (DEPLOY-008).
# ===========================================================================
LINK_PARENT="$TMP/link"
mkdir -p "$LINK_PARENT"
ln -sfn "$HOME" "$LINK_PARENT/home"
SYMLINKED_ROOT="$LINK_PARENT/home/.local/share/meta-cc"
LAUNCHER_PLAN="$(META_CC_STABLE_ROOT="$SYMLINKED_ROOT" META_CC_MCP_LAUNCHER_DRY_RUN=1 node "$RELEASE_LAUNCHER")"
plan_field() { # plan-json field
    node -e 'const p = JSON.parse(process.argv[1]); process.stdout.write(String(p[process.argv[2]]));' "$1" "$2"
}
expect_eq "true" "$(plan_field "$LAUNCHER_PLAN" stablePreferred)" \
    "symlinked HOME: the stable install is preferred over the bundled copy"
expect_eq "$SYMLINKED_ROOT/meta-cc-mcp" "$(plan_field "$LAUNCHER_PLAN" stableBinary)" \
    "symlinked HOME: the stable binary is resolved through the symlink"

echo
echo "meta-cc-mcp-sync tests: pass $PASS fail $FAIL skip $SKIP"
[ "$FAIL" -eq 0 ]
