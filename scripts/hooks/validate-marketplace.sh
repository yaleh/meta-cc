#!/bin/bash
# Pre-commit hook: Validate the two plugin identities (DEPLOY-002).
#
# The release channel (root .claude-plugin/marketplace.json + release.json +
# Codex/agy manifests) must be the BARE version; the dev channel
# (plugin-src/.claude-plugin/{plugin,marketplace}.json) must be <release>-dev
# under the name meta-cc-dev. A dev suffix on a release surface is an error.

set -e

ERRORS=0

ROOT_MARKETPLACE=".claude-plugin/marketplace.json"
DEV_MARKETPLACE="plugin-src/.claude-plugin/marketplace.json"
DEV_PLUGIN="plugin-src/.claude-plugin/plugin.json"
RELEASE_JSON="internal/version/release.json"

RELEASE_VER=$(jq -r '.version // empty' "$RELEASE_JSON" 2>/dev/null || echo "")
WANT_DEV="${RELEASE_VER}-dev"

# Validate root (release) marketplace
if jq -e '.plugins[0].version' "$ROOT_MARKETPLACE" >/dev/null 2>&1; then
    ROOT_VER=$(jq -r '.plugins[0].version' "$ROOT_MARKETPLACE")
    ROOT_NAME=$(jq -r '.name' "$ROOT_MARKETPLACE")
    if [[ "$ROOT_VER" == *-dev ]]; then
        echo "ERROR: release marketplace version carries a dev suffix: $ROOT_MARKETPLACE = '$ROOT_VER'"
        ERRORS=$((ERRORS + 1))
    elif [ -n "$RELEASE_VER" ] && [ "$ROOT_VER" != "$RELEASE_VER" ]; then
        echo "ERROR: release marketplace version '$ROOT_VER' != release.json '$RELEASE_VER'"
        ERRORS=$((ERRORS + 1))
    fi
    if [ "$ROOT_NAME" != "meta-cc-marketplace" ]; then
        echo "ERROR: release marketplace name = '$ROOT_NAME', want 'meta-cc-marketplace'"
        ERRORS=$((ERRORS + 1))
    fi
else
    echo "ERROR: Invalid marketplace.json structure"
    echo "Required field .plugins[0].version is missing or invalid"
    ERRORS=$((ERRORS + 1))
fi

# Validate dev channel carriers
if [ -f "$DEV_PLUGIN" ] && [ -f "$DEV_MARKETPLACE" ]; then
    if ! jq . "$DEV_PLUGIN" > /dev/null 2>&1; then
        echo "ERROR: $DEV_PLUGIN is not valid JSON"
        ERRORS=$((ERRORS + 1))
    fi
    DEV_PLUGIN_VER=$(jq -r '.version' "$DEV_PLUGIN")
    DEV_MARKET_VER=$(jq -r '.plugins[0].version' "$DEV_MARKETPLACE")
    DEV_NAME=$(jq -r '.name' "$DEV_MARKETPLACE")
    if [ "$DEV_PLUGIN_VER" != "$DEV_MARKET_VER" ]; then
        echo "ERROR: dev carrier version mismatch: plugin=$DEV_PLUGIN_VER marketplace=$DEV_MARKET_VER"
        ERRORS=$((ERRORS + 1))
    elif [ -n "$RELEASE_VER" ] && [ "$DEV_PLUGIN_VER" != "$WANT_DEV" ]; then
        echo "ERROR: dev carrier version '$DEV_PLUGIN_VER' != derived '$WANT_DEV'"
        echo "       Run: ./scripts/release/bump-plugin-version.sh to sync versions"
        ERRORS=$((ERRORS + 1))
    fi
    if [ "$DEV_NAME" != "meta-cc-dev" ]; then
        echo "ERROR: dev marketplace name = '$DEV_NAME', want 'meta-cc-dev'"
        ERRORS=$((ERRORS + 1))
    fi
else
    echo "ERROR: dev channel manifest missing ($DEV_PLUGIN or $DEV_MARKETPLACE)"
    ERRORS=$((ERRORS + 1))
fi

if [ "$ERRORS" -gt 0 ]; then
    exit 1
fi

exit 0
