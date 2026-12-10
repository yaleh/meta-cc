#!/usr/bin/env bash
#
# agy-e2e.sh - end-to-end acceptance for Google Antigravity (agy) support.
#
# What this verifies, against a real `agy` binary and a real meta-cc build:
#   1. The managed user-scope entry is installed into an ISOLATED $HOME through
#      scripts/install/install-agy-mcp.sh, preserving unrelated servers and
#      unknown top-level keys, and repeated installs are byte-identical.
#   2. A real agy session spawns the configured meta-cc row with
#      META_CC_HOST=agy at the session cwd, completes the MCP handshake
#      (initialize + tools/list), and the server's stdout is clean JSON-RPC.
#   3. A read-only query over that same configured row proves the host default
#      (omitted provider -> agy), explicit provider=agy, and provider=all
#      including agy.
#   4. At least one real agy session that contains tool calls/results is read
#      end-to-end through the MCP surface (query_session_content), not merely a
#      connection check or a fixture unit test.
#   5. Uninstalling the isolated entry removes only the managed row and leaves
#      the unrelated settings untouched.
#
# The agy model turn is NOT required to succeed: a quota error still creates a
# conversation, spawns MCP servers and runs tools/list (measured on agy 1.5.28),
# which is what makes this probe runnable without billable model turns. The
# read-only query arm drives the SAME configured row over stdio, so it also
# works when the model is rate-limited.
#
# The agy session runs with an isolated $HOME (only the OAuth token is copied),
# so the real user-level MCP configuration and conversation store are never
# written. The read-only query arm runs with the REAL $HOME because it must read
# the real agy history store; it never writes it.
#
# Usage:
#   tests/integration/agy-e2e.sh [--cwd DIR] [--session ID] [--keep]
#
#   --cwd DIR       project boundary used for the session queries (default: $PWD)
#   --session ID    pin a specific agy session for the tool-call read; by
#                   default the newest session with a tool call under --cwd is
#                   selected (metadata + structural counts are printed, never
#                   message bodies)
#   --keep          keep the temporary directory and print its path
#
# Environment:
#   META_CC_E2E_BIN   prebuilt meta-cc MCP binary (default: build into the
#                     temporary directory)
#
# Exit codes: 0 pass, 1 usage, 5 verification failed, 6 prerequisites missing.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"

CWD_ARG="$PWD"
SESSION=""
KEEP=0

usage() {
    sed -n '3,45p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
    exit 1
}

need_value() {
    [ "$#" -ge 2 ] || { echo "agy-e2e: $1 requires a value" >&2; exit 1; }
}

while [ "$#" -gt 0 ]; do
    case "$1" in
        --cwd)     need_value "$@"; CWD_ARG="$2"; shift 2 ;;
        --session) need_value "$@"; SESSION="$2"; shift 2 ;;
        --keep)    KEEP=1; shift ;;
        -h|--help) usage ;;
        *) echo "agy-e2e: unknown argument: $1" >&2; usage ;;
    esac
done

fail() { echo "FAIL: $*" >&2; exit 5; }
missing() { echo "MISSING: $*" >&2; exit 6; }

command -v agy >/dev/null 2>&1 || missing "the agy CLI is not on PATH"
command -v node >/dev/null 2>&1 || missing "node >= 18 is required"
command -v go >/dev/null 2>&1 || missing "the Go toolchain is required"

AGY_VERSION="$(agy --version 2>/dev/null | head -1 || true)"
[ -n "$AGY_VERSION" ] || missing "agy --version produced no output"

[ -d "$CWD_ARG" ] || fail "cwd does not exist: $CWD_ARG"
CWD_ARG="$(cd "$CWD_ARG" && pwd -P)"

TOKEN_SRC="$HOME/.gemini/antigravity-cli/antigravity-oauth-token"
[ -f "$TOKEN_SRC" ] || missing "no agy login token at $TOKEN_SRC (run 'agy login' first)"

TMP="$(mktemp -d "${TMPDIR:-/tmp}/meta-cc-agy-e2e.XXXXXX")"
cleanup() {
    if [ "$KEEP" -eq 1 ]; then
        echo "kept temporary directory: $TMP"
    else
        rm -rf "$TMP"
    fi
}
trap cleanup EXIT

echo "agy-e2e: agy version: $AGY_VERSION"
echo "agy-e2e: repo: $ROOT"
echo "agy-e2e: query boundary: $CWD_ARG"
echo "agy-e2e: temp: $TMP"

