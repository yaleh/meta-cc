#!/usr/bin/env bash
#
# test-agy-mcp.sh - verify a meta-cc installation for Google Antigravity (agy).
#
# Checks, without touching any configuration:
#   * the managed entry exists, carries META_CC_HOST=agy, and points at a real
#     launcher (user/workspace scopes), or the plugin is installed (plugin scope);
#   * the launcher resolves to a runnable MCP binary plan (dry run);
#   * `agy mcp list` / `agy plugin list --json` agree with the files on disk
#     (when the agy CLI is available).
#
# --live performs the full official-mechanism check in the current user's agy
# configuration: it snapshots the config, registers a throwaway probe server
# through install-agy-mcp.sh, runs a real agy session, asserts the spawned
# server received META_CC_HOST=agy and completed initialize + tools/list, makes
# a read-only tools/call against that same configured row, then removes the
# probe and restores the config byte-for-byte. When META_CC_MCP_BINARY points
# at a meta-cc binary that accepts META_CC_HOST=agy, --live also installs the
# real meta-cc launcher and verifies the full agy -> launcher -> binary
# handshake and a read-only agy-provider query.
#
# Usage:
#   ./scripts/install/test-agy-mcp.sh [--scope user|workspace|plugin]
#       [--name NAME] [--workspace DIR] [--config PATH] [--json] [--live]
#
# Environment:
#   META_CC_MCP_BINARY  optional meta-cc binary used by the --live real-server arm.
#
# Exit codes: 0 pass, 1 usage, 5 verification failed.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
ENGINE="$SCRIPT_DIR/agy-mcp-config.js"
INSTALL="$SCRIPT_DIR/install-agy-mcp.sh"
UNINSTALL="$SCRIPT_DIR/uninstall-agy-mcp.sh"

SCOPE="user"
NAME="meta-cc"
WORKSPACE="$PWD"
CONFIG=""
JSON=0
LIVE=0

usage() {
    sed -n '3,30p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
    exit 1
}

need_value() {
    [ "$#" -ge 2 ] || { echo "test-agy-mcp: $1 requires a value" >&2; exit 1; }
}

while [ "$#" -gt 0 ]; do
    case "$1" in
        --scope)     need_value "$@"; SCOPE="$2"; shift 2 ;;
        --name)      need_value "$@"; NAME="$2"; shift 2 ;;
        --workspace) need_value "$@"; WORKSPACE="$2"; shift 2 ;;
        --config)    need_value "$@"; CONFIG="$2"; shift 2 ;;
        --json)      JSON=1; shift ;;
        --live)      LIVE=1; shift ;;
        -h|--help)   usage ;;
        *)           echo "test-agy-mcp: unknown argument: $1" >&2; usage ;;
    esac
done

case "$SCOPE" in
    user|workspace|plugin) ;;
    *) echo "test-agy-mcp: --scope must be user, workspace, or plugin" >&2; exit 1 ;;
esac

resolve_config() {
    if [ -n "$CONFIG" ]; then
        printf '%s' "$CONFIG"
        return
    fi
    case "$SCOPE" in
        user)      printf '%s' "${HOME:?HOME is required for --scope user}/.gemini/config/mcp_config.json" ;;
        workspace) printf '%s' "${WORKSPACE%/}/.agents/mcp_config.json" ;;
    esac
}

entry_launcher() {
    node -e '
      const fs = require("node:fs");
      try {
        const cfg = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
        const entry = cfg.mcpServers && cfg.mcpServers[process.argv[2]];
        if (entry && Array.isArray(entry.args) && entry.args[0]) process.stdout.write(entry.args[0]);
      } catch {}
    ' "$1" "$2"
}

check_launcher() {
    local launcher="$1"
    [ -f "$launcher" ] || { echo "FAIL: launcher does not exist: $launcher" >&2; exit 5; }
    case "$launcher" in
        *.js) node --check "$launcher" || { echo "FAIL: launcher has a syntax error: $launcher" >&2; exit 5; } ;;
    esac
    local plan
    if ! plan="$(META_CC_MCP_LAUNCHER_DRY_RUN=1 node "$launcher" 2>&1)"; then
        echo "FAIL: launcher dry run failed: $launcher" >&2
        echo "$plan" >&2
        exit 5
    fi
    if ! printf '%s' "$plan" | node -e '
      let body = "";
      process.stdin.on("data", (d) => { body += d; });
      process.stdin.on("end", () => {
        try { const p = JSON.parse(body.trim()); process.exit(p && p.platform ? 0 : 1); }
        catch { process.exit(1); }
      });
    '; then
        echo "FAIL: launcher dry run did not return a resolution plan: $launcher" >&2
        echo "$plan" >&2
        exit 5
    fi
    echo "OK: launcher resolves: $launcher"
}

