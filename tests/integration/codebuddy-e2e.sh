#!/usr/bin/env bash
#
# codebuddy-e2e.sh - end-to-end acceptance for the CodeBuddy session provider.
#
# Offline arm (default, always run; no CodeBuddy login or network needed):
#   * installs the managed row into an ISOLATED $HOME through the same installer
#     CodeBuddy users run (scripts/install/install-codebuddy-mcp.sh), asserting
#     `type: "stdio"`, `env.META_CC_HOST=codebuddy`, the absolute launcher, and
#     byte-identical repeated installs;
#   * seeds that isolated $HOME from the committed CodeBuddy fixture (the only
#     session bytes involved are synthetic), relocated to a throwaway project;
#   * spawns the registered row EXACTLY as CodeBuddy would (command + args from
#     $HOME/.codebuddy/.mcp.json, the row's env merged into the child), and
#     proves initialize + tools/list over a clean JSON-RPC stdout;
#   * proves the host marker took effect: an omitted provider resolves to
#     codebuddy, provider="codebuddy" returns the fixture session, and
#     provider="all" includes codebuddy and nothing from another project;
#   * reads the session through the MCP surface: user turns, a linked
#     tool_use/tool_result pair, and token/model metadata via
#     query_session_signals(type="tokens");
#   * uninstalls and proves only the managed row was removed.
#
# Live arm (opt-in, --live or META_CC_CODEBUDDY_LIVE_TEST=1):
#   * runs scripts/install/test-codebuddy-mcp.sh --live, where the REAL
#     CodeBuddy CLI spawns the configured server with META_CC_HOST=codebuddy and
#     completes initialize + tools/list + tools/call over stdio;
#   * performs a read-only query against the REAL CodeBuddy history store under
#     --cwd (default: $PWD) through the same registered-row contract, listing
#     and reading a real session (ids/counts only; message bodies are never
#     printed).
#
# Usage:
#   tests/integration/codebuddy-e2e.sh [--offline|--live] [--cwd DIR]
#       [--session ID] [--release-package DIR --expect-version V] [--keep]
#
#   --offline    run only the isolated-$HOME fixture arm (default)
#   --live       run the offline arm and then the live arm
#   --cwd DIR    project boundary for the real-store read (live arm; default $PWD)
#   --session ID pin a specific real CodeBuddy session for the live read
#   --release-package DIR
#                released-package arm: use DIR's bin/meta-cc-mcp and shipped
#                .codebuddy-mcp.json row instead of building/installing from
#                this checkout. Requires --expect-version and no Go toolchain.
#   --expect-version V
#                assert the released server's initialize/serverInfo.version == V
#   --keep       keep the temporary directory and print its path
#
# Environment:
#   META_CC_CODEBUDDY_LIVE_TEST=1  same as --live
#   META_CC_MCP_BINARY             prebuilt meta-cc MCP binary (default: build)
#
# Exit codes: 0 pass, 1 usage, 5 verification failed, 6 prerequisites missing.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"

MODE="offline"
CWD_ARG="$PWD"
SESSION=""
KEEP=0
RELEASE_PACKAGE=""
EXPECT_VERSION=""

usage() {
    sed -n '3,55p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
    exit 1
}

need_value() {
    [ "$#" -ge 2 ] || { echo "codebuddy-e2e: $1 requires a value" >&2; exit 1; }
}

while [ "$#" -gt 0 ]; do
    case "$1" in
        --offline) MODE="offline"; shift ;;
        --live)    MODE="live"; shift ;;
        --cwd)     need_value "$@"; CWD_ARG="$2"; shift 2 ;;
        --session) need_value "$@"; SESSION="$2"; shift 2 ;;
        --release-package) need_value "$@"; RELEASE_PACKAGE="$2"; shift 2 ;;
        --expect-version)  need_value "$@"; EXPECT_VERSION="$2"; shift 2 ;;
        --keep)    KEEP=1; shift ;;
        -h|--help) usage ;;
        *) echo "codebuddy-e2e: unknown argument: $1" >&2; usage ;;
    esac