# ---------------------------------------------------------------------------
# Build the MCP server used by the configured launcher.
# ---------------------------------------------------------------------------
BIN="${META_CC_E2E_BIN:-}"
if [ -z "$BIN" ]; then
    BIN="$TMP/meta-cc-mcp"
    ( cd "$ROOT" && go build -o "$BIN" ./cmd/mcp-server ) \
        || fail "go build ./cmd/mcp-server failed"
fi
[ -x "$BIN" ] || fail "meta-cc MCP binary is not executable: $BIN"
echo "OK: built meta-cc MCP server ($BIN)"

# ---------------------------------------------------------------------------
# Isolated HOME + tee launcher.
#
# The tee wrapper records the spawned process (argv/cwd/filtered env) and the
# JSON-RPC traffic, then runs the REAL launcher transparently so the handshake
# under test is the production one. Paths are baked into the generated file so
# the installed row needs no extra environment keys.
# ---------------------------------------------------------------------------
ISO_HOME="$TMP/home"
ISO_CONFIG_DIR="$ISO_HOME/.gemini/config"
ISO_CONFIG="$ISO_CONFIG_DIR/mcp_config.json"
ISO_APP_DIR="$ISO_HOME/.gemini/antigravity-cli"
mkdir -p "$ISO_CONFIG_DIR" "$ISO_APP_DIR" "$TMP/ws"
cp "$TOKEN_SRC" "$ISO_APP_DIR/antigravity-oauth-token"

SPAWN="$TMP/spawn.json"
INBOUND="$TMP/inbound.jsonl"
OUTBOUND="$TMP/outbound.jsonl"
ERRLOG="$TMP/launcher.err"
TEE="$TMP/tee.mjs"

cat >"$TEE" <<TEE_EOF
import fs from "node:fs";
import { spawn } from "node:child_process";

const SPAWN = ${SPAWN@Q};
const INBOUND = ${INBOUND@Q};
const OUTBOUND = ${OUTBOUND@Q};
const ERRLOG = ${ERRLOG@Q};
const LAUNCHER = ${ROOT@Q} + "/plugin-src/scripts/launch-mcp.js";

const keep = (k) => k.startsWith("META_CC_") || ["PWD", "HOME", "PATH"].includes(k);
fs.writeFileSync(SPAWN, JSON.stringify({
  argv: process.argv.slice(1),
  cwd: process.cwd(),
  env: Object.fromEntries(Object.entries(process.env).filter(([k]) => keep(k)).sort()),
}, null, 2) + "\n");

const child = spawn(process.execPath, [LAUNCHER], { env: process.env, stdio: ["pipe", "pipe", "pipe"] });
const inbound = fs.createWriteStream(INBOUND, { flags: "a" });
const outbound = fs.createWriteStream(OUTBOUND, { flags: "a" });
const errlog = fs.createWriteStream(ERRLOG, { flags: "a" });

process.stdin.on("data", (d) => { inbound.write(d); child.stdin.write(d); });
process.stdin.on("end", () => child.stdin.end());
let pending = "";
child.stdout.on("data", (d) => {
  outbound.write(d);
  pending += d.toString();
  const lines = pending.split("\n");
  pending = lines.pop();
  for (const line of lines) if (line.trim()) process.stdout.write(line + "\n");
});
child.stderr.on("data", (d) => errlog.write(d));
child.on("exit", (code) => process.exit(code ?? 0));
TEE_EOF

# Seed the isolated config with an unrelated server and an unknown top-level
# key so preservation is actually exercised.
node -e '
  const fs = require("node:fs");
  fs.writeFileSync(process.argv[1], JSON.stringify({
    mcpServers: {
      "unrelated-keep-me": { command: "node", args: ["-e", "0"], disabled: true },
    },
    userSettingThatMustStay: { enabled: true, value: 42 },
  }, null, 2) + "\n");
' "$ISO_CONFIG"

INSTALL="$ROOT/scripts/install/install-agy-mcp.sh"
UNINSTALL="$ROOT/scripts/install/uninstall-agy-mcp.sh"

"$INSTALL" --scope user --config "$ISO_CONFIG" --launcher "$TEE" >/dev/null \
    || fail "install-agy-mcp.sh failed"
HASH_AFTER_FIRST="$(sha256sum "$ISO_CONFIG" | awk '{print $1}')"
"$INSTALL" --scope user --config "$ISO_CONFIG" --launcher "$TEE" >/dev/null \
    || fail "install-agy-mcp.sh failed on the second run"
HASH_AFTER_SECOND="$(sha256sum "$ISO_CONFIG" | awk '{print $1}')"
[ "$HASH_AFTER_FIRST" = "$HASH_AFTER_SECOND" ] \
    || fail "repeated install was not idempotent ($HASH_AFTER_FIRST != $HASH_AFTER_SECOND)"
