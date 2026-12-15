#!/usr/bin/env bash
#
# install-agy-mcp.sh - install meta-cc into Google Antigravity (agy).
#
# Registers the meta-cc stdio MCP server through agy's documented mechanisms
# and pins META_CC_HOST=agy on the server process:
#
#   --scope user       $HOME/.gemini/config/mcp_config.json (all agy sessions)
#   --scope workspace  <workspace>/.agents/mcp_config.json  (sessions started there)
#   --scope plugin     stage + `agy plugin install` a native agy plugin
#
# The user/workspace scopes merge into the existing JSON file: unrelated
# servers and unknown top-level keys are preserved, an entry this tool does not
# manage is never replaced unless --force is given, and repeating the command
# is a no-op. The plugin scope copies only agy-supported plugin components
# (.antigravity-plugin/plugin.json, mcp_config.json, scripts/, skills/) and
# validates them with `agy plugin validate --strict` before installing; it
# never ships Claude slash commands, because agy plugins have no commands.
#
# Usage:
#   ./scripts/install/install-agy-mcp.sh [--scope user|workspace|plugin]
#       [--name NAME] [--launcher PATH] [--workspace DIR] [--config PATH]
#       [--force] [--dry-run] [--json]
#
# Environment:
#   META_CC_AGY_CONFIG    default config path (user scope)
#   META_CC_AGY_LAUNCHER  default launcher path
#
# Exit codes: 0 success/no-op, 1 usage, 2 bad config, 3 foreign entry refused,
#             4 launcher or agy CLI missing.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
ENGINE="$SCRIPT_DIR/agy-mcp-config.js"

SCOPE="user"
NAME="meta-cc"
LAUNCHER="${META_CC_AGY_LAUNCHER:-$ROOT/plugin-src/scripts/launch-mcp.js}"
WORKSPACE="$PWD"
CONFIG=""
FORCE=0
DRY_RUN=0
JSON=0
LAUNCHER_SET=0
STAGE_DIR=""

cleanup_stage() {
    if [ -n "$STAGE_DIR" ]; then
        rm -rf "$STAGE_DIR"
    fi
}
trap cleanup_stage EXIT

usage() {
    sed -n '3,30p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
    exit 1
}

need_value() {
    [ "$#" -ge 2 ] || { echo "install-agy-mcp: $1 requires a value" >&2; exit 1; }
}

while [ "$#" -gt 0 ]; do
    case "$1" in
        --scope)     need_value "$@"; SCOPE="$2"; shift 2 ;;
        --name)      need_value "$@"; NAME="$2"; shift 2 ;;
        --launcher)  need_value "$@"; LAUNCHER="$2"; LAUNCHER_SET=1; shift 2 ;;
        --workspace) need_value "$@"; WORKSPACE="$2"; shift 2 ;;
        --config)    need_value "$@"; CONFIG="$2"; shift 2 ;;
        --force)     FORCE=1; shift ;;
        --dry-run)   DRY_RUN=1; shift ;;
        --json)      JSON=1; shift ;;
        -h|--help)   usage ;;
        *)           echo "install-agy-mcp: unknown argument: $1" >&2; usage ;;
    esac
done

case "$SCOPE" in
    user|workspace|plugin) ;;
    *) echo "install-agy-mcp: --scope must be user, workspace, or plugin" >&2; exit 1 ;;
esac

plugin_version() {
    node -e '
      const fs = require("node:fs");
      const p = process.argv[1];
      try { const v = JSON.parse(fs.readFileSync(p, "utf8")).version; if (v) { process.stdout.write(String(v)); } } catch {}
    ' "$1"
}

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

