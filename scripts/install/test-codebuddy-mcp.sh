#!/usr/bin/env bash
#
# test-codebuddy-mcp.sh - verify the meta-cc CodeBuddy MCP registration.
#
# Default arms run entirely against throwaway configs (no write to the real
# user configuration) and assert:
#   * install writes a managed row (type=stdio, command=node,
#     env.META_CC_HOST=codebuddy, absolute launcher) and is idempotent;
#   * unrelated servers, unknown top-level keys, and extra fields on the managed
#     row survive install/uninstall;
#   * uninstall removes only the managed row (and its disabledMcpServers entry);
#   * a same-named foreign entry is refused until --force (backup written);
#   * malformed JSON exits 2 and a missing launcher exits 4;
#   * the packaged plugin-src/.codebuddy-mcp.json pins the same host marker;
#   * launcher startup diagnostics go to stderr, never stdout (stdout stays
#     JSON-RPC / the documented --dry-run plan line);
#   * launch-mcp.js resolves a version from .codebuddy-plugin/plugin.json.
#
# --live runs a real CodeBuddy session (CLI required) against a throwaway config
# through `--strict-mcp-config --mcp-config`, asserts the spawned server received
# META_CC_HOST=codebuddy and completed initialize + tools/list + tools/call, and
# performs a read-only tools/call over the same configured row. When
# META_CC_MCP_BINARY points at a meta-cc MCP binary it also registers the real
# launcher and asserts CodeBuddy lists and calls the real query_sessions tool.
#
# Usage:
#   ./scripts/install/test-codebuddy-mcp.sh [--config PATH] [--name NAME] [--json] [--live]
#
# Environment:
#   META_CC_MCP_BINARY            optional real meta-cc binary for --live
#   META_CC_CODEBUDDY_MODEL       --live model (default hy4flash-free)
#   META_CC_CODEBUDDY_LIVE_TIMEOUT  --live session budget in seconds (default 240)
#
# Exit codes: 0 pass, 1 usage, 4 codebuddy CLI missing (--live),
#             5 verification failed.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
ENGINE="$SCRIPT_DIR/codebuddy-mcp-config.js"
INSTALL="$SCRIPT_DIR/install-codebuddy-mcp.sh"
UNINSTALL="$SCRIPT_DIR/uninstall-codebuddy-mcp.sh"
LAUNCHER="$ROOT/plugin-src/scripts/launch-mcp.js"
LIVE=0
JSON=0
CHECK_CONFIG=""
NAME="meta-cc"
BASE=""

usage() {
    sed -n '3,36p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
    exit 1
}

need_value() {
    [ "$#" -ge 2 ] || { echo "test-codebuddy-mcp: $1 requires a value" >&2; exit 1; }
}

while [ "$#" -gt 0 ]; do
    case "$1" in
        --config)   need_value "$@"; CHECK_CONFIG="$2"; shift 2 ;;
        --name)     need_value "$@"; NAME="$2"; shift 2 ;;
        --json)     JSON=1; shift ;;
        --live)     LIVE=1; shift ;;
        -h|--help)  usage ;;
        *)          echo "test-codebuddy-mcp: unknown argument: $1" >&2; usage ;;
    esac
done

fail() { echo "FAIL: $*" >&2; exit 5; }
ok() { echo "OK: $*"; }

cleanup() {
    local rc=$?
    [ -n "$BASE" ] || return 0
    if [ "$rc" -ne 0 ]; then
        echo "artifacts kept for diagnosis: $BASE" >&2
        return 0
    fi
    rm -rf "$BASE"
}
trap cleanup EXIT

command -v node >/dev/null 2>&1 || fail "node is not on PATH"
node --check "$ENGINE"
node --check "$LAUNCHER"

BASE="$(mktemp -d "${TMPDIR:-/tmp}/meta-cc-codebuddy-test.XXXXXX")"
SEED="$BASE/seed.json"
CFG="$BASE/config.json"

