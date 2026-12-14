#!/usr/bin/env bash
#
# codebuddy-support-acceptance.sh - the single reproducible entry point for
# AC-002 ("完整 CodeBuddy 支持可实测验收", GOAL-002).
#
# Two arms:
#   offline (default, always run; no CodeBuddy login or network needed)
#     * Go tests for the CodeBuddy provider, locators, release consistency and
#       the MCP server;
#     * structural release consistency: the packaged registration row
#       (plugin-src/.codebuddy-mcp.json) is a stdio server that pins
#       META_CC_HOST=codebuddy to the real launcher, every shipped CodeBuddy
#       version surface (if one exists) matches internal/version/release.json,
#       and the release tooling knows the CodeBuddy surfaces;
#     * the offline installer/verifier suite (clean install, byte-identical
#       repeat, uninstall, unrelated-config preservation, foreign-entry
#       refusal, malformed JSON, launcher stdout/stderr discipline);
#     * tests/integration/codebuddy-e2e.sh (isolated $HOME + committed fixture):
#       the registered row is spawned exactly as CodeBuddy launches it, with
#       META_CC_HOST=codebuddy, and initialize / tools/list / read-only
#       tools/call prove omitted -> codebuddy, provider="codebuddy",
#       provider="all" (including the project boundary), a readable session,
#       and token/model metadata.
#
#   live (appended when META_CC_CODEBUDDY_LIVE_TEST=1 or --live is given)
#     Runs the same e2e script with --live against the real CodeBuddy CLI:
#       the host spawns the registered row with META_CC_HOST=codebuddy,
#       completes initialize + tools/list + tools/call over stdio, and a
#       read-only query lists and reads a real CodeBuddy session under --cwd.
#     The live session uses a throwaway MCP config; only ids, counts, tool
#     names and token/model presence are printed — message bodies never are.
#
# Any failed assertion exits non-zero.
#
# Usage:
#   bash scripts/codebuddy-support-acceptance.sh [--offline|--live] [--cwd DIR]
#       [--session ID] [--keep]
#
#   --offline    run only the offline arm (also suppresses a set
#                META_CC_CODEBUDDY_LIVE_TEST=1)
#   --live       run the offline arm and then the live arm
#   --cwd DIR    project boundary for the live real-store queries (default: $PWD)
#   --session ID pin a specific real CodeBuddy session for the live read
#   --keep       keep the e2e temporary directory
#
# Environment:
#   META_CC_CODEBUDDY_LIVE_TEST=1  same as --live
#   META_CC_MCP_BINARY             prebuilt meta-cc MCP binary for either arm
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
    sed -n '3,54p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
    exit 1
}

need_value() {
    [ "$#" -ge 2 ] || { echo "codebuddy-support-acceptance: $1 requires a value" >&2; exit 1; }
}

while [ "$#" -gt 0 ]; do
    case "$1" in
        --offline) MODE="offline"; shift ;;
        --live)    MODE="live"; shift ;;
        --cwd)     need_value "$@"; CWD_ARG="$2"; shift 2 ;;
        --session) need_value "$@"; SESSION="$2"; shift 2 ;;
        --keep)    KEEP=1; shift ;;
        -h|--help) usage ;;
        *) echo "codebuddy-support-acceptance: unknown argument: $1" >&2; usage ;;
    esac
done

if [ "$MODE" = "auto" ]; then
    if [ "${META_CC_CODEBUDDY_LIVE_TEST:-0}" = "1" ]; then
        MODE="live"
    else
        MODE="offline"
    fi
fi

TMP="$(mktemp -d "${TMPDIR:-/tmp}/meta-cc-codebuddy-acceptance.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

COUNT=0
ok()   { COUNT=$((COUNT + 1)); printf 'ok %d - %s\n' "$COUNT" "$*"; }
fail() {
    printf 'not ok %d - %s\n' "$((COUNT + 1))" "$*" >&2
    echo "codebuddy-support-acceptance: FAILED: $*" >&2
    exit 5
}

require_tool() {
    command -v "$1" >/dev/null 2>&1 \
        || { echo "MISSING: $2" >&2; exit 2; }
}

