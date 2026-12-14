#!/usr/bin/env bash
#
# uninstall-codebuddy-mcp.sh - remove only the MCP row this tool manages.
#
# Removes "meta-cc" from $HOME/.codebuddy/.mcp.json (user scope) and from that
# file's `disabledMcpServers` list; every other server, table entry, and
# unknown top-level key is left untouched. An entry that does not carry this
# tool's signature (command=node, env.META_CC_HOST=codebuddy) is refused unless
# --force is given. Repeating the command is a no-op.
#
# CodeBuddy plugin boundary: meta-cc ships no `.codebuddy-plugin/` assets (the
# host has no published contract for registering a local plugin), so this
# uninstaller has no plugin scope. Use --config PATH to target another JSON
# file.
#
# Usage:
#   ./scripts/install/uninstall-codebuddy-mcp.sh [--scope user] [--name NAME]
#       [--config PATH] [--force] [--dry-run] [--json]
#
# Environment:
#   META_CC_CODEBUDDY_CONFIG  default config path
#
# Exit codes: 0 success/no-op, 1 usage, 2 bad config, 3 foreign entry refused.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ENGINE="$SCRIPT_DIR/codebuddy-mcp-config.js"

SCOPE="user"
NAME="meta-cc"
CONFIG="${META_CC_CODEBUDDY_CONFIG:-}"
FORCE=0
DRY_RUN=0
JSON=0

usage() {
    sed -n '3,25p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
    exit 1
}

need_value() {
    [ "$#" -ge 2 ] || { echo "uninstall-codebuddy-mcp: $1 requires a value" >&2; exit 1; }
}

while [ "$#" -gt 0 ]; do
    case "$1" in
        --scope)     need_value "$@"; SCOPE="$2"; shift 2 ;;
        --name)      need_value "$@"; NAME="$2"; shift 2 ;;
        --config)    need_value "$@"; CONFIG="$2"; shift 2 ;;
        --force)     FORCE=1; shift ;;
        --dry-run)   DRY_RUN=1; shift ;;
        --json)      JSON=1; shift ;;
        -h|--help)   usage ;;
        *)           echo "uninstall-codebuddy-mcp: unknown argument: $1" >&2; usage ;;
    esac
done

case "$SCOPE" in
    user) ;;
    *)
        echo "uninstall-codebuddy-mcp: --scope $SCOPE is not supported; CodeBuddy's" \
             "workspace/plugin MCP scopes are unconfirmed. Use --scope user" \
             "(default) or --config PATH." >&2
        exit 1
        ;;
esac

if [ -z "$CONFIG" ]; then
    CONFIG="${HOME:?HOME is required for --scope user}/.codebuddy/.mcp.json"
fi

command -v node >/dev/null 2>&1 || {
    echo "uninstall-codebuddy-mcp: node is not on PATH" >&2
    exit 1
}
node --check "$ENGINE"

args=(node "$ENGINE" --action uninstall --config "$CONFIG" --name "$NAME")
[ "$FORCE" -eq 1 ] && args+=(--force)
[ "$DRY_RUN" -eq 1 ] && args+=(--dry-run)
[ "$JSON" -eq 1 ] && args+=(--json)
"${args[@]}"

if [ "$JSON" -eq 0 ] && [ "$DRY_RUN" -eq 0 ]; then
    echo "Restart any running CodeBuddy session to drop the removed server."
fi