cat >"$SEED" <<'JSON'
{
  "mcpServers": {
    "other": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "other@1.0.0"],
      "env": { "KEEP": "1", "NESTED": { "x": 1 } }
    }
  },
  "disabledMcpServers": ["other", "meta-cc"],
  "customTopKey": { "nested": [1, 2, 3] },
  "anotherKey": "keep-me"
}
JSON
if [ -n "$CHECK_CONFIG" ]; then
    cp "$CHECK_CONFIG" "$CFG"
else
    cp "$SEED" "$CFG"
fi

row_check() {
    node -e '
      const fs = require("node:fs");
      const path = require("node:path");
      const [cfgPath, name, wantLauncher, wantEnv] = process.argv.slice(1);
      const cfg = JSON.parse(fs.readFileSync(cfgPath, "utf8"));
      const row = cfg.mcpServers && cfg.mcpServers[name];
      const bad = [];
      if (!row) bad.push("no mcpServers." + name);
      else {
        if (row.type !== "stdio") bad.push("type=" + JSON.stringify(row.type));
        if (row.command !== "node") bad.push("command=" + JSON.stringify(row.command));
        if (!Array.isArray(row.args) || row.args.length !== 1) bad.push("args=" + JSON.stringify(row.args));
        else {
          if (!path.isAbsolute(row.args[0])) bad.push("launcher is not absolute: " + row.args[0]);
          if (wantLauncher && path.resolve(row.args[0]) !== path.resolve(wantLauncher)) bad.push("launcher=" + row.args[0]);
        }
        if (!row.env || row.env.META_CC_HOST !== wantEnv) bad.push("env.META_CC_HOST=" + JSON.stringify(row.env && row.env.META_CC_HOST));
      }
      if (bad.length) { console.error(bad.join("; ")); process.exit(1); }
    ' "$CFG" "$NAME" "$LAUNCHER" "codebuddy" || fail "managed row is wrong in $CFG"
}

# 1. install: managed row + preservation.
"$INSTALL" --config "$CFG" --name "$NAME" >/dev/null
row_check
node -e '
  const fs = require("node:fs");
  const [cfgPath, seedPath] = process.argv.slice(1);
  const cfg = JSON.parse(fs.readFileSync(cfgPath, "utf8"));
  const seed = JSON.parse(fs.readFileSync(seedPath, "utf8"));
  const same = (a, b) => JSON.stringify(a) === JSON.stringify(b);
  const bad = [];
  if (!same(cfg.mcpServers.other, seed.mcpServers.other)) bad.push("unrelated server changed");
  if (!same(cfg.customTopKey, seed.customTopKey)) bad.push("customTopKey changed");
  if (cfg.anotherKey !== seed.anotherKey) bad.push("anotherKey changed");
  if (!Array.isArray(cfg.disabledMcpServers) || !cfg.disabledMcpServers.includes("other")) bad.push("disabledMcpServers lost other");
  if (cfg.disabledMcpServers && cfg.disabledMcpServers.includes("meta-cc")) bad.push("meta-cc still disabled");
  if (bad.length) { console.error(bad.join("; ")); process.exit(1); }
' "$CFG" "$SEED" || fail "install did not preserve unrelated config"
ok "install writes env.META_CC_HOST=codebuddy and preserves unrelated servers/keys"

# 2. idempotent reinstall (byte-identical).
before="$(sha256sum "$CFG" | cut -d' ' -f1)"
"$INSTALL" --config "$CFG" --name "$NAME" --json >"$BASE/reinstall.json"
after="$(sha256sum "$CFG" | cut -d' ' -f1)"
[ "$before" = "$after" ] || fail "reinstall rewrote an up-to-date config"
node -e '
  const fs = require("node:fs");
  const p = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
  if (p.changed !== false) { console.error("changed=" + p.changed); process.exit(1); }