echo "codebuddy-support-acceptance: repo: $ROOT"
echo "codebuddy-support-acceptance: mode: $MODE"

# ---------------------------------------------------------------------------
# Offline arm.
# ---------------------------------------------------------------------------
echo
echo "== offline arm =="

require_tool go "the Go toolchain is required (go test)"
require_tool node "node >= 18 is required"

GO_LOG="$TMP/go-test.log"
if go test -count=1 \
    ./internal/provider/codebuddy/... \
    ./internal/locator/... \
    ./internal/release/... \
    ./cmd/mcp-server/... >"$GO_LOG" 2>&1; then
    ok "offline: provider/locator/release/mcp-server Go tests"
else
    tail -n 60 "$GO_LOG" >&2
    fail "offline: Go tests (./internal/provider/codebuddy/... ./internal/locator/... ./internal/release/... ./cmd/mcp-server/...)"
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
const release = readJson("internal/version/release.json");

// The packaged registration row is what CodeBuddy actually loads.
const config = readJson("plugin-src/.codebuddy-mcp.json");
const row = config.mcpServers && config.mcpServers["meta-cc"];
if (!row) bad("plugin-src/.codebuddy-mcp.json has no meta-cc server row");
if (row.type !== "stdio") bad(`packaged meta-cc row type = ${JSON.stringify(row.type)}, want "stdio"`);
if (row.command !== "node") bad(`packaged meta-cc row command = ${JSON.stringify(row.command)}, want "node"`);
if (row.env?.META_CC_HOST !== "codebuddy") bad("packaged meta-cc row lacks env.META_CC_HOST=codebuddy");
if (!Array.isArray(row.args) || row.args[0] !== "./scripts/launch-mcp.js") {
  bad("packaged meta-cc row does not point at ./scripts/launch-mcp.js");
}
if (!fs.existsSync(path.join(root, "plugin-src/scripts/launch-mcp.js"))) {
  bad("plugin-src/scripts/launch-mcp.js is missing");
}

// CodeBuddy's plugin packaging has no published contract, so no
// .codebuddy-plugin manifest ships today. If one ever does, it is a version
// surface and must agree with the release version — the bump script and
// pre-release check cover it too.
const codebuddyManifest = path.join(root, "plugin-src/.codebuddy-plugin/plugin.json");
let codebuddyVersion = "no shipped plugin manifest";
if (fs.existsSync(codebuddyManifest)) {
  const manifest = readJson("plugin-src/.codebuddy-plugin/plugin.json");
  if (typeof manifest.version !== "string") bad(".codebuddy-plugin/plugin.json lacks a version");
  if (manifest.version !== release.version) {
    bad(`.codebuddy-plugin/plugin.json version ${manifest.version} != release ${release.version}`);
  }
  codebuddyVersion = `plugin ${manifest.version}`;
}

for (const rel of [
  "scripts/install/install-codebuddy-mcp.sh",
  "scripts/install/uninstall-codebuddy-mcp.sh",
  "scripts/install/test-codebuddy-mcp.sh",
  "tests/integration/codebuddy-e2e.sh",
]) {
  if (!fs.existsSync(path.join(root, rel))) bad(`missing ${rel}`);
}

// The bump script must know every CodeBuddy version surface, even when the
// manifest is absent today; otherwise the agy v3.10.0 failure repeats.
const bump = fs.readFileSync(path.join(root, "scripts/release/bump-plugin-version.sh"), "utf8");
if (!bump.includes(".codebuddy-plugin/plugin.json")) {
  bad("scripts/release/bump-plugin-version.sh does not cover plugin-src/.codebuddy-plugin/plugin.json");
}
const pre = fs.readFileSync(path.join(root, "scripts/release/pre-release-check.sh"), "utf8");
if (!pre.includes("codebuddy")) {
  bad("scripts/release/pre-release-check.sh has no CodeBuddy integration check");
}
process.stdout.write(
  `MCP row pins META_CC_HOST=codebuddy; release ${release.version}; codebuddy ${codebuddyVersion}\n`
);
NODE
)"; then
    ok "offline: release consistency (${RELEASE_OUT})"
