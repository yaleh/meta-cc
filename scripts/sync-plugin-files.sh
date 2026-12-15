#!/bin/bash
# Prepare plugin files for release packaging
# Usage:
#   ./sync-plugin-files.sh          - Sync files
#   ./sync-plugin-files.sh --verify - Verify sync (don't modify files)

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
DIST_DIR="$PROJECT_ROOT/dist"

# Parse arguments
VERIFY_MODE=false
if [ "$1" = "--verify" ]; then
    VERIFY_MODE=true
    echo "=== Plugin File Sync Verification ==="
    echo ""
else
    echo "Preparing plugin files for release packaging..."
fi

if [ "$VERIFY_MODE" = true ]; then
    # VERIFY MODE: Check that sync was done correctly
    echo "[1/4] Verifying dist/ structure..."
    if [ ! -d "$DIST_DIR/commands" ]; then
        echo "❌ ERROR: Plugin file sync failed - dist/commands/ directory not created"
        exit 1
    fi
    echo "✓ dist/ structure verified"
    echo ""

    echo "[2/4] Checking file count..."
    DIST_CMD_COUNT=$(find "$DIST_DIR/commands" -name "*.md" 2>/dev/null | wc -l)
    EXPECTED_COUNT=3

    if [ "$DIST_CMD_COUNT" -ne "$EXPECTED_COUNT" ]; then
        echo "❌ ERROR: Command file count mismatch: expected $EXPECTED_COUNT, got $DIST_CMD_COUNT"
        exit 1
    fi
    echo "✓ File count verified: $DIST_CMD_COUNT command file(s)"
    echo ""

    echo "[3/4] Verifying command file content..."
    for cmd in prompt-find prompt-list prompt-show; do
        if [ ! -f "$DIST_DIR/commands/${cmd}.md" ]; then
            echo "❌ ERROR: ${cmd}.md not found in dist/commands/"
            exit 1
        fi
    done
    echo "✓ All 3 commands verified"
    echo ""

    echo "[4/4] Verifying Codex plugin source files..."
    for path in \
        "plugin-src/.codex-plugin/plugin.json" \
        "plugin-src/.codex-mcp.json" \
        "plugin-src/skills/prompt-find/SKILL.md" \
        "plugin-src/skills/prompt-list/SKILL.md" \
        "plugin-src/skills/prompt-show/SKILL.md"; do
        if [ ! -f "$PROJECT_ROOT/$path" ]; then
            echo "❌ ERROR: Codex plugin file missing: $path"
            exit 1
        fi
    done
    jq . "$PROJECT_ROOT/plugin-src/.codex-plugin/plugin.json" >/dev/null
    jq -e '.mcpServers["meta-cc"]' "$PROJECT_ROOT/plugin-src/.codex-mcp.json" >/dev/null
    echo "✓ Codex plugin source files verified"
    echo ""

    # DEPLOY-002: this checkout carries TWO version channels. RELEASE carriers
    # (what consumers install) are the bare X.Y.Z version; DEV carriers (this
    # repo's dogfood identity) are <release>-dev. Publishing/install stamp the
    # assembled copy back to the release identity.
    echo "[5/6] Verifying version channels (release bare / dev derived)..."
    RELEASE_VERSION=$(jq -r '.version' "$PROJECT_ROOT/internal/version/release.json")
    DEV_VERSION="${RELEASE_VERSION}-dev"
    ROOT_MARKETPLACE_VERSION=$(jq -r '.plugins[0].version' "$PROJECT_ROOT/.claude-plugin/marketplace.json")
    DEV_PLUGIN_VERSION=$(jq -r '.version' "$PROJECT_ROOT/plugin-src/.claude-plugin/plugin.json")
    CODEX_PLUGIN_VERSION=$(jq -r '.version' "$PROJECT_ROOT/plugin-src/.codex-plugin/plugin.json")
    AGY_PLUGIN_VERSION=$(jq -r '.version' "$PROJECT_ROOT/plugin-src/.antigravity-plugin/plugin.json")
    for pair in \
        ".claude-plugin/marketplace.json:$ROOT_MARKETPLACE_VERSION" \
        "plugin-src/.codex-plugin/plugin.json:$CODEX_PLUGIN_VERSION" \
        "plugin-src/.antigravity-plugin/plugin.json:$AGY_PLUGIN_VERSION" \
        "internal/version/release.json:$RELEASE_VERSION"; do
        FILE="${pair%%:*}"
        VER="${pair##*:}"
        if [ "$VER" != "$RELEASE_VERSION" ] || [[ "$VER" == *-dev ]]; then
            echo "❌ ERROR: Release surface $FILE = '$VER', expected bare '$RELEASE_VERSION'."
            echo "  A release surface must never carry the -dev suffix (consumers install the release channel)."
            echo "  Run 'scripts/release/bump-plugin-version.sh' to sync all version surfaces."
            exit 1
        fi
    done
    if [ "$DEV_PLUGIN_VERSION" != "$DEV_VERSION" ]; then
        echo "❌ ERROR: dev carrier version mismatch:"
        echo "  plugin-src/.claude-plugin/plugin.json: $DEV_PLUGIN_VERSION"
        echo "  expected (release + -dev):             $DEV_VERSION"
        echo "  Run 'scripts/release/bump-plugin-version.sh' to derive the dev version from release.json."
        exit 1
    fi
    echo "✓ Release surfaces agree on $RELEASE_VERSION; dev carrier agrees on $DEV_VERSION"
    echo ""

    echo "[6/6] Verifying plugin-src/.claude-plugin/marketplace.json..."
    PLUGIN_SRC_MARKETPLACE="$PROJECT_ROOT/plugin-src/.claude-plugin/marketplace.json"
    if [ ! -f "$PLUGIN_SRC_MARKETPLACE" ]; then
        echo "❌ ERROR: plugin-src/.claude-plugin/marketplace.json does not exist"
        echo "  This file is the DEV channel marketplace (meta-cc-dev)."
        echo "  Create it with source='.' to match the installed path."
        exit 1
    fi
    PLUGIN_SRC_MARKETPLACE_VERSION=$(jq -r '.plugins[0].version' "$PLUGIN_SRC_MARKETPLACE")
    PLUGIN_SRC_MARKETPLACE_NAME=$(jq -r '.name' "$PLUGIN_SRC_MARKETPLACE")
    if [ "$PLUGIN_SRC_MARKETPLACE_VERSION" != "$DEV_VERSION" ]; then
        echo "❌ ERROR: Version mismatch in plugin-src/.claude-plugin/marketplace.json:"
        echo "  expected (dev channel): $DEV_VERSION"
        echo "  found:                  $PLUGIN_SRC_MARKETPLACE_VERSION"
        echo ""
        echo "Run 'scripts/release/bump-plugin-version.sh' to sync all files."
        exit 1
    fi
    if [ "$PLUGIN_SRC_MARKETPLACE_NAME" != "meta-cc-dev" ]; then
        echo "❌ ERROR: plugin-src/.claude-plugin/marketplace.json name = '$PLUGIN_SRC_MARKETPLACE_NAME'"
        echo "  Expected: \"meta-cc-dev\" (the dev channel; the release channel is meta-cc-marketplace)"
        exit 1
    fi
    PLUGIN_SRC_MARKETPLACE_SOURCE=$(jq -r '.plugins[0].source' "$PLUGIN_SRC_MARKETPLACE")
    if [ "$PLUGIN_SRC_MARKETPLACE_SOURCE" != "." ]; then
        echo "❌ ERROR: plugin-src/.claude-plugin/marketplace.json has wrong source field:"
        echo "  Expected: \".\""
        echo "  Got:      \"$PLUGIN_SRC_MARKETPLACE_SOURCE\""
        exit 1
    fi
    echo "✓ plugin-src/.claude-plugin/marketplace.json verified (name=$PLUGIN_SRC_MARKETPLACE_NAME, version=$PLUGIN_SRC_MARKETPLACE_VERSION, source='.')"
    echo ""

    echo "[7/8] Verifying MCP launcher wiring (marketplace install path)..."
    # A marketplace install copies a git tree and never builds or downloads a
    # binary, so .mcp.json MUST resolve a committed launcher that fetches the
    # platform asset at first start. Every check below is fail-closed: a
    # missing launcher, a stale `${CLAUDE_PLUGIN_ROOT}/bin/...` command, or a
    # root marketplace entry pointing back at the source tree would silently
    # produce an install whose MCP server can never start.
    LAUNCHER="plugin-src/scripts/launch-mcp.js"
    if [ ! -f "$PROJECT_ROOT/$LAUNCHER" ]; then
        echo "❌ ERROR: MCP launcher missing: $LAUNCHER"
        echo "  .mcp.json resolves the MCP server through this script; without it a"
        echo "  marketplace install starts with ENOENT and all MCP tools are absent."
        exit 1
    fi
    if command -v node >/dev/null 2>&1; then
        node --check "$PROJECT_ROOT/$LAUNCHER"
    else
        echo "❌ ERROR: node not found; cannot syntax-check $LAUNCHER (Node >= 18 is required to run it)"
        exit 1
    fi
    MCP_COMMAND=$(jq -r '."meta-cc".command // empty' "$PROJECT_ROOT/plugin-src/.mcp.json")
    MCP_ARG=$(jq -r '."meta-cc".args[0] // empty' "$PROJECT_ROOT/plugin-src/.mcp.json")
    if [ "$MCP_COMMAND" != "node" ] || [ "$MCP_ARG" != '${CLAUDE_PLUGIN_ROOT}/scripts/launch-mcp.js' ]; then
        echo "❌ ERROR: plugin-src/.mcp.json does not launch the MCP launcher:"
        echo "  command: ${MCP_COMMAND:-<missing>}"
        echo "  args[0]: ${MCP_ARG:-<missing>}"
        echo "  Expected: command 'node', args[0] '\${CLAUDE_PLUGIN_ROOT}/scripts/launch-mcp.js'"
        exit 1
    fi
    ROOT_MARKETPLACE="$PROJECT_ROOT/.claude-plugin/marketplace.json"
    MARKETPLACE_SOURCE_TYPE=$(jq -r '.plugins[0].source | if type == "object" then .source else . end' "$ROOT_MARKETPLACE")
    MARKETPLACE_REPO=$(jq -r '.plugins[0].source.repo // empty' "$ROOT_MARKETPLACE")
    MARKETPLACE_REF=$(jq -r '.plugins[0].source.ref // empty' "$ROOT_MARKETPLACE")
    if [ "$MARKETPLACE_SOURCE_TYPE" != "github" ] || [ "$MARKETPLACE_REPO" != "yaleh/meta-cc" ] || [ "$MARKETPLACE_REF" != "dist-plugin" ]; then
        echo "❌ ERROR: root .claude-plugin/marketplace.json does not point at the dist branch:"
        echo "  source: ${MARKETPLACE_SOURCE_TYPE:-<missing>}  repo: ${MARKETPLACE_REPO:-<missing>}  ref: ${MARKETPLACE_REF:-<missing>}"
        echo "  Expected: {\"source\":\"github\",\"repo\":\"yaleh/meta-cc\",\"ref\":\"dist-plugin\"}"
        exit 1
    fi
    echo "✓ MCP launcher wiring verified (.mcp.json -> node scripts/launch-mcp.js; marketplace -> yaleh/meta-cc@dist-plugin)"
    echo ""

    echo "✅ Plugin file sync verification passed"
else
    # SYNC MODE: Perform the sync
    # Create dist directories (clean commands to remove stale files)
    mkdir -p "$DIST_DIR/commands"
    rm -f "$DIST_DIR/commands/"*.md 2>/dev/null || true

    # Copy published commands (source: plugin-src/commands/)
    echo "  Copying published commands from plugin-src/commands/..."
    PUBLISHED_COMMANDS="prompt-find prompt-list prompt-show"
    for cmd in $PUBLISHED_COMMANDS; do
        if [ -f "$PROJECT_ROOT/plugin-src/commands/${cmd}.md" ]; then
            cp "$PROJECT_ROOT/plugin-src/commands/${cmd}.md" "$DIST_DIR/commands/"
        else
            echo "  WARNING: Expected command not found: plugin-src/commands/${cmd}.md"
        fi
    done

    # Count files
    CMD_COUNT=$(find "$DIST_DIR/commands" -name "*.md" 2>/dev/null | wc -l)

    echo "✓ Plugin files synced to $DIST_DIR/"
    echo "✓ Total: $CMD_COUNT command(s)"
fi