' "$BASE/reinstall.json" || fail "reinstall did not report changed=false"
node "$ENGINE" --action check --config "$CFG" --name "$NAME" >/dev/null || fail "engine check failed after install"
ok "reinstall is a no-op and check passes"

# 3. uninstall: only the managed row (and its disabled entry) is removed.
"$UNINSTALL" --config "$CFG" --name "$NAME" >/dev/null
node -e '
  const fs = require("node:fs");
  const [cfgPath, seedPath, name] = process.argv.slice(1);
  const cfg = JSON.parse(fs.readFileSync(cfgPath, "utf8"));
  const seed = JSON.parse(fs.readFileSync(seedPath, "utf8"));
  const same = (a, b) => JSON.stringify(a) === JSON.stringify(b);
  const bad = [];
  if (cfg.mcpServers && cfg.mcpServers[name]) bad.push("managed row was not removed");
  if (!same(cfg.mcpServers.other, seed.mcpServers.other)) bad.push("unrelated server changed");
  if (!same(cfg.customTopKey, seed.customTopKey)) bad.push("customTopKey changed");
  if (cfg.anotherKey !== seed.anotherKey) bad.push("anotherKey changed");
  if (!Array.isArray(cfg.disabledMcpServers) || !cfg.disabledMcpServers.includes("other")) bad.push("disabledMcpServers lost other");
  if (bad.length) { console.error(bad.join("; ")); process.exit(1); }
' "$CFG" "$SEED" "$NAME" || fail "uninstall touched more than the managed row"
"$UNINSTALL" --config "$CFG" --name "$NAME" --json >"$BASE/uninstall.json"
node -e '
  const fs = require("node:fs");
  const p = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
  if (p.changed !== false) { console.error("changed=" + p.changed); process.exit(1); }
' "$BASE/uninstall.json" || fail "uninstall was not idempotent"
ok "uninstall removes only the managed row and is idempotent"

# 4. a foreign same-named entry is refused without --force.
FOREIGN="$BASE/foreign.json"
cat >"$FOREIGN" <<'JSON'
{
  "mcpServers": {
    "meta-cc": {
      "type": "stdio",
      "command": "node",
      "args": ["/usr/local/bin/not-ours.js"],
      "env": { "META_CC_HOST": "claude" },
      "note": "user-owned"
    }
  }
}
JSON
set +e
"$INSTALL" --config "$FOREIGN" --name "$NAME" >"$BASE/foreign.out" 2>&1
rc=$?
set -e
[ "$rc" -eq 3 ] || fail "foreign entry was not refused (exit $rc)"
"$INSTALL" --config "$FOREIGN" --name "$NAME" --force >/dev/null || fail "--force install failed"
row_check_foreign="$(node -e '
  const fs = require("node:fs");
  const cfg = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
  const row = cfg.mcpServers["meta-cc"];
  process.stdout.write(String(row.note === "user-owned" && row.env.META_CC_HOST === "codebuddy"));
' "$FOREIGN")"
[ "$row_check_foreign" = "true" ] || fail "--force replace lost the user's extra row fields"
ls "$FOREIGN".meta-cc-backup-* >/dev/null 2>&1 || fail "--force replace wrote no backup"
ok "foreign entry refused without --force; --force replaces with a backup and keeps extra fields"

# 5. bad config / missing launcher.
printf '{not json' >"$BASE/bad.json"
set +e
"$INSTALL" --config "$BASE/bad.json" --name "$NAME" >/dev/null 2>&1
rc=$?
set -e
[ "$rc" -eq 2 ] || fail "invalid JSON should exit 2, got $rc"
set +e
"$INSTALL" --config "$BASE/missing-launcher.json" --name "$NAME" --launcher "$BASE/nope.js" >/dev/null 2>&1
rc=$?
set -e
[ "$rc" -eq 4 ] || fail "missing launcher should exit 4, got $rc"
ok "malformed config exits 2; missing launcher exits 4"