else
    fail "offline: release consistency (see message above)"
fi

INSTALL_LOG="$TMP/installer-test.log"
if bash "$ROOT/scripts/install/test-codebuddy-mcp.sh" >"$INSTALL_LOG" 2>&1; then
    INSTALL_SUMMARY="$(tail -n 1 "$INSTALL_LOG")"
    ok "offline: installer/verifier tests (${INSTALL_SUMMARY:-completed})"
else
    tail -n 60 "$INSTALL_LOG" >&2
    fail "offline: installer/verifier tests (bash scripts/install/test-codebuddy-mcp.sh)"
fi

E2E_LOG="$TMP/codebuddy-e2e.log"
E2E_ARGS=(--offline)
[ "$KEEP" -eq 1 ] && E2E_ARGS+=(--keep)
if env -u META_CC_CODEBUDDY_LIVE_TEST bash "$ROOT/tests/integration/codebuddy-e2e.sh" "${E2E_ARGS[@]}" >"$E2E_LOG" 2>&1; then
    while IFS= read -r marker; do
        grep -qF -- "$marker" "$E2E_LOG" || fail "offline: missing e2e assertion: $marker"
    done <<'MARKERS'
OK: install wrote stdio + META_CC_HOST=codebuddy to $HOME/.codebuddy/.mcp.json (idempotent, preserved unrelated)
OK: omitted provider -> codebuddy
OK: provider=codebuddy returned
OK: provider=all included codebuddy
OK: linked tool_use=
OK: token/model metadata visible
OK: uninstall removed only the managed row
PASS: codebuddy isolated-$HOME e2e
MARKERS
    ok "offline: isolated-\$HOME e2e (initialize/tools+list/omitted->codebuddy/explicit/all/read/token-model/uninstall)"
else
    tail -n 80 "$E2E_LOG" >&2
    fail "offline: tests/integration/codebuddy-e2e.sh"
fi

# ---------------------------------------------------------------------------
# Live arm (opt-in).
# ---------------------------------------------------------------------------
if [ "$MODE" = "live" ]; then
    echo
    echo "== live arm =="

    require_tool codebuddy "the codebuddy CLI is required for the live arm (install CodeBuddy and log in)"
    require_tool node "node >= 18 is required"
    require_tool go "the Go toolchain is required to build the MCP binary"

    [ -d "$CWD_ARG" ] || fail "live: --cwd is not a directory: $CWD_ARG"

    LIVE_LOG="$TMP/codebuddy-live-e2e.log"
    LIVE_ARGS=(--live --cwd "$CWD_ARG")
    [ -n "$SESSION" ] && LIVE_ARGS+=(--session "$SESSION")
    [ "$KEEP" -eq 1 ] && LIVE_ARGS+=(--keep)

    bash "$ROOT/tests/integration/codebuddy-e2e.sh" "${LIVE_ARGS[@]}" 2>&1 | tee "$LIVE_LOG"
    E2E_RC="${PIPESTATUS[0]}"
    if [ "$E2E_RC" -eq 6 ]; then
        echo "MISSING: the live arm's prerequisites are not satisfied (see the output above)" >&2
        exit 2
    fi
    [ "$E2E_RC" -eq 0 ] || fail "live: tests/integration/codebuddy-e2e.sh exited $E2E_RC"

    # The live run's own structured assertions must each be present; this keeps
    # a silently-skipped arm from being read as a pass.
    while IFS= read -r marker; do
        grep -qF -- "$marker" "$LIVE_LOG" \
            || fail "live: missing assertion: $marker"
        ok "live: $marker"
    done <<'MARKERS'
CodeBuddy spawned the registered server with META_CC_HOST=codebuddy
CodeBuddy completed initialize + tools/list + tools/call
CodeBuddy discovered and called the real meta-cc query_sessions tool over stdio
OK: live: listed
OK: live: read
PASS: codebuddy live acceptance
MARKERS
fi

echo
echo "PASS: codebuddy support acceptance ($MODE arm(s), $COUNT assertion(s))"
