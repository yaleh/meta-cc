#!/usr/bin/env bash
#
# uninstall-agy-mcp.sh - remove only the meta-cc configuration this tool manages.
#
#   --scope user       remove "meta-cc" from $HOME/.gemini/config/mcp_config.json
#   --scope workspace  remove it from <workspace>/.agents/mcp_config.json
#   --scope plugin     `agy plugin uninstall meta-cc`
#
# An entry that does not carry this tool's signature (command=node,
# env.META_CC_HOST=agy) is left alone unless --force is given. Repeating the
# command is a no-op. Unrelated servers, unknown keys, and other files are
# never touched; agy's own tool-schema cache is left for agy to regenerate.
#
# Usage:
#   ./scripts/install/uninstall-agy-mcp.sh [--scope user|workspace|plugin]
#       [--name NAME] [--workspace DIR] [--config PATH]
#       [--force] [--dry-run] [--json]
#
# Exit codes: 0 success/no-op, 1 usage, 2 bad config, 3 foreign entry refused,
#             4 agy CLI missing.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ENGINE="$SCRIPT_DIR/agy-mcp-config.js"

SCOPE="user"
NAME="meta-cc"
WORKSPACE="$PWD"
CONFIG=""
FORCE=0
DRY_RUN=0
JSON=0

usage() {
    sed -n '3,25p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
    exit 1
}

need_value() {
    [ "$#" -ge 2 ] || { echo "uninstall-agy-mcp: $1 requires a value" >&2; exit 1; }
}

while [ "$#" -gt 0 ]; do
    case "$1" in
        --scope)     need_value "$@"; SCOPE="$2"; shift 2 ;;
        --name)      need_value "$@"; NAME="$2"; shift 2 ;;
        --workspace) need_value "$@"; WORKSPACE="$2"; shift 2 ;;
        --config)    need_value "$@"; CONFIG="$2"; shift 2 ;;
        --force)     FORCE=1; shift ;;
        --dry-run)   DRY_RUN=1; shift ;;
        --json)      JSON=1; shift ;;
        -h|--help)   usage ;;
        *)           echo "uninstall-agy-mcp: unknown argument: $1" >&2; usage ;;
    esac
done

case "$SCOPE" in
    user|workspace|plugin) ;;
    *) echo "uninstall-agy-mcp: --scope must be user, workspace, or plugin" >&2; exit 1 ;;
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

plugin_installed() {
    agy plugin list --json 2>/dev/null | node -e '
      let body = "";
      process.stdin.on("data", (d) => { body += d; });
      process.stdin.on("end", () => {
        try {
          const list = JSON.parse(body);
          process.exit(Array.isArray(list) && list.some((p) => p.name === process.argv[1]) ? 0 : 1);
        } catch { process.exit(2); }
      });
    ' "$1"
}

uninstall_plugin() {
    command -v agy >/dev/null 2>&1 || {
        echo "uninstall-agy-mcp: the agy CLI is not on PATH; install Antigravity first" >&2
        exit 4
    }
    if [ -n "$CONFIG" ]; then
        echo "uninstall-agy-mcp: --config is not used with --scope plugin" >&2
        exit 1
    fi
    if ! plugin_installed "$NAME"; then
        if [ "$JSON" -eq 1 ]; then
            printf '{"action":"uninstall","scope":"plugin","ok":true,"changed":false,"name":"%s"}\n' "$NAME"
        else
            echo "Nothing to remove: agy plugin \"$NAME\" is not installed."
        fi
        return
    fi
    if [ "$DRY_RUN" -eq 1 ]; then
        if [ "$JSON" -eq 1 ]; then
            printf '{"action":"uninstall","scope":"plugin","ok":true,"changed":false,"dryRun":true,"name":"%s"}\n' "$NAME"
        else
            echo "Would uninstall agy plugin \"$NAME\" (dry run)"
        fi
        return
    fi
    agy plugin uninstall "$NAME"
    if [ "$JSON" -eq 1 ]; then
        printf '{"action":"uninstall","scope":"plugin","ok":true,"changed":true,"name":"%s"}\n' "$NAME"
    else
        echo "Restart any running agy session to stop the removed plugin's MCP server."
    fi
}

uninstall_config() {
    local config
    config="$(resolve_config)"
    local args=(node "$ENGINE" --action uninstall --config "$config" --name "$NAME")
    [ "$FORCE" -eq 1 ] && args+=(--force)
    [ "$DRY_RUN" -eq 1 ] && args+=(--dry-run)
    [ "$JSON" -eq 1 ] && args+=(--json)
    node --check "$ENGINE"
    "${args[@]}"
}

if [ "$SCOPE" = "plugin" ]; then
    uninstall_plugin
else
    uninstall_config
fi