# 6. packaged template pins the same contract.
node -e '
  const fs = require("node:fs");
  const path = require("node:path");
  const root = process.argv[1];
  const cfg = JSON.parse(fs.readFileSync(path.join(root, "plugin-src/.codebuddy-mcp.json"), "utf8"));
  const row = cfg.mcpServers && cfg.mcpServers["meta-cc"];
  const bad = [];
  if (!row) bad.push("no mcpServers.meta-cc");
  else {
    if (row.type !== "stdio") bad.push("type=" + JSON.stringify(row.type));
    if (!row.env || row.env.META_CC_HOST !== "codebuddy") bad.push("META_CC_HOST is not codebuddy");
    if (!Array.isArray(row.args) || row.args[0] !== "./scripts/launch-mcp.js") bad.push("args=" + JSON.stringify(row.args));
    if (!fs.existsSync(path.join(root, "plugin-src", "scripts", "launch-mcp.js"))) bad.push("launcher missing");
  }
  if (bad.length) { console.error(bad.join("; ")); process.exit(1); }
' "$ROOT" || fail "plugin-src/.codebuddy-mcp.json does not pin META_CC_HOST=codebuddy"
ok "packaged .codebuddy-mcp.json pins META_CC_HOST=codebuddy"

# 7. launcher diagnostics never land on stdout.
DRY="$(env -u META_CC_MCP_BINARY META_CC_MCP_LAUNCHER_DRY_RUN=1 META_CC_MCP_FORCE_OS=linux META_CC_MCP_FORCE_ARCH=x64 \
    CLAUDE_PLUGIN_ROOT="$ROOT/plugin-src" node "$LAUNCHER" 2>"$BASE/dry.err")"
printf '%s' "$DRY" | node -e '
  let body = "";
  process.stdin.on("data", (d) => { body += d; });
  process.stdin.on("end", () => {
    const lines = body.split("\n").filter((l) => l.trim());
    if (lines.length !== 1) { console.error("dry-run emitted " + lines.length + " lines"); process.exit(1); }
    try { JSON.parse(lines[0]); } catch { console.error("dry-run stdout is not one JSON plan line"); process.exit(1); }
  });
' || fail "launcher dry-run stdout is not exactly one JSON line"
[ -s "$BASE/dry.err" ] && fail "launcher dry-run wrote to stderr"

set +e
META_CC_MCP_BINARY="$BASE/does-not-exist" node "$LAUNCHER" >"$BASE/err.out" 2>"$BASE/err.err"
rc=$?
set -e
[ "$rc" -eq 2 ] || fail "missing META_CC_MCP_BINARY should exit 2, got $rc"
[ -s "$BASE/err.out" ] && fail "launcher wrote an error to stdout"
grep -q 'meta-cc launcher:' "$BASE/err.err" || fail "launcher error did not go to stderr"

set +e
env -u META_CC_MCP_BINARY META_CC_MCP_FORCE_OS=plan9 META_CC_MCP_FORCE_ARCH=sparc node "$LAUNCHER" >"$BASE/os.out" 2>"$BASE/os.err"
rc=$?
set -e
[ "$rc" -eq 2 ] || fail "unsupported platform should exit 2, got $rc"
[ -s "$BASE/os.out" ] && fail "unsupported-platform diagnostic landed on stdout"

FAKE="$BASE/fake-mcp.js"
cat >"$FAKE" <<'EOF'
#!/usr/bin/env node
process.stdout.write('{"jsonrpc":"2.0","id":1,"result":{"ok":true}}\n');
process.stderr.write('fake-mcp diagnostic\n');
EOF
chmod +x "$FAKE"
META_CC_MCP_BINARY="$FAKE" node "$LAUNCHER" >"$BASE/fake.out" 2>"$BASE/fake.err"
node -e '
  const fs = require("node:fs");
  const lines = fs.readFileSync(process.argv[1], "utf8").split("\n").filter((l) => l.trim());
  if (lines.length !== 1) { console.error("stdout lines=" + lines.length); process.exit(1); }
  JSON.parse(lines[0]);