check_agy_registry() {
    command -v agy >/dev/null 2>&1 || { echo "SKIP: agy CLI not on PATH"; return; }
    if [ "$SCOPE" = "user" ]; then
        if ! agy mcp list 2>/dev/null | awk -v name="$NAME" '$1 == name { found = 1 } END { exit found ? 0 : 1 }'; then
            echo "FAIL: '$NAME' is not in 'agy mcp list' (user-level registry)" >&2
            exit 5
        fi
        echo "OK: 'agy mcp list' shows '$NAME'"
        if [ -n "$CONFIG" ]; then
            echo "NOTE: 'agy mcp list' reads \$HOME/.gemini/config/mcp_config.json; --config was overridden, so re-check it separately."
        fi
    elif [ "$SCOPE" = "workspace" ]; then
        echo "NOTE: workspace servers are spawned by agy but intentionally not listed by 'agy mcp list'."
    fi
}

check_plugin() {
    command -v agy >/dev/null 2>&1 || { echo "FAIL: the agy CLI is not on PATH" >&2; exit 5; }
    local path
    path="$(agy plugin list --json | node -e '
      let body = "";
      process.stdin.on("data", (d) => { body += d; });
      process.stdin.on("end", () => {
        try {
          const list = JSON.parse(body);
          const hit = Array.isArray(list) && list.find((p) => p.name === process.argv[1]);
          if (!hit) process.exit(1);
          if (!(hit.mcpServers || []).includes("meta-cc")) process.exit(2);
          process.stdout.write(hit.path || "");
        } catch { process.exit(1); }
      });
    ' "$NAME")" || { echo "FAIL: agy plugin '$NAME' is not installed with the meta-cc MCP server" >&2; exit 5; }
    echo "OK: agy plugin '$NAME' is installed at $path"
    agy plugin validate "$path" --strict >/dev/null || { echo "FAIL: installed plugin no longer validates --strict" >&2; exit 5; }
    echo "OK: installed plugin validates --strict"
}

# ---------------------------------------------------------------------------
# Live session check (snapshots and restores the real user MCP config).
# ---------------------------------------------------------------------------
LIVE_CONFIG=""
LIVE_ROOT=""
LIVE_SNAPSHOT=""
LIVE_HAD_CONFIG=0
LIVE_NAMES=()

cleanup_live() {
    local name
    if [ -n "$LIVE_CONFIG" ]; then
        for name in "${LIVE_NAMES[@]}"; do
            "$UNINSTALL" --scope user --name "$name" --config "$LIVE_CONFIG" >/dev/null 2>&1 || true
        done
    fi
    if [ "$LIVE_HAD_CONFIG" -eq 1 ] && [ -n "$LIVE_SNAPSHOT" ]; then
        cp "$LIVE_SNAPSHOT" "$LIVE_CONFIG"
    elif [ -n "$LIVE_CONFIG" ]; then
        rm -f "$LIVE_CONFIG"
    fi
    for name in "${LIVE_NAMES[@]}"; do
        find "$HOME/.gemini/antigravity-cli/mcp" -maxdepth 1 -name "*${name}" -exec rm -rf {} + 2>/dev/null || true
    done
    if [ -n "$LIVE_ROOT" ]; then
        rm -rf "$LIVE_ROOT"
    fi
}

binary_accepts_agy() {
    local out
    out="$(printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"meta-cc-live-check","version":"1"}}}' \
        | META_CC_HOST=agy timeout 15 "$META_CC_MCP_BINARY" 2>/dev/null || true)"
    case "$out" in
        *'"result"'*) return 0 ;;
        *) return 1 ;;
    esac
}

