#!/usr/bin/env bash
#
# agy-support-acceptance.sh - the single reproducible entry point for AC-001
# ("完整 agy 支持可实测验收", GOAL-001).
#
# Two arms:
#   offline (default, always run)
#     * Go tests for the agy provider, locators, release consistency and the
#       MCP server (provider registry / host-default resolution / tool errors);
#     * structural release consistency: the shipped agy plugin manifest matches
#       the release version and the packaged MCP config pins META_CC_HOST=agy
#       to the real launcher;
#     * the offline installer/verifier suite (clean install, byte-identical
#       repeat, upgrade, uninstall, unrelated-config preservation, foreign-entry
#       refusal, malformed JSON, workspace scope, native plugin scope).
#
#   live (appended when META_CC_AGY_LIVE_TEST=1 or --live is given)
#     Runs tests/integration/agy-e2e.sh against a real agy binary:
#       install -> real agy session spawn with META_CC_HOST=agy ->
#       initialize + tools/list -> omitted provider resolves to agy ->
#       explicit provider=agy -> provider=all includes agy -> read a session
#       with a linked tool_use/tool_result pair -> uninstall.
#     The agy session runs with an isolated $HOME; only the OAuth token is
#     copied, so the real user MCP config and conversation store are not
#     written. The read-only query arm reads the real history store without
#     writing it. Message bodies are never printed: the structured assertions
#     name the session id, tool name and tool_result status only.
#
# Any failed assertion exits non-zero.
#
# Usage:
#   bash scripts/agy-support-acceptance.sh [--offline|--live] [--cwd DIR]
#       [--session ID] [--keep]
#
#   --offline    run only the offline arm (also suppresses a set
#                META_CC_AGY_LIVE_TEST=1)
#   --live       run the offline arm and then the live arm
#   --cwd DIR    project boundary for the live read-only queries (default: $PWD)
#   --session ID pin a specific agy session for the tool-call read (live arm)
#   --keep       keep the live arm's temporary directory
#
# Environment:
#   META_CC_AGY_LIVE_TEST=1   same as --live
#   META_CC_MCP_BINARY        prebuilt meta-cc MCP binary for the live arm
#   QUAY_ACCEPTANCE_TIMEOUT_MS  goal-gate deadline knob (gate default: 60000ms)
#
# Exit codes: 0 pass, 1 usage, 2 prerequisite missing, 5 assertion failed.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

MODE="auto"
CWD_ARG="$PWD"
SESSION=""
KEEP=0

usage() {
    sed -n '3,49p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
    exit 1
}

need_value() {
    [ "$#" -ge 2 ] || { echo "agy-support-acceptance: $1 requires a value" >&2; exit 1; }
}

while [ "$#" -gt 0 ]; do
    case "$1" in
        --offline) MODE="offline"; shift ;;
        --live)    MODE="live"; shift ;;
        --cwd)     need_value "$@"; CWD_ARG="$2"; shift 2 ;;
        --session) need_value "$@"; SESSION="$2"; shift 2 ;;
        --keep)    KEEP=1; shift ;;
        -h|--help) usage ;;
        *) echo "agy-support-acceptance: unknown argument: $1" >&2; usage ;;
    esac
done

if [ "$MODE" = "auto" ]; then
    if [ "${META_CC_AGY_LIVE_TEST:-0}" = "1" ]; then
        MODE="live"
    else
        MODE="offline"
    fi
fi

TMP="$(mktemp -d "${TMPDIR:-/tmp}/meta-cc-agy-acceptance.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

COUNT=0
ok()   { COUNT=$((COUNT + 1)); printf 'ok %d - %s\n' "$COUNT" "$*"; }
fail() {
    printf 'not ok %d - %s\n' "$((COUNT + 1))" "$*" >&2
    echo "agy-support-acceptance: FAILED: $*" >&2
    exit 5
}

require_tool() {
    command -v "$1" >/dev/null 2>&1 \
        || { echo "MISSING: $2" >&2; exit 2; }
}

echo "agy-support-acceptance: repo: $ROOT"
echo "agy-support-acceptance: mode: $MODE"

# ---------------------------------------------------------------------------
# Offline arm.
# ---------------------------------------------------------------------------
echo
echo "== offline arm =="

require_tool go "the Go toolchain is required (go test)"
require_tool node "node >= 18 is required"

GO_LOG="$TMP/go-test.log"
if go test -count=1 \
    ./internal/provider/agy/... \
    ./internal/locator/... \
    ./internal/release/... \
    ./cmd/mcp-server/... >"$GO_LOG" 2>&1; then
    ok "offline: provider/locator/release/mcp-server Go tests"
else
    tail -n 60 "$GO_LOG" >&2
    fail "offline: Go tests (./internal/provider/agy/... ./internal/locator/... ./internal/release/... ./cmd/mcp-server/...)"
fi