done

if [ -n "$RELEASE_PACKAGE" ] && [ -z "$EXPECT_VERSION" ]; then
    echo "codebuddy-e2e: --release-package requires --expect-version" >&2
    exit 1
fi
if [ -n "$RELEASE_PACKAGE" ] && [ "$MODE" = "live" ]; then
    echo "codebuddy-e2e: --release-package cannot be combined with --live" >&2
    exit 1
fi

if [ "$MODE" = "offline" ] && [ "${META_CC_CODEBUDDY_LIVE_TEST:-0}" = "1" ]; then
    MODE="live"
fi

fail() { echo "FAIL: $*" >&2; exit 5; }
missing() { echo "MISSING: $*" >&2; exit 6; }

command -v node >/dev/null 2>&1 || missing "node >= 18 is required"
if [ -z "$RELEASE_PACKAGE" ]; then
    command -v go >/dev/null 2>&1 || missing "the Go toolchain is required"
fi

TMP="$(mktemp -d "${TMPDIR:-/tmp}/meta-cc-codebuddy-e2e.XXXXXX")"
cleanup() {
    if [ "$KEEP" -eq 1 ]; then
        echo "kept temporary directory: $TMP"
    else
        rm -rf "$TMP"
    fi
}
trap cleanup EXIT

echo "codebuddy-e2e: repo: $ROOT"
echo "codebuddy-e2e: mode: $MODE"
echo "codebuddy-e2e: temp: $TMP"

# ---------------------------------------------------------------------------
# Build the MCP server used by the configured launcher (or use the released
# package's binary; the release arm never reads this checkout's bin/).
# ---------------------------------------------------------------------------
if [ -n "$RELEASE_PACKAGE" ]; then
    [ -d "$RELEASE_PACKAGE" ] || fail "release package is not a directory: $RELEASE_PACKAGE"
    BIN="$RELEASE_PACKAGE/bin/meta-cc-mcp"
    [ -x "$BIN" ] || fail "release package has no executable bin/meta-cc-mcp: $BIN"
    echo "OK: using released package binary ($BIN)"
else
    BIN="${META_CC_MCP_BINARY:-}"
    if [ -z "$BIN" ]; then
        BIN="$TMP/meta-cc-mcp"
        ( cd "$ROOT" && go build -o "$BIN" ./cmd/mcp-server ) \
            || fail "go build ./cmd/mcp-server failed"
    fi
    [ -x "$BIN" ] || fail "meta-cc MCP binary is not executable: $BIN"
    echo "OK: built meta-cc MCP server ($BIN)"
fi

# ---------------------------------------------------------------------------
# A caller that launches a registered row exactly as the host would:
# command/args from the config, the row's env merged over the inherited env.
# It performs initialize + tools/list + one tools/call and prints the tool
# result (hybrid file_ref output is dereferenced). Only structured fields are
# printed; callers assert on counts/ids, never message bodies.
# ---------------------------------------------------------------------------
CALLER="$TMP/call.mjs"
cat >"$CALLER" <<'CALLER_EOF'
import fs from "node:fs";
import { spawn } from "node:child_process";

const cfgPath = process.argv[2];
const cwd = process.argv[3];
const op = JSON.parse(process.argv[4]);
const cfg = JSON.parse(fs.readFileSync(cfgPath, "utf8"));
const row = cfg.mcpServers && cfg.mcpServers["meta-cc"];
if (!row) { console.error("no mcpServers.meta-cc row in " + cfgPath); process.exit(1); }

const env = { ...process.env, ...(row.env || {}) };
const child = spawn(row.command, row.args || [], { cwd, env, stdio: ["pipe", "pipe", "pipe"] });
let stderr = "";
child.stderr.on("data", (d) => { stderr += d.toString(); });