echo "OK: repeated install is byte-identical (sha256 ${HASH_AFTER_FIRST:0:12}…)"

node -e '
  const fs = require("node:fs");
  const cfg = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
  const row = cfg.mcpServers["meta-cc"];
  if (!row) { console.error("missing managed meta-cc row"); process.exit(1); }
  if (row.env?.META_CC_HOST !== "agy") { console.error("managed row lacks META_CC_HOST=agy"); process.exit(1); }
  if (!cfg.mcpServers["unrelated-keep-me"]) { console.error("unrelated server was dropped"); process.exit(1); }
  if (cfg.userSettingThatMustStay?.value !== 42) { console.error("unknown top-level key was dropped"); process.exit(1); }
' "$ISO_CONFIG" || fail "install did not preserve unrelated settings"
echo "OK: install preserved unrelated servers and unknown top-level keys"

# ---------------------------------------------------------------------------
# Real agy session: spawn + MCP handshake.
# ---------------------------------------------------------------------------
set +e
( cd "$TMP/ws" && HOME="$ISO_HOME" META_CC_MCP_BINARY="$BIN" \
    timeout 120 agy --output-format stream-json --print-timeout 25s \
    -p="Reply with: ok" ) >"$TMP/session.out" 2>"$TMP/session.err"
AGY_EXIT=$?
set -e
echo "agy-e2e: agy session exit=$AGY_EXIT (a quota/model error is expected and tolerated)"
if grep -q 'RESOURCE_EXHAUSTED\|quota' "$TMP/session.err" 2>/dev/null; then
    echo "agy-e2e: model turn was rate-limited; transport checks below are still authoritative"
fi

[ -f "$SPAWN" ] || fail "agy did not spawn the configured meta-cc row (see $TMP/session.err)"

node -e '
  const fs = require("node:fs");
  const rec = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
  const ws = process.argv[2];
  const problems = [];
  if (rec.env.META_CC_HOST !== "agy") problems.push(`META_CC_HOST=${JSON.stringify(rec.env.META_CC_HOST)}`);
  if (rec.cwd !== ws) problems.push(`cwd=${rec.cwd} want ${ws}`);
  if (!rec.env.META_CC_MCP_BINARY) problems.push("META_CC_MCP_BINARY was not inherited from the parent environment");
  if (problems.length) { console.error(problems.join("; ")); process.exit(1); }
' "$SPAWN" "$TMP/ws" || fail "agy spawn contract mismatch (env/cwd)"

echo "OK: agy spawned the configured row with META_CC_HOST=agy at the session cwd"

[ -f "$INBOUND" ] || fail "no JSON-RPC traffic reached the configured launcher"
grep -q '"method":"initialize"' "$INBOUND" || fail "agy did not send initialize"
grep -q '"method":"tools/list"' "$INBOUND" || fail "agy did not send tools/list"
echo "OK: agy completed initialize + tools/list"

[ -f "$OUTBOUND" ] || fail "the configured launcher produced no stdout"
node -e '
  const fs = require("node:fs");
  const lines = fs.readFileSync(process.argv[1], "utf8").split("\n").filter((l) => l.trim());
  if (!lines.length) { console.error("no outbound JSON-RPC lines"); process.exit(1); }
  for (const line of lines) {
    try { JSON.parse(line); }
    catch { console.error("non-JSON line on the JSON-RPC channel: " + line.slice(0, 160)); process.exit(1); }
  }
  if (!lines.some((l) => l.includes("\"name\":\"query_sessions\""))) {
    console.error("tools/list did not advertise query_sessions"); process.exit(1);
  }
' "$OUTBOUND" || fail "meta-cc stdout was not clean JSON-RPC with query_sessions"
echo "OK: meta-cc advertised query_sessions over a clean JSON-RPC stdout"

# ---------------------------------------------------------------------------
# Read-only queries over the SAME configured row.
#
# The driver launches the row exactly as written by the installer (command +
# args), with the real HOME so the agy provider reads the real store. It
# performs initialize + tools/call and handles hybrid file_ref output.
# ---------------------------------------------------------------------------
CALLER="$TMP/call.mjs"
cat >"$CALLER" <<'CALLER_EOF'
import fs from "node:fs";
import { spawn } from "node:child_process";

const cfgPath = process.argv[2];
const cwd = process.argv[3];
const op = JSON.parse(process.argv[4]);
const cfg = JSON.parse(fs.readFileSync(cfgPath, "utf8"));
const row = cfg.mcpServers["meta-cc"];
if (!row) { console.error("no managed meta-cc row"); process.exit(1); }