' "$BASE/fake.out" || fail "launcher added non-JSON output beside the server's stdout"
grep -q 'fake-mcp diagnostic' "$BASE/fake.err" || fail "launcher swallowed the server's stderr diagnostic"
ok "launcher keeps stdout JSON-RPC-only; startup diagnostics go to stderr"

# 8. version fallback includes .codebuddy-plugin/plugin.json.
mkdir -p "$BASE/plug/.codebuddy-plugin"
printf '{"version":"9.9.9"}\n' >"$BASE/plug/.codebuddy-plugin/plugin.json"
PLAN="$(env -u META_CC_MCP_BINARY CLAUDE_PLUGIN_ROOT="$BASE/plug" META_CC_MCP_LAUNCHER_DRY_RUN=1 \
    META_CC_MCP_FORCE_OS=linux META_CC_MCP_FORCE_ARCH=x64 node "$LAUNCHER")"
printf '%s' "$PLAN" | node -e '
  let body = "";
  process.stdin.on("data", (d) => { body += d; });
  process.stdin.on("end", () => {
    try { if (JSON.parse(body).version !== "9.9.9") process.exit(1); } catch { process.exit(1); }
  });
' || fail "launch-mcp.js did not read the version from .codebuddy-plugin/plugin.json"
ok "launch-mcp.js resolves .codebuddy-plugin/plugin.json"

if [ -n "$CHECK_CONFIG" ]; then
    node "$ENGINE" --action check --config "$CHECK_CONFIG" --name "$NAME" >/dev/null ||
        fail "$CHECK_CONFIG does not hold a managed $NAME row"
    ok "$CHECK_CONFIG holds a managed $NAME row"
fi

if [ "$JSON" -eq 1 ]; then
    printf '{"ok":true,"live":%s}\n' "$([ "$LIVE" -eq 1 ] && echo true || echo false)"
fi

# ---------------------------------------------------------------------------
# --live: real CodeBuddy host (throwaway config, --strict-mcp-config).
# ---------------------------------------------------------------------------
if [ "$LIVE" -eq 0 ]; then
    ok "default arms passed (run with --live for a real CodeBuddy session)"
    exit 0
fi

command -v codebuddy >/dev/null 2>&1 || fail "--live requires the CodeBuddy CLI on PATH"
LIVE_TIMEOUT="${META_CC_CODEBUDDY_LIVE_TIMEOUT:-240}"
MODEL="${META_CC_CODEBUDDY_MODEL:-hy4flash-free}"
# Keep the host's built-in file/terminal/web/task tools out of the way so the
# session can only exercise the MCP server under test. (`--tools ""` disables
# MCP tools too on CodeBuddy 2.191, so deny the built-ins instead.)
LIVE_DENY_TOOLS="Bash,Read,Write,Edit,MultiEdit,Glob,Grep,WebFetch,WebSearch,Task,NotebookEdit,TodoWrite,KillShell,BashOutput"
LIVE="$BASE/live"
mkdir -p "$LIVE/workspace"
PROBE_NAME="cbprobe$$"
PROBE="$LIVE/probe.mjs"
SPAWN="$LIVE/spawn.json"
INBOUND="$LIVE/inbound.jsonl"