const requests = [
  { jsonrpc: "2.0", id: 1, method: "initialize", params: { protocolVersion: "2024-11-05", capabilities: {}, clientInfo: { name: "codebuddy-e2e", version: "1" } } },
  { jsonrpc: "2.0", method: "notifications/initialized", params: {} },
  { jsonrpc: "2.0", id: 2, method: "tools/list", params: {} },
  { jsonrpc: "2.0", id: 3, method: "tools/call", params: { name: op.name, arguments: op.args } },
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
  const tools = lines.find((l) => l.id === 2);
  if (!tools) { console.error("no tools/list response; stderr=" + stderr.slice(0, 400)); process.exit(1); }
  const qs = (tools.result?.tools || []).find((t) => t.name === "query_sessions");
  if (!qs) { console.error("tools/list did not advertise query_sessions"); process.exit(1); }
  const desc = qs.inputSchema?.properties?.provider?.description || "";
  if (!desc.includes("codebuddy")) { console.error("query_sessions provider description omits codebuddy: " + desc); process.exit(1); }

  if (process.env.META_CC_E2E_EXPECT_VERSION) {
    const init = lines.find((l) => l.id === 1);
    const got = init?.result?.serverInfo?.version;
    if (got !== process.env.META_CC_E2E_EXPECT_VERSION) {
      console.error(`initialize/serverInfo.version = ${JSON.stringify(got)}, expected ${process.env.META_CC_E2E_EXPECT_VERSION}`);
      process.exit(1);
    }
    console.error(`OK: released-package serverInfo version=${got}`);
  }

  const resp = lines.find((l) => l.id === 3);
  if (!resp) { console.error("no tools/call response; stderr=" + stderr.slice(0, 400)); process.exit(1); }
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

REAL_HOME="$HOME"
CALL_HOME="$REAL_HOME"
call_tool() { # $1=config $2=cwd $3=op-json $4=out-file
    env -u META_CC_CODEBUDDY_ROOT HOME="$CALL_HOME" META_CC_MCP_BINARY="$BIN" \
        META_CC_E2E_EXPECT_VERSION="$EXPECT_VERSION" \
        node "$CALLER" "$1" "$2" "$3" >"$4" 2>"$4.err" \
        || { cat "$4.err" >&2; fail "tools/call failed: $3"; }
}

json_expr() { # $1=file $2=node expression over `r`
    node -e '
      const fs = require("node:fs");
      const r = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
      process.stdout.write(String(eval(process.argv[2])));
    ' "$1" "$2"
}

# ===========================================================================
# Offline arm: isolated $HOME + committed fixture, host-contract spawn.
# ===========================================================================
echo
echo "== offline arm (isolated \$HOME + fixture) =="

ISO_HOME="$TMP/home"
ISO_CONFIG_DIR="$ISO_HOME/.codebuddy"
ISO_CONFIG="$ISO_CONFIG_DIR/.mcp.json"
WS="$TMP/ws"
OTHER="$TMP/other"
mkdir -p "$ISO_CONFIG_DIR" "$WS" "$OTHER"
WS="$(cd "$WS" && pwd -P)"
OTHER="$(cd "$OTHER" && pwd -P)"

# The fixture records cwd=/workspace/example-project. Relocate every cwd value to
# the throwaway workspace so the provider's exact physical-boundary rule admits
# it; no other fixture byte changes.
FIXTURE_SESSION="0b7c9d10-2e3f-4a5b-8c6d-7e8f90123456"
encode_project_dir() {
    node -e 'const p=require("path");process.stdout.write(p.resolve(process.argv[1]).replace(/[\/\\:]/g,"-").replace(/^-/,""))' "$1"
}
seed_transcript() { # $1=src fixture $2=dest file $3=cwd
    mkdir -p "$(dirname "$2")"
    node -e '
      const fs = require("node:fs");
      const [src, dst, cwd] = process.argv.slice(1);
      const body = fs.readFileSync(src, "utf8").split("\n").filter((l) => l.trim())
        .map((l) => l.split("/workspace/example-project").join(cwd)).join("\n") + "\n";
      fs.writeFileSync(dst, body);
    ' "$1" "$2" "$3"
}

seed_transcript "$ROOT/tests/fixtures/codebuddy/session-basic.jsonl" \
    "$ISO_CONFIG_DIR/projects/$(encode_project_dir "$WS")/$FIXTURE_SESSION.jsonl" "$WS"
echo "OK: isolated store seeded from tests/fixtures/codebuddy/session-basic.jsonl"

# A second project's session proves the exact project boundary; it must never
# appear in a listing scoped to $WS or to provider="all".
OTHER_SESSION="11111111-2222-4333-8444-555555555555"
OTHER_TRANSCRIPT="$ISO_CONFIG_DIR/projects/$(encode_project_dir "$OTHER")/$OTHER_SESSION.jsonl"
mkdir -p "$(dirname "$OTHER_TRANSCRIPT")"
cat >"$OTHER_TRANSCRIPT" <<OTHER_EOF
{"type":"session-meta","id":"other-1","sessionId":"$OTHER_SESSION","timestamp":1797000100000}
{"id":"other-2","timestamp":1797000101000,"type":"message","role":"user","content":[{"type":"input_text","text":"other project session"}],"sessionId":"$OTHER_SESSION","cwd":"$OTHER"}
OTHER_EOF

CALL_HOME="$ISO_HOME"

if [ -n "$RELEASE_PACKAGE" ]; then
    # Released-package arm: the row template and launcher come from the
    # published package, never from this checkout's install scripts. Assert the
    # shipped template's shape, then install it the way a host installer does
    # (absolute launcher at the default user path) so the existing fixture
    # assertions exercise the released bytes.
    RELEASE_ROW="$RELEASE_PACKAGE/.codebuddy-mcp.json"
    [ -f "$RELEASE_ROW" ] || fail "release package has no .codebuddy-mcp.json"
    RELEASE_ROW_HASH="$(sha256sum "$RELEASE_ROW" | awk '{print $1}')"
    node -e '
      const fs = require("node:fs");
      const [rowPath, pkgRoot] = process.argv.slice(1);
      const row = JSON.parse(fs.readFileSync(rowPath, "utf8"))?.mcpServers?.["meta-cc"];
      const bad = [];
      if (!row) bad.push("missing mcpServers.meta-cc row");
      else {
        if (row.type !== "stdio") bad.push("type=" + JSON.stringify(row.type));
        if (row.command !== "node") bad.push("command=" + JSON.stringify(row.command));
        if (row.args?.[0] !== "./scripts/launch-mcp.js") bad.push("args[0]=" + JSON.stringify(row.args?.[0]));
        if (row.env?.META_CC_HOST !== "codebuddy") bad.push("env.META_CC_HOST=" + JSON.stringify(row.env?.META_CC_HOST));
      }
      if (!fs.existsSync(require("node:path").join(pkgRoot, "scripts/launch-mcp.js"))) bad.push("launcher missing from package");
      if (bad.length) { console.error(bad.join("; ")); process.exit(1); }
    ' "$RELEASE_ROW" "$RELEASE_PACKAGE" || fail "the released .codebuddy-mcp.json row has the wrong shape"
    node -e '
      const fs = require("node:fs");
      const path = require("node:path");
      const [rowPath, pkgRoot, outPath] = process.argv.slice(1);
      const row = JSON.parse(fs.readFileSync(rowPath, "utf8")).mcpServers["meta-cc"];
      row.args = [path.join(pkgRoot, "scripts", "launch-mcp.js")];
      fs.writeFileSync(outPath, JSON.stringify({ mcpServers: { "meta-cc": row } }, null, 2) + "\n");
    ' "$RELEASE_ROW" "$RELEASE_PACKAGE" "$ISO_CONFIG" || fail "cannot install the released row"
    node -e '
      const fs = require("node:fs");
      const row = JSON.parse(fs.readFileSync(process.argv[1], "utf8"))?.mcpServers?.["meta-cc"];
      if (!row || row.type !== "stdio" || row.env?.META_CC_HOST !== "codebuddy"
          || !require("node:path").isAbsolute(row.args?.[0] || "")) process.exit(1);
    ' "$ISO_CONFIG" || fail "the released row did not install as stdio + META_CC_HOST=codebuddy"
    echo "OK: released package row is stdio + META_CC_HOST=codebuddy (absolute launcher from the package)"
else
    # Seed the isolated config with an unrelated server and an unknown top-level
    # key so preservation is actually exercised; then install the managed row into
    # the DEFAULT user path CodeBuddy reads ($HOME/.codebuddy/.mcp.json).
    node -e '
      const fs = require("node:fs");
      fs.writeFileSync(process.argv[1], JSON.stringify({
        mcpServers: {
          "unrelated-keep-me": { command: "node", args: ["-e", "0"], disabled: true },
        },
        userSettingThatMustStay: { enabled: true, value: 42 },
      }, null, 2) + "\n");
    ' "$ISO_CONFIG"

    INSTALL="$ROOT/scripts/install/install-codebuddy-mcp.sh"
    UNINSTALL="$ROOT/scripts/install/uninstall-codebuddy-mcp.sh"

    HOME="$ISO_HOME" "$INSTALL" >/dev/null || fail "install-codebuddy-mcp.sh failed"
    HASH_FIRST="$(sha256sum "$ISO_CONFIG" | awk '{print $1}')"
    HOME="$ISO_HOME" "$INSTALL" >/dev/null || fail "install-codebuddy-mcp.sh failed on the second run"
    HASH_SECOND="$(sha256sum "$ISO_CONFIG" | awk '{print $1}')"
    [ "$HASH_FIRST" = "$HASH_SECOND" ] \
        || fail "repeated install was not idempotent ($HASH_FIRST != $HASH_SECOND)"

    node -e '
      const fs = require("node:fs");
      const cfg = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
      const row = cfg.mcpServers && cfg.mcpServers["meta-cc"];
      const bad = [];
      if (!row) bad.push("missing managed meta-cc row");
      else {
        if (row.type !== "stdio") bad.push("type=" + JSON.stringify(row.type));
        if (row.command !== "node") bad.push("command=" + JSON.stringify(row.command));
        if (!Array.isArray(row.args) || !require("node:path").isAbsolute(row.args[0] || "")) bad.push("launcher is not absolute");
        if (row.env?.META_CC_HOST !== "codebuddy") bad.push("env.META_CC_HOST=" + JSON.stringify(row.env?.META_CC_HOST));
      }
      if (!cfg.mcpServers?.["unrelated-keep-me"]) bad.push("unrelated server was dropped");
      if (cfg.userSettingThatMustStay?.value !== 42) bad.push("unknown top-level key was dropped");
      if (bad.length) { console.error(bad.join("; ")); process.exit(1); }
    ' "$ISO_CONFIG" || fail "the installed row or preservation contract is wrong"
    echo "OK: install wrote stdio + META_CC_HOST=codebuddy to \$HOME/.codebuddy/.mcp.json (idempotent, preserved unrelated)"
fi

# 1. Launch the registered row as the host would: config row + row env, cwd=WS.
mkdir -p "$TMP/queries"
call_tool "$ISO_CONFIG" "$WS" '{"name":"query_sessions","args":{"limit":5}}' "$TMP/queries/omitted.json"
node -e '
  const r = JSON.parse(require("node:fs").readFileSync(process.argv[1], "utf8"));
  const data = r.data || [];
  if (!data.length) { console.error("no sessions returned"); process.exit(1); }
  const bad = data.filter((x) => x.provider !== "codebuddy");
  if (bad.length) { console.error("omitted provider did not resolve to codebuddy: " + JSON.stringify(bad.map((x) => x.provider))); process.exit(1); }
  const s = data.find((x) => x.session_id === process.argv[2]);
  if (!s) { console.error("fixture session " + process.argv[2] + " was not listed"); process.exit(1); }
  if (!s.model) { console.error("session model is empty"); process.exit(1); }
  if (!s.title) { console.error("session title is empty"); process.exit(1); }
  if (!(s.aggregate_tokens > 0)) { console.error("session aggregate_tokens is not positive"); process.exit(1); }
  if (s.cwd !== process.argv[3]) { console.error("session cwd " + JSON.stringify(s.cwd) + " != " + process.argv[3]); process.exit(1); }
  console.log(`OK: omitted provider -> codebuddy (${data.length} record(s); ${s.session_id}: model=${s.model}, aggregate_tokens=${s.aggregate_tokens})`);
' "$TMP/queries/omitted.json" "$FIXTURE_SESSION" "$WS" || fail "omitted-provider check failed"

# 2. Explicit provider=codebuddy.
call_tool "$ISO_CONFIG" "$WS" '{"name":"query_sessions","args":{"provider":"codebuddy","limit":50}}' "$TMP/queries/explicit.json"
node -e '
  const r = JSON.parse(require("node:fs").readFileSync(process.argv[1], "utf8"));
  const data = r.data || [];
  if (!data.length) { console.error("provider=codebuddy returned no records"); process.exit(1); }
  const bad = data.filter((x) => x.provider !== "codebuddy");
  if (bad.length) { console.error("provider=codebuddy returned other providers"); process.exit(1); }
  if (data.length !== 1) { console.error("expected exactly the fixture session, got " + data.length); process.exit(1); }
  console.log(`OK: provider=codebuddy returned ${data.length} record(s)`);
' "$TMP/queries/explicit.json" || fail "explicit codebuddy provider check failed"

# 3. provider=all includes codebuddy and no other project's session.
call_tool "$ISO_CONFIG" "$WS" '{"name":"query_sessions","args":{"provider":"all","limit":400}}' "$TMP/queries/all.json"
node -e '
  const r = JSON.parse(require("node:fs").readFileSync(process.argv[1], "utf8"));
  const data = r.data || [];
  const providers = [...new Set(data.map((x) => x.provider))].sort();
  if (!providers.includes("codebuddy")) { console.error("provider=all did not include codebuddy; saw " + JSON.stringify(providers)); process.exit(1); }
  if (data.some((x) => x.session_id === process.argv[2])) { console.error("provider=all leaked a session from another project"); process.exit(1); }
  console.log(`OK: provider=all included codebuddy (providers: ${providers.join(", ")}; no other-project session)`);
' "$TMP/queries/all.json" "$OTHER_SESSION" || fail "provider=all check failed"

# 4. Read the session: user turns, then a linked tool_use/tool_result pair.
SID="$SESSION"
[ -n "$SID" ] || SID="$FIXTURE_SESSION"
call_tool "$ISO_CONFIG" "$WS" "$(node -e 'process.stdout.write(JSON.stringify({name:"query_session_content",args:{provider:"codebuddy",role:"user",session_id:process.argv[1],limit:5}}))' "$SID")" "$TMP/queries/user.json"
node -e '
  const r = JSON.parse(require("node:fs").readFileSync(process.argv[1], "utf8"));
  const data = r.data || [];
  if (data.length < 2) { console.error("expected >= 2 user turns, got " + data.length); process.exit(1); }
  if (!data.every((x) => x.session_id === process.argv[2])) { console.error("content query mixed sessions"); process.exit(1); }
  console.log(`OK: read ${data.length} user turn(s) from session ${process.argv[2]}`);
' "$TMP/queries/user.json" "$SID" || fail "session read failed"

call_tool "$ISO_CONFIG" "$WS" "$(node -e 'process.stdout.write(JSON.stringify({name:"query_session_content",args:{provider:"codebuddy",role:"tool",block_type:"tool_use",session_id:process.argv[1],limit:1}}))' "$SID")" "$TMP/queries/use.json"
call_tool "$ISO_CONFIG" "$WS" "$(node -e 'process.stdout.write(JSON.stringify({name:"query_session_content",args:{provider:"codebuddy",role:"tool",block_type:"tool_result",session_id:process.argv[1],limit:1}}))' "$SID")" "$TMP/queries/result.json"
node -e '
  const fs = require("node:fs");
  const use = JSON.parse(fs.readFileSync(process.argv[1], "utf8")).data?.[0];
  const res = JSON.parse(fs.readFileSync(process.argv[2], "utf8")).data?.[0];
  if (!use || use.type !== "tool_use") { console.error("expected a tool_use record"); process.exit(1); }
  if (!use.name) { console.error("tool_use record has no tool name"); process.exit(1); }
  if (!res || res.type !== "tool_result") { console.error("expected a tool_result record"); process.exit(1); }
  if (use.id && res.tool_use_id && use.id !== res.tool_use_id) {
    console.error(`tool result ${res.tool_use_id} does not reference tool call ${use.id}`); process.exit(1);
  }
  console.log(`OK: linked tool_use=${use.name} -> tool_result status=${res.status ?? "n/a"} (contents not printed)`);
' "$TMP/queries/use.json" "$TMP/queries/result.json" \
    || fail "the tool-call read did not produce a linked tool_use/tool_result pair"

# 5. Token/model metadata is visible through the provider-aware signals path.
call_tool "$ISO_CONFIG" "$WS" "$(node -e 'process.stdout.write(JSON.stringify({name:"query_session_signals",args:{provider:"codebuddy",type:"tokens",session_id:process.argv[1]}}))' "$SID")" "$TMP/queries/tokens.json"
node -e '
  const r = JSON.parse(require("node:fs").readFileSync(process.argv[1], "utf8"));
  const data = r.data || [];
  if (!data.length) { console.error("tokens signal returned no records"); process.exit(1); }
  const withModel = data.filter((x) => x.message && x.message.model);
  if (!withModel.length) { console.error("no token record carries message.model"); process.exit(1); }
  const withUsage = withModel.filter((x) => x.message.usage && x.message.usage.input_tokens > 0);
  if (!withUsage.length) { console.error("no token record carries message.usage.input_tokens"); process.exit(1); }
  console.log(`OK: token/model metadata visible (${withUsage.length} usage record(s), model=${withUsage[0].message.model}; values not printed)`);
' "$TMP/queries/tokens.json" || fail "token/model signal check failed"

# 6. Project boundary: an explicit working_dir selects only that project.
call_tool "$ISO_CONFIG" "$WS" "$(node -e 'process.stdout.write(JSON.stringify({name:"query_sessions",args:{provider:"codebuddy",working_dir:process.argv[1],limit:5}}))' "$OTHER")" "$TMP/queries/other.json"
node -e '
  const r = JSON.parse(require("node:fs").readFileSync(process.argv[1], "utf8"));
  const data = r.data || [];
  if (data.length !== 1 || data[0].session_id !== process.argv[2]) {
    console.error("working_dir boundary did not isolate the other project: " + JSON.stringify(data.map((x) => x.session_id)));
    process.exit(1);
  }
  console.log("OK: working_dir boundary isolated the other project session");
' "$TMP/queries/other.json" "$OTHER_SESSION" || fail "project-boundary check failed"

# 7. Uninstall: only the managed row is removed. The release arm never ran an
# installer, so it instead proves the shipped package row is byte-unchanged.
if [ -n "$RELEASE_PACKAGE" ]; then
    [ "$(sha256sum "$RELEASE_ROW" | awk '{print $1}')" = "$RELEASE_ROW_HASH" ] \
        || fail "the released .codebuddy-mcp.json row changed during the probe"
    echo "OK: released package row left byte-identical"
else
    HOME="$ISO_HOME" "$UNINSTALL" >/dev/null || fail "uninstall-codebuddy-mcp.sh failed"
    node -e '
      const fs = require("node:fs");
      const cfg = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
      const bad = [];
      if (cfg.mcpServers && cfg.mcpServers["meta-cc"]) bad.push("managed row survived uninstall");
      if (!cfg.mcpServers?.["unrelated-keep-me"]) bad.push("unrelated server was removed");
      if (cfg.userSettingThatMustStay?.value !== 42) bad.push("unknown top-level key was removed");
      if (bad.length) { console.error(bad.join("; ")); process.exit(1); }
    ' "$ISO_CONFIG" || fail "uninstall removed more than the managed row"
    echo "OK: uninstall removed only the managed row"
fi

if [ -n "$RELEASE_PACKAGE" ]; then
    echo "PASS: codebuddy released-package e2e"
else
    echo "PASS: codebuddy isolated-\$HOME e2e"
fi

# ===========================================================================
# Live arm (opt-in): the real CodeBuddy host + a real history read.
# ===========================================================================
if [ "$MODE" != "live" ]; then
    echo "codebuddy-e2e: live arm not requested (pass --live or set META_CC_CODEBUDDY_LIVE_TEST=1)"
    exit 0
fi

echo
echo "== live arm (real CodeBuddy host) =="

command -v codebuddy >/dev/null 2>&1 \
    || missing "the codebuddy CLI is required for the live arm (install CodeBuddy and log in)"
[ -d "$CWD_ARG" ] || fail "live: --cwd is not a directory: $CWD_ARG"
CWD_ARG="$(cd "$CWD_ARG" && pwd -P)"

LIVE_LOG="$TMP/codebuddy-live.log"
META_CC_MCP_BINARY="$BIN" bash "$ROOT/scripts/install/test-codebuddy-mcp.sh" --live >"$LIVE_LOG" 2>&1
LIVE_RC=$?
if [ "$LIVE_RC" -ne 0 ]; then tail -n 80 "$LIVE_LOG" >&2; fail "scripts/install/test-codebuddy-mcp.sh --live exited $LIVE_RC"; fi

while IFS= read -r marker; do
    grep -qF -- "$marker" "$LIVE_LOG" || fail "live: missing assertion: $marker"
    echo "$marker"
done <<'MARKERS'
OK: CodeBuddy spawned the registered server with META_CC_HOST=codebuddy
OK: CodeBuddy completed initialize + tools/list + tools/call
OK: CodeBuddy discovered and called the real meta-cc query_sessions tool over stdio
MARKERS

# Read-only query against the REAL store, through the same registered-row
# contract (absolute launcher, META_CC_HOST=codebuddy) but with the real HOME.
LIVE_CFG="$TMP/live-config.json"
"$INSTALL" --config "$LIVE_CFG" >/dev/null || fail "live: staging the managed row failed"
CALL_HOME="$REAL_HOME"
call_tool "$LIVE_CFG" "$CWD_ARG" '{"name":"query_sessions","args":{"provider":"codebuddy","limit":5}}' "$TMP/queries/live.json"
node -e '
  const r = JSON.parse(require("node:fs").readFileSync(process.argv[1], "utf8"));
  const data = r.data || [];
  if (!data.length) { console.error("no CodeBuddy sessions under the query boundary"); process.exit(1); }
  const bad = data.filter((x) => x.provider !== "codebuddy");
  if (bad.length) { console.error("provider=codebuddy returned other providers"); process.exit(1); }
  console.log(`OK: live: listed ${data.length} real CodeBuddy session(s) under the project boundary`);
' "$TMP/queries/live.json" || fail "live: no real CodeBuddy session was listed under $CWD_ARG (pass --cwd)"

LIVE_SID="$SESSION"
[ -n "$LIVE_SID" ] || LIVE_SID="$(json_expr "$TMP/queries/live.json" 'r.data[0].session_id')"
call_tool "$LIVE_CFG" "$CWD_ARG" "$(node -e 'process.stdout.write(JSON.stringify({name:"query_session_content",args:{provider:"codebuddy",role:"user",session_id:process.argv[1],limit:3}}))' "$LIVE_SID")" "$TMP/queries/live-content.json"
node -e '
  const r = JSON.parse(require("node:fs").readFileSync(process.argv[1], "utf8"));
  const data = r.data || [];
  if (!data.length) { console.error("real session " + process.argv[2] + " returned no user turns"); process.exit(1); }
  console.log(`OK: live: read ${data.length} user turn(s) from real session ${process.argv[2]} (contents not printed)`);
' "$TMP/queries/live-content.json" "$LIVE_SID" || fail "live: reading a real CodeBuddy session failed"

echo "PASS: codebuddy live acceptance"
