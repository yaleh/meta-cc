#!/usr/bin/env bash
#
# install-codebuddy-mcp.sh - register meta-cc in CodeBuddy's MCP configuration.
#
# Writes the managed row
#   {"mcpServers": {"meta-cc": {"type": "stdio", "command": "node",
#     "args": ["<absolute launcher>"], "env": {"META_CC_HOST": "codebuddy"}}}}
# to $HOME/.codebuddy/.mcp.json (user scope). Pinning META_CC_HOST=codebuddy is
# what makes an omitted `provider` resolve to codebuddy instead of the
# standalone claude fallback.
#
# The merge is atomic and idempotent: unrelated servers, unknown top-level keys,
# and unknown fields on the managed row are preserved; a same-named entry this
# tool does not manage is refused unless --force is given (then a timestamped
# backup is written). `disabledMcpServers` keeps every other name; "meta-cc" is
# removed from it because installing means enabling.
#
# CodeBuddy plugin boundary: CodeBuddy's plugin packaging
# (~/.codebuddy/plugins/, known_marketplaces.json, .codebuddy-plugin/) is
# host-specific and has no published contract for registering a locally built
# plugin, so this installer manages only the MCP registration row. There is no
# --scope workspace/plugin; use --config PATH to target another JSON file.
#
# Usage:
#   ./scripts/install/install-codebuddy-mcp.sh [--scope user] [--name NAME]
#       [--launcher PATH] [--config PATH] [--force] [--dry-run] [--json]
#
# Environment:
#   META_CC_CODEBUDDY_CONFIG    default config path
#   META_CC_CODEBUDDY_LAUNCHER  default launcher path
#
# Exit codes: 0 success/no-op, 1 usage, 2 bad config, 3 foreign entry refused,
#             4 launcher missing.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
ENGINE="$SCRIPT_DIR/codebuddy-mcp-config.js"

SCOPE="user"
NAME="meta-cc"
LAUNCHER="${META_CC_CODEBUDDY_LAUNCHER:-$ROOT/plugin-src/scripts/launch-mcp.js}"
CONFIG="${META_CC_CODEBUDDY_CONFIG:-}"
FORCE=0
DRY_RUN=0
JSON=0

usage() {
    sed -n '3,33p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
    exit 1
}

need_value() {
    [ "$#" -ge 2 ] || { echo "install-codebuddy-mcp: $1 requires a value" >&2; exit 1; }
}

while [ "$#" -gt 0 ]; do
    case "$1" in
        --scope)     need_value "$@"; SCOPE="$2"; shift 2 ;;
        --name)      need_value "$@"; NAME="$2"; shift 2 ;;
        --launcher)  need_value "$@"; LAUNCHER="$2"; shift 2 ;;
        --config)    need_value "$@"; CONFIG="$2"; shift 2 ;;
        --force)     FORCE=1; shift ;;
        --dry-run)   DRY_RUN=1; shift ;;
        --json)      JSON=1; shift ;;
        -h|--help)   usage ;;
        *)           echo "install-codebuddy-mcp: unknown argument: $1" >&2; usage ;;
    esac
done

case "$SCOPE" in
    user) ;;
    *)
        echo "install-codebuddy-mcp: --scope $SCOPE is not supported; CodeBuddy's" \
             "workspace/plugin MCP scopes are unconfirmed. Use --scope user" \
             "(default) or --config PATH for another file." >&2
        exit 1
        ;;
esac

if [ -z "$CONFIG" ]; then
    CONFIG="${HOME:?HOME is required for --scope user}/.codebuddy/.mcp.json"
fi

command -v node >/dev/null 2>&1 || {
    echo "install-codebuddy-mcp: node is not on PATH; the meta-cc MCP launcher needs Node.js >= 18" >&2
    exit 4
}
node --check "$ENGINE"

args=(node "$ENGINE" --action install --config "$CONFIG" --name "$NAME" --launcher "$LAUNCHER")
[ "$FORCE" -eq 1 ] && args+=(--force)
[ "$DRY_RUN" -eq 1 ] && args+=(--dry-run)
[ "$JSON" -eq 1 ] && args+=(--json)
"${args[@]}"

if [ "$JSON" -eq 0 ] && [ "$DRY_RUN" -eq 0 ]; then
    echo "Verify with: $SCRIPT_DIR/test-codebuddy-mcp.sh --name $NAME --config $CONFIG"
fi