sed -e "s|__SPAWN__|$SPAWN|g" -e "s|__INBOUND__|$INBOUND|g" >"$PROBE" <<'PROBE'
import fs from "node:fs";
import readline from "node:readline";
const keep = (k) => k.startsWith("META_CC_") || ["PWD", "HOME", "PATH"].includes(k);
fs.writeFileSync("__SPAWN__", JSON.stringify({
  argv: process.argv.slice(1),
  cwd: process.cwd(),
  env: Object.fromEntries(Object.entries(process.env).filter(([k]) => keep(k)).sort()),
}, null, 2) + "\n");
const rl = readline.createInterface({ input: process.stdin });
rl.on("line", (line) => {
  fs.appendFileSync("__INBOUND__", line + "\n");
  let m; try { m = JSON.parse(line); } catch { return; }
  const id = m.id; const send = (o) => process.stdout.write(JSON.stringify(o) + "\n");
  if (m.method === "initialize") send({ jsonrpc: "2.0", id, result: { protocolVersion: m.params?.protocolVersion ?? "2024-11-05", capabilities: { tools: {} }, serverInfo: { name: "meta-cc-codebuddy-probe", version: "0.0.1" } } });
  else if (m.method === "tools/list") send({ jsonrpc: "2.0", id, result: { tools: [{ name: "probe_echo", description: "echo back msg", inputSchema: { type: "object", properties: { msg: { type: "string" } }, required: ["msg"] } }] } });
  else if (m.method === "tools/call") send({ jsonrpc: "2.0", id, result: { content: [{ type: "text", text: "probe:" + (m.params?.arguments?.msg ?? "") }] } });
  else if (id !== undefined) send({ jsonrpc: "2.0", id, error: { code: -32601, message: "Method not found" } });
});
PROBE

PROBE_CFG="$LIVE/probe-config.json"
"$INSTALL" --config "$PROBE_CFG" --name "$PROBE_NAME" --launcher "$PROBE" >/dev/null
(
    cd "$LIVE/workspace" &&
    timeout "$LIVE_TIMEOUT" codebuddy --strict-mcp-config --mcp-config "$PROBE_CFG" \
        --model "$MODEL" --permission-mode bypassPermissions \
        --disallowedTools "$LIVE_DENY_TOOLS" \
        -p "Call the probe_echo tool with msg set to contract-ok, then reply with the exact tool output." \
        --output-format json
) >"$LIVE/session.out" 2>"$LIVE/session.err" || true

[ -f "$SPAWN" ] || fail "CodeBuddy did not spawn the registered probe server (see $LIVE/session.err)"
node -e '
  const fs = require("node:fs");
  const rec = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
  if (rec.env.META_CC_HOST !== "codebuddy") {
    console.error("spawned env META_CC_HOST=" + JSON.stringify(rec.env.META_CC_HOST));
    process.exit(1);
  }
' "$SPAWN" || fail "CodeBuddy spawned the server without META_CC_HOST=codebuddy"
ok "CodeBuddy spawned the registered server with META_CC_HOST=codebuddy"

[ -f "$INBOUND" ] || fail "no JSON-RPC traffic reached the probe"
grep -q '"method":"initialize"' "$INBOUND" || fail "CodeBuddy never sent initialize"
grep -q '"method":"tools/list"' "$INBOUND" || fail "CodeBuddy never sent tools/list"
grep -q '"method":"tools/call"' "$INBOUND" || fail "CodeBuddy never called the probe tool (tools/call absent)"
ok "CodeBuddy completed initialize + tools/list + tools/call"

DIRECT="$(printf '%s\n' \
    '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"meta-cc-live-check","version":"1"}}}' \
    '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}' \
    '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"probe_echo","arguments":{"msg":"contract-ok"}}}' \
    | node "$PROBE")"
case "$DIRECT" in
    *probe:contract-ok*) ok "read-only tools/call over the configured row returned probe:contract-ok" ;;
    *) fail "read-only tools/call over the configured row failed" ;;
esac

if [ -n "${META_CC_MCP_BINARY:-}" ] && [ -x "${META_CC_MCP_BINARY}" ]; then
    REAL_NAME="cbreal$$"
    TEE="$LIVE/tee.mjs"
    REAL_SPAWN="$LIVE/real-spawn.json"
    REAL_IN="$LIVE/real-in.jsonl"
    REAL_OUT="$LIVE/real-out.jsonl"
    REAL_ERR="$LIVE/real-err.log"
    sed -e "s|__LAUNCHER__|$LAUNCHER|g" -e "s|__IN__|$REAL_IN|g" -e "s|__OUT__|$REAL_OUT|g" \
        -e "s|__ERR__|$REAL_ERR|g" -e "s|__SPAWN__|$REAL_SPAWN|g" >"$TEE" <<'TEE'