# Structural release consistency, independent of the Go tests so the reading is
# visible in this script's own output.
if RELEASE_OUT="$(node - "$ROOT" <<'NODE'
const fs = require("node:fs");
const path = require("node:path");
const root = process.argv[2];
const bad = (msg) => { console.error(msg); process.exit(1); };
const readJson = (rel) => {
  try { return JSON.parse(fs.readFileSync(path.join(root, rel), "utf8")); }
  catch (e) { bad(`${rel}: ${e.message}`); }
};
const plugin = readJson("plugin-src/.antigravity-plugin/plugin.json");
const release = readJson("internal/version/release.json");
const config = readJson("plugin-src/mcp_config.json");
if (typeof plugin.name !== "string" || typeof plugin.version !== "string") {
  bad("plugin-src/.antigravity-plugin/plugin.json lacks name/version");
}
if (plugin.version !== release.version) {
  bad(`agy plugin manifest version ${plugin.version} != release ${release.version}`);
}
const row = config.mcpServers && config.mcpServers["meta-cc"];
if (!row) bad("plugin-src/mcp_config.json has no meta-cc server row");
if (row.env?.META_CC_HOST !== "agy") bad("packaged meta-cc row lacks env.META_CC_HOST=agy");
if (!Array.isArray(row.args) || row.args[0] !== "./scripts/launch-mcp.js") {
  bad("packaged meta-cc row does not point at ./scripts/launch-mcp.js");
}
if (!fs.existsSync(path.join(root, "plugin-src/scripts/launch-mcp.js"))) {
  bad("plugin-src/scripts/launch-mcp.js is missing");
}
const install = path.join(root, "scripts/install/install-agy-mcp.sh");
const uninstall = path.join(root, "scripts/install/uninstall-agy-mcp.sh");
for (const p of [install, uninstall]) {
  if (!fs.existsSync(p)) bad(`missing installer: ${p}`);
}
process.stdout.write(`agy plugin ${plugin.version} == release ${release.version}; MCP config pins META_CC_HOST=agy\n`);
NODE
)"; then
    ok "offline: release consistency (${RELEASE_OUT})"
else
    fail "offline: release consistency (see message above)"
fi

INSTALL_LOG="$TMP/installer-test.log"
if env -u META_CC_AGY_LIVE_TEST \
    bash "$ROOT/tests/scripts/install-agy-mcp.test.sh" >"$INSTALL_LOG" 2>&1; then
    INSTALL_SUMMARY="$(tail -n 1 "$INSTALL_LOG")"
    ok "offline: installer/verifier tests (${INSTALL_SUMMARY:-completed})"
else
    tail -n 60 "$INSTALL_LOG" >&2
    fail "offline: installer/verifier tests (bash tests/scripts/install-agy-mcp.test.sh)"
fi

# ---------------------------------------------------------------------------
# Live arm (opt-in).
# ---------------------------------------------------------------------------
if [ "$MODE" = "live" ]; then
    echo
    echo "== live arm =="

    require_tool agy "the agy CLI is required for the live arm (install Antigravity and run 'agy login')"
    require_tool node "node >= 18 is required"
    require_tool go "the Go toolchain is required to build the MCP binary"

    [ -d "$CWD_ARG" ] || fail "live: --cwd is not a directory: $CWD_ARG"

    LIVE_LOG="$TMP/agy-e2e.log"
    E2E_ARGS=(--cwd "$CWD_ARG")
    [ -n "$SESSION" ] && E2E_ARGS+=(--session "$SESSION")
    [ "$KEEP" -eq 1 ] && E2E_ARGS+=(--keep)

    bash "$ROOT/tests/integration/agy-e2e.sh" "${E2E_ARGS[@]}" 2>&1 | tee "$LIVE_LOG"
    E2E_RC="${PIPESTATUS[0]}"
    if [ "$E2E_RC" -eq 6 ]; then
        echo "MISSING: the live arm's prerequisites are not satisfied (see the agy-e2e output above)" >&2
        exit 2
    fi
    [ "$E2E_RC" -eq 0 ] || fail "live: tests/integration/agy-e2e.sh exited $E2E_RC"

    # The e2e run's own structured assertions must each be present; this keeps a
    # silently-skipped arm from being read as a pass.
    while IFS= read -r marker; do
        grep -qF -- "$marker" "$LIVE_LOG" \
            || fail "live: missing assertion: $marker"
        ok "live: $marker"
    done <<'MARKERS'
OK: repeated install is byte-identical
OK: install preserved unrelated servers and unknown top-level keys
OK: agy spawned the configured row with META_CC_HOST=agy at the session cwd
OK: agy completed initialize + tools/list
OK: meta-cc advertised query_sessions over a clean JSON-RPC stdout
OK: omitted provider -> agy
OK: provider=agy returned
OK: provider=all included agy
OK: uninstall removed only the managed row
PASS: agy end-to-end acceptance
MARKERS

    if grep -Eq 'OK: read session .*: tool_use=.* tool_result status=' "$LIVE_LOG"; then
        ok "live: read a session with a linked tool_use/tool_result pair (id/name/status printed, no message bodies)"
    else
        fail "live: missing the structured tool_use/tool_result read assertion"
    fi
fi

echo
echo "PASS: agy support acceptance ($MODE arm(s), $COUNT assertion(s))"