const env = { ...process.env, ...(row.env || {}) };
const child = spawn(row.command, row.args || [], { cwd, env, stdio: ["pipe", "pipe", "pipe"] });
let stderr = "";
child.stderr.on("data", (d) => { stderr += d.toString(); });

const requests = [
  { jsonrpc: "2.0", id: 1, method: "initialize", params: { protocolVersion: "2024-11-05", capabilities: {}, clientInfo: { name: "agy-e2e", version: "1" } } },
  { jsonrpc: "2.0", method: "notifications/initialized", params: {} },
  { jsonrpc: "2.0", id: 2, method: "tools/call", params: { name: op.name, arguments: op.args } },
];
for (const r of requests) child.stdin.write(JSON.stringify(r) + "\n");
child.stdin.end();

let pending = "";
const lines = [];
child.stdout.on("data", (d) => {
  pending += d.toString();
  const parts = pending.split("\n");
  pending = parts.pop();
  for (const p of parts) if (p.trim()) lines.push(JSON.parse(p));
});
child.on("exit", () => {
  const resp = lines.find((l) => l.id === 2);
  if (!resp) {
    console.error("no tools/call response; stderr=" + stderr.slice(0, 400));
    process.exit(1);
  }
  if (resp.error) { console.error("tools/call error: " + JSON.stringify(resp.error)); process.exit(1); }
  const text = resp.result?.content?.[0]?.text ?? "";
  let payload;
  try { payload = JSON.parse(text); }
  catch { console.error("non-JSON tool result: " + text.slice(0, 400)); process.exit(1); }
  if (payload.file_ref?.path) {
    const records = fs.readFileSync(payload.file_ref.path, "utf8").split("\n").filter((l) => l.trim()).map((l) => JSON.parse(l));
    payload = { data: records, warnings: payload.warnings ?? [], file_ref: payload.file_ref };
  }
  if (resp.result?.isError) { console.error("tool returned isError: " + text.slice(0, 400)); process.exit(1); }
  process.stdout.write(JSON.stringify(payload) + "\n");
});
CALLER_EOF

call_tool() {
    META_CC_MCP_BINARY="$BIN" node "$CALLER" "$ISO_CONFIG" "$CWD_ARG" "$1"
}

# 3a. Omitted provider resolves to the launching host (agy).
QUERY_DIR="$TMP/queries"
mkdir -p "$QUERY_DIR"
call_tool '{"name":"query_sessions","args":{"limit":5}}' >"$QUERY_DIR/omitted.json" \
    || fail "query_sessions with an omitted provider failed"
node -e '
  const r = JSON.parse(require("node:fs").readFileSync(process.argv[1], "utf8"));
  const data = r.data || [];
  if (!data.length) { console.error("no agy sessions under the query boundary"); process.exit(1); }
  const bad = data.filter((x) => x.provider !== "agy");
  if (bad.length) { console.error("omitted provider did not resolve to agy: " + JSON.stringify(bad.map((x) => x.provider))); process.exit(1); }
  console.log(`OK: omitted provider -> agy (${data.length} record(s), e.g. ${data[0].session_id})`);
' "$QUERY_DIR/omitted.json" || fail "omitted-provider default check failed"

# 3b. Explicit provider=agy.
call_tool '{"name":"query_sessions","args":{"provider":"agy","limit":50}}' >"$QUERY_DIR/explicit.json" \
    || fail "query_sessions provider=agy failed"
node -e '
  const r = JSON.parse(require("node:fs").readFileSync(process.argv[1], "utf8"));
  const data = r.data || [];
  if (!data.length) { console.error("provider=agy returned no records"); process.exit(1); }
  const bad = data.filter((x) => x.provider !== "agy");
  if (bad.length) { console.error("provider=agy returned other providers"); process.exit(1); }
  console.log(`OK: provider=agy returned ${data.length} agy record(s)`);
' "$QUERY_DIR/explicit.json" || fail "explicit agy provider check failed"

# 3c. provider=all includes agy.
call_tool '{"name":"query_sessions","args":{"provider":"all","limit":400}}' >"$QUERY_DIR/all.json" \
    || fail "query_sessions provider=all failed"
node -e '
  const r = JSON.parse(require("node:fs").readFileSync(process.argv[1], "utf8"));
  const data = r.data || [];
  const providers = [...new Set(data.map((x) => x.provider))].sort();
  if (!providers.includes("agy")) { console.error("provider=all did not include agy; saw " + JSON.stringify(providers)); process.exit(1); }
  console.log(`OK: provider=all included agy (providers: ${providers.join(", ")})`);
' "$QUERY_DIR/all.json" || fail "provider=all check failed"