import fs from "node:fs";
import { spawn } from "node:child_process";
const keep = (k) => k.startsWith("META_CC_") || ["PWD", "HOME", "PATH"].includes(k);
fs.writeFileSync("__SPAWN__", JSON.stringify({
  cwd: process.cwd(),
  env: Object.fromEntries(Object.entries(process.env).filter(([k]) => keep(k)).sort()),
}, null, 2) + "\n");
const child = spawn(process.execPath, ["__LAUNCHER__"], { stdio: ["pipe", "pipe", "pipe"] });
process.stdin.on("data", (d) => { fs.appendFileSync("__IN__", d); child.stdin.write(d); });
process.stdin.on("end", () => child.stdin.end());
child.stdout.on("data", (d) => { fs.appendFileSync("__OUT__", d); process.stdout.write(d); });
child.stderr.on("data", (d) => fs.appendFileSync("__ERR__", d));
child.on("exit", (code) => process.exit(code ?? 1));
TEE
    REAL_CFG="$LIVE/real-config.json"
    "$INSTALL" --config "$REAL_CFG" --name "$REAL_NAME" --launcher "$TEE" >/dev/null
    (
        cd "$LIVE/workspace" &&
        META_CC_MCP_BINARY="$META_CC_MCP_BINARY" timeout "$LIVE_TIMEOUT" codebuddy \
            --strict-mcp-config --mcp-config "$REAL_CFG" \
            --model "$MODEL" --permission-mode bypassPermissions \
            --disallowedTools "$LIVE_DENY_TOOLS" \
            -p "Use the query_sessions tool with arguments {\"limit\":1}, then reply with the provider value you received." \
            --output-format json
    ) >"$LIVE/real-session.out" 2>"$LIVE/real-session.err" || true

    [ -f "$REAL_SPAWN" ] || fail "CodeBuddy did not spawn the real meta-cc launcher"
    node -e '
      const fs = require("node:fs");
      const rec = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
      if (rec.env.META_CC_HOST !== "codebuddy") {
        console.error("real row env META_CC_HOST=" + JSON.stringify(rec.env.META_CC_HOST));
        process.exit(1);
      }
    ' "$REAL_SPAWN" || fail "the real meta-cc row did not receive META_CC_HOST=codebuddy"
    grep -q '"method":"initialize"' "$REAL_IN" || fail "CodeBuddy did not initialize the real meta-cc server"
    grep -q '"method":"tools/list"' "$REAL_IN" || fail "CodeBuddy did not list the real meta-cc tools"
    grep -q 'query_sessions' "$REAL_IN" || fail "the real meta-cc tools/list did not advertise query_sessions"
    grep -q '"method":"tools/call"' "$REAL_IN" || fail "CodeBuddy never called a real meta-cc tool"
    node -e '
      const fs = require("node:fs");
      const lines = fs.readFileSync(process.argv[1], "utf8").split("\n").filter((l) => l.trim());
      if (!lines.length) { console.error("no outbound lines"); process.exit(1); }
      for (const line of lines) {
        try { JSON.parse(line); } catch { console.error("non-JSON line on the JSON-RPC channel: " + line.slice(0, 160)); process.exit(1); }
      }
    ' "$REAL_OUT" || fail "the real meta-cc server wrote a non-JSON line to stdout"
    ok "CodeBuddy discovered and called the real meta-cc query_sessions tool over stdio"
else
    echo "SKIP: real meta-cc arm (set META_CC_MCP_BINARY to a built meta-cc-mcp binary)"
fi