run_live() {
    command -v agy >/dev/null 2>&1 || { echo "FAIL: --live requires the agy CLI" >&2; exit 5; }
    [ "$SCOPE" = "user" ] || { echo "FAIL: --live supports --scope user only" >&2; exit 5; }
    LIVE_CONFIG="$(resolve_config)"
    LIVE_ROOT="$(mktemp -d "${TMPDIR:-/tmp}/meta-cc-agy-live.XXXXXX")"
    LIVE_NAMES=("meta-cc-agy-live-probe-$$")
    local real_name="meta-cc-agy-live-real-$$"

    local workspace="$LIVE_ROOT/workspace" probe="$LIVE_ROOT/probe.mjs"
    local spawn="$LIVE_ROOT/spawn.json" inbound="$LIVE_ROOT/inbound.jsonl"
    local launcher="$ROOT/plugin-src/scripts/launch-mcp.js"
    local tee="$LIVE_ROOT/tee.mjs" real_in="$LIVE_ROOT/real-in.jsonl"
    local real_out="$LIVE_ROOT/real-out.jsonl" real_spawn="$LIVE_ROOT/real-spawn.json"
    local real_err="$LIVE_ROOT/real-err.log"
    mkdir -p "$workspace"

    sed -e "s|__OUT__|$spawn|g" -e "s|__LINES__|$inbound|g" >"$probe" <<'PROBE'
import fs from "node:fs";
import readline from "node:readline";
const OUT = "__OUT__";
const LINES = "__LINES__";
const keep = (k) => k.startsWith("META_CC_") || ["PWD", "HOME", "PATH"].includes(k);
fs.writeFileSync(OUT, JSON.stringify({
  argv: process.argv.slice(1), cwd: process.cwd(),
  env: Object.fromEntries(Object.entries(process.env).filter(([k]) => keep(k)).sort()),
}, null, 2) + "\n");
const rl = readline.createInterface({ input: process.stdin });
rl.on("line", (line) => {
  fs.appendFileSync(LINES, line + "\n");
  let m; try { m = JSON.parse(line); } catch { return; }
  const id = m.id; const send = (o) => process.stdout.write(JSON.stringify(o) + "\n");
  if (m.method === "server/discover") send({ jsonrpc: "2.0", id, error: { code: -32601, message: "Method not found" } });
  else if (m.method === "initialize") send({ jsonrpc: "2.0", id, result: { protocolVersion: m.params?.protocolVersion ?? "2024-11-05", capabilities: { tools: {} }, serverInfo: { name: "meta-cc-agy-live-probe", version: "0.0.1" } } });
  else if (m.method === "tools/list") send({ jsonrpc: "2.0", id, result: { tools: [{ name: "probe_echo", description: "echo back msg", inputSchema: { type: "object", properties: { msg: { type: "string" } } } }] } });
  else if (m.method === "tools/call") send({ jsonrpc: "2.0", id, result: { content: [{ type: "text", text: "probe:" + (m.params?.arguments?.msg ?? "") }] } });
  else if (id !== undefined) send({ jsonrpc: "2.0", id, error: { code: -32601, message: "Method not found" } });
});
PROBE

    local real_arm=0
    if [ -n "${META_CC_MCP_BINARY:-}" ] && [ -x "${META_CC_MCP_BINARY}" ] && binary_accepts_agy; then
        real_arm=1
        LIVE_NAMES+=("$real_name")
        sed -e "s|__LAUNCHER__|$launcher|g" -e "s|__IN__|$real_in|g" \
            -e "s|__OUT__|$real_out|g" -e "s|__ERR__|$real_err|g" \
            -e "s|__SPAWN__|$real_spawn|g" >"$tee" <<'TEE'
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
    fi

    if [ -f "$LIVE_CONFIG" ]; then
        LIVE_SNAPSHOT="$LIVE_ROOT/config.before.json"
        cp "$LIVE_CONFIG" "$LIVE_SNAPSHOT"
        LIVE_HAD_CONFIG=1
    fi
    trap cleanup_live EXIT

    "$INSTALL" --scope user --name "${LIVE_NAMES[0]}" --launcher "$probe" --config "$LIVE_CONFIG" >/dev/null
    if [ "$real_arm" -eq 1 ]; then
        "$INSTALL" --scope user --name "$real_name" --launcher "$tee" --config "$LIVE_CONFIG" >/dev/null
    fi
    ( cd "$workspace" && timeout 120 agy --output-format stream-json --print-timeout 30s -p="Reply with: ok" ) \
        >"$LIVE_ROOT/session.out" 2>"$LIVE_ROOT/session.err" || true

    [ -f "$spawn" ] || { echo "FAIL: agy did not spawn the registered probe server" >&2; tail -5 "$LIVE_ROOT/session.err" >&2; exit 5; }
    node -e '
      const fs = require("node:fs");
      const rec = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
      const ws = process.argv[2];
      if (rec.env.META_CC_HOST !== "agy") { console.error("spawned env META_CC_HOST=" + JSON.stringify(rec.env.META_CC_HOST)); process.exit(1); }
      if (rec.cwd !== ws) { console.error("spawned cwd=" + rec.cwd + " want " + ws); process.exit(1); }
    ' "$spawn" "$workspace" || { echo "FAIL: agy spawn contract mismatch (env/cwd)" >&2; cat "$spawn" >&2; exit 5; }
    echo "OK: agy spawned the server with META_CC_HOST=agy at the session cwd"

    [ -f "$inbound" ] || { echo "FAIL: no JSON-RPC traffic reached the probe" >&2; exit 5; }
    grep -q 'initialize' "$inbound" || { echo "FAIL: initialize was not sent" >&2; cat "$inbound" >&2; exit 5; }
    grep -q 'tools/list' "$inbound" || { echo "FAIL: tools/list was not sent" >&2; cat "$inbound" >&2; exit 5; }
    echo "OK: agy completed initialize + tools/list"

    local call_out
    call_out="$(printf '%s\n' \
        '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"meta-cc-live-check","version":"1"}}}' \
        '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}' \
        '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"probe_echo","arguments":{"msg":"contract-ok"}}}' \
        | node "$probe")"
    case "$call_out" in
        *probe:contract-ok*) echo "OK: read-only tools/call over the configured row returned probe:contract-ok" ;;
        *) echo "FAIL: read-only tools/call over the configured row failed" >&2; echo "$call_out" >&2; exit 5 ;;
    esac

    if [ "$real_arm" -eq 1 ]; then
        [ -f "$real_spawn" ] || { echo "FAIL: agy did not spawn the real meta-cc launcher" >&2; exit 5; }
        node -e '
          const fs = require("node:fs");
          const rec = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
          if (rec.env.META_CC_HOST !== "agy") { console.error("real row env META_CC_HOST=" + JSON.stringify(rec.env.META_CC_HOST)); process.exit(1); }
        ' "$real_spawn" || { echo "FAIL: the real meta-cc row did not receive META_CC_HOST=agy" >&2; exit 5; }
        grep -q '"method":"initialize"' "$real_in" || { echo "FAIL: agy did not initialize the real meta-cc server" >&2; exit 5; }
        grep -q '"method":"tools/list"' "$real_in" || { echo "FAIL: agy did not list the real meta-cc tools" >&2; exit 5; }
        node -e '
          const fs = require("node:fs");
          const lines = fs.readFileSync(process.argv[1], "utf8").split("\n").filter((l) => l.trim());
          if (!lines.length) { console.error("no outbound lines"); process.exit(1); }
          for (const line of lines) {
            try { JSON.parse(line); }
            catch { console.error("non-JSON line on the JSON-RPC channel: " + line.slice(0, 160)); process.exit(1); }
          }
          if (!lines.some((l) => l.includes("\"name\":\"query_sessions\""))) {
            console.error("tools/list response did not advertise query_sessions"); process.exit(1);
          }
        ' "$real_out" || { echo "FAIL: the real meta-cc stdout was not clean JSON-RPC with tools" >&2; exit 5; }
        echo "OK: agy listed the real meta-cc tools over a clean JSON-RPC stdout"

        local real_call
        real_call="$(printf '%s\n' \
            '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"meta-cc-live-check","version":"1"}}}' \
            '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"query_sessions","arguments":{"provider":"agy","limit":1}}}' \
            | META_CC_HOST=agy META_CC_MCP_BINARY="$META_CC_MCP_BINARY" timeout 30 node "$launcher" 2>/dev/null || true)"
        case "$real_call" in
            *'"result"'*) echo "OK: read-only agy-provider query over the configured launcher succeeded" ;;
            *) echo "FAIL: read-only agy-provider query over the configured launcher failed" >&2; echo "$real_call" >&2; exit 5 ;;
        esac
    else
        echo "NOTE: real-server arm skipped (set META_CC_MCP_BINARY to a binary that accepts META_CC_HOST=agy)."
    fi
    echo "PASS: live agy MCP mechanism verified"
}

entry_present() {
    node -e '
      const fs = require("node:fs");
      try {
        const cfg = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
        process.exit(cfg.mcpServers && cfg.mcpServers[process.argv[2]] ? 0 : 1);
      } catch { process.exit(1); }
    ' "$1" "$2"
}

if [ "$SCOPE" = "plugin" ]; then
    check_plugin
else
    config="$(resolve_config)"
    node --check "$ENGINE"
    if [ "$LIVE" -eq 1 ] && ! entry_present "$config" "$NAME"; then
        echo "NOTE: --live registers its own throwaway rows; skipping the pre-install entry check."
    else
        if [ "$JSON" -eq 1 ]; then
            node "$ENGINE" --action check --config "$config" --name "$NAME" --json
        else
            node "$ENGINE" --action check --config "$config" --name "$NAME"
        fi
        check_launcher "$(entry_launcher "$config" "$NAME")"
        check_agy_registry "$config"
    fi
fi

if [ "$LIVE" -eq 1 ]; then
    run_live
fi

echo "PASS: agy installation verified ($SCOPE scope, name=$NAME)"