# 3d. Read a real session containing tool calls/results.
SESSION_ID="$SESSION"
if [ -z "$SESSION_ID" ]; then
    SESSION_ID="$(node -e '
      const r = JSON.parse(require("node:fs").readFileSync(process.argv[1], "utf8"));
      process.stdout.write((r.data && r.data[0] && r.data[0].session_id) || "");
    ' "$QUERY_DIR/explicit.json")"
fi
[ -n "$SESSION_ID" ] || fail "could not select an agy session to read"

# Probe up to a few sessions for a tool call, unless the caller pinned one.
CANDIDATES="$SESSION_ID"
if [ -z "$SESSION" ]; then
    CANDIDATES="$(node -e '
      const r = JSON.parse(require("node:fs").readFileSync(process.argv[1], "utf8"));
      process.stdout.write((r.data || []).slice(0, 20).map((x) => x.session_id).join("\n"));
    ' "$QUERY_DIR/explicit.json")"
fi

TOOL_USE_FILE=""
TOOL_RESULT_FILE=""
SELECTED=""
while IFS= read -r candidate; do
    [ -n "$candidate" ] || continue
    use_file="$QUERY_DIR/use-$candidate.json"
    tool_use_args="$(node -e 'process.stdout.write(JSON.stringify({name:"query_session_content",args:{provider:"agy",role:"tool",block_type:"tool_use",limit:1,session_id:process.argv[1]}}))' "$candidate")"
    call_tool "$tool_use_args" >"$use_file" || continue
    count="$(node -e 'const r=JSON.parse(require("node:fs").readFileSync(process.argv[1],"utf8")); process.stdout.write(String((r.data||[]).length))' "$use_file")"
    if [ "$count" != "0" ]; then
        result_file="$QUERY_DIR/result-$candidate.json"
        tool_result_args="$(node -e 'process.stdout.write(JSON.stringify({name:"query_session_content",args:{provider:"agy",role:"tool",block_type:"tool_result",limit:1,session_id:process.argv[1]}}))' "$candidate")"
        call_tool "$tool_result_args" >"$result_file" || continue
        rcount="$(node -e 'const r=JSON.parse(require("node:fs").readFileSync(process.argv[1],"utf8")); process.stdout.write(String((r.data||[]).length))' "$result_file")"
        if [ "$rcount" != "0" ]; then
            TOOL_USE_FILE="$use_file"
            TOOL_RESULT_FILE="$result_file"
            SELECTED="$candidate"
            break
        fi
    fi
done <<<"$CANDIDATES"

[ -n "$SELECTED" ] || fail "no agy session with both a tool call and a tool result was found under $CWD_ARG (pass --session)"

node -e '
  const fs = require("node:fs");
  const use = JSON.parse(fs.readFileSync(process.argv[1], "utf8")).data[0];
  const res = JSON.parse(fs.readFileSync(process.argv[2], "utf8")).data[0];
  if (use.type !== "tool_use") { console.error("expected a tool_use record, got " + use.type); process.exit(1); }
  if (!use.name) { console.error("tool_use record has no tool name"); process.exit(1); }
  if (res.type !== "tool_result") { console.error("expected a tool_result record, got " + res.type); process.exit(1); }
  if (use.id && res.tool_use_id && use.id !== res.tool_use_id) {
    console.error(`tool result ${res.tool_use_id} does not reference tool call ${use.id}`);
    process.exit(1);
  }
  console.log(`OK: read session ${use.sessionId}: tool_use=${use.name} tool_result status=${res.status ?? "n/a"} (contents not printed)`);
' "$TOOL_USE_FILE" "$TOOL_RESULT_FILE" \
    || fail "the agy tool-call read did not produce a linked tool_use/tool_result pair"

# ---------------------------------------------------------------------------
# Uninstall: only the managed row is removed.
# ---------------------------------------------------------------------------
"$UNINSTALL" --scope user --config "$ISO_CONFIG" >/dev/null || fail "uninstall-agy-mcp.sh failed"
node -e '
  const fs = require("node:fs");
  const cfg = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
  if (cfg.mcpServers["meta-cc"]) { console.error("managed row survived uninstall"); process.exit(1); }
  if (!cfg.mcpServers["unrelated-keep-me"]) { console.error("unrelated server was removed"); process.exit(1); }
  if (cfg.userSettingThatMustStay?.value !== 42) { console.error("unknown top-level key was removed"); process.exit(1); }
' "$ISO_CONFIG" || fail "uninstall removed unrelated settings"
echo "OK: uninstall removed only the managed row"

echo "PASS: agy end-to-end acceptance"