install_plugin() {
    command -v agy >/dev/null 2>&1 || {
        echo "install-agy-mcp: the agy CLI is not on PATH; install Antigravity first" >&2
        exit 4
    }
    if [ "$LAUNCHER_SET" -eq 1 ]; then
        echo "install-agy-mcp: --launcher is not used with --scope plugin (the plugin ships ./scripts/launch-mcp.js)" >&2
        exit 1
    fi
    if [ -n "$CONFIG" ]; then
        echo "install-agy-mcp: --config is not used with --scope plugin" >&2
        exit 1
    fi

    local src="$ROOT/plugin-src"
    local claude_ver antigravity_ver claude_release_ver
    claude_ver="$(plugin_version "$src/.claude-plugin/plugin.json")"
    antigravity_ver="$(plugin_version "$src/.antigravity-plugin/plugin.json")"
    if [ -z "$antigravity_ver" ]; then
        echo "install-agy-mcp: missing or version-less $src/.antigravity-plugin/plugin.json" >&2
        exit 2
    fi
    # The agy manifest is a RELEASE carrier (bare X.Y.Z); the Claude manifest is
    # the derived DEV carrier (X.Y.Z-dev) in a checkout. Compare like with like,
    # otherwise every checkout fails with a bogus version mismatch (DEPLOY-006).
    claude_release_ver="${claude_ver%-dev}"
    if [ "$claude_release_ver" != "$antigravity_ver" ]; then
        echo "install-agy-mcp: agy plugin version $antigravity_ver != Claude plugin version $claude_release_ver;" \
             "run scripts/release/bump-plugin-version.sh (or align the manifests)" >&2
        exit 2
    fi

    STAGE_DIR="$(mktemp -d "${TMPDIR:-/tmp}/meta-cc-agy-plugin.XXXXXX")"
    local stage="$STAGE_DIR"
    mkdir -p "$stage/.antigravity-plugin" "$stage/.claude-plugin" "$stage/scripts" "$stage/skills"
    cp "$src/.antigravity-plugin/plugin.json" "$stage/.antigravity-plugin/plugin.json"
    cp "$src/.claude-plugin/plugin.json" "$stage/.claude-plugin/plugin.json"
    cp "$src/mcp_config.json" "$stage/mcp_config.json"
    cp "$src/scripts/launch-mcp.js" "$stage/scripts/launch-mcp.js"
    cp -R "$src/skills/." "$stage/skills/"
    if [ -d "$src/bin" ]; then
        mkdir -p "$stage/bin"
        cp -R "$src/bin/." "$stage/bin/"
    fi

    if ! agy plugin validate "$stage" --strict >"$stage/validate.log" 2>&1; then
        echo "install-agy-mcp: staged plugin failed 'agy plugin validate --strict':" >&2
        cat "$stage/validate.log" >&2
        exit 2
    fi

    if [ "$DRY_RUN" -eq 1 ]; then
        if [ "$JSON" -eq 1 ]; then
            printf '{"action":"install","scope":"plugin","ok":true,"changed":false,"dryRun":true,"name":"%s","stage":"%s"}\n' "$NAME" "$stage"
        else
            echo "Would install the validated agy plugin \"$NAME\" from $stage (dry run)"
            cat "$stage/validate.log"
        fi
        return
    fi

    if ! agy plugin install "$stage" >"$stage/install.log" 2>&1; then
        echo "install-agy-mcp: 'agy plugin install' failed:" >&2
        cat "$stage/install.log" >&2
        exit 2
    fi
    if [ "$JSON" -eq 1 ]; then
        printf '{"action":"install","scope":"plugin","ok":true,"changed":true,"name":"%s","stage":"%s"}\n' "$NAME" "$stage"
    else
        cat "$stage/install.log"
        echo "Restart any running agy session to load the plugin."
        echo "Verify with: $SCRIPT_DIR/test-agy-mcp.sh --scope plugin --name $NAME"
    fi
}

install_config() {
    local config
    config="$(resolve_config)"
    local args=(node "$ENGINE" --action install --config "$config" --name "$NAME" --launcher "$LAUNCHER")
    [ "$FORCE" -eq 1 ] && args+=(--force)
    [ "$DRY_RUN" -eq 1 ] && args+=(--dry-run)
    [ "$JSON" -eq 1 ] && args+=(--json)
    node --check "$ENGINE"
    "${args[@]}"
    if [ "$JSON" -eq 0 ]; then
        echo "Verify with: $SCRIPT_DIR/test-agy-mcp.sh --scope $SCOPE --name $NAME${CONFIG:+ --config $config}"
        if [ "$SCOPE" = "workspace" ]; then
            echo "Note: workspace-scoped servers are spawned for sessions started in $WORKSPACE,"
            echo "but 'agy mcp list' only lists user-level registrations."
        fi
    fi
}

if [ "$SCOPE" = "plugin" ]; then
    install_plugin
else
    install_config
fi
