#!/bin/bash
# Pre-commit hook: Check version consistency across the two plugin identities.
#
# DEPLOY-002: this checkout carries TWO identities that must never be
# confused:
#
#   RELEASE channel (what consumers install): the bare X.Y.Z version.
#     - internal/version/release.json          (canonical release version)
#     - .claude-plugin/marketplace.json        (name meta-cc-marketplace)
#     - plugin-src/.codex-plugin/plugin.json
#     - plugin-src/.antigravity-plugin/plugin.json
#     - plugin-src/.codebuddy-plugin/plugin.json (when shipped)
#
#   DEV channel (this repo's dogfood identity): <release>-dev.
#     - plugin-src/.claude-plugin/plugin.json
#     - plugin-src/.claude-plugin/marketplace.json (name meta-cc-dev)
#
# A "-dev" suffix on a release surface is always a hard error (a dev marker
# must never reach consumers). Ordinary drift is a warning: it is expected
# while a release is being prepared, and scripts/release/bump-plugin-version.sh
# is what reconciles it.

cd "$(git rev-parse --show-toplevel 2>/dev/null || echo .)" || exit 0

DEV_SUFFIX="-dev"
RELEASE_MARKETPLACE_NAME="meta-cc-marketplace"
DEV_MARKETPLACE_NAME="meta-cc-dev"
LATEST=$(git describe --tags --abbrev=0 2>/dev/null | sed 's/^v//')

RELEASE=$(jq -r '.version // empty' internal/version/release.json 2>/dev/null)
if [ -z "$RELEASE" ]; then
    echo "⚠️  check-version-sync: internal/version/release.json is missing or has no version; skipping"
    exit 0
fi
WANT_DEV="${RELEASE}${DEV_SUFFIX}"

HARD_ERRORS=0

release_surface() {
    local file="$1" filter="$2"
    [ -f "$file" ] || return 0
    local got
    got=$(jq -r "$filter" "$file" 2>/dev/null || echo "")
    [ -n "$got" ] || return 0
    case "$got" in
        *"$DEV_SUFFIX")
            echo "❌ release surface carries a dev suffix: $file ($filter) = '$got'"
            echo "    Release versions must be bare X.Y.Z; run ./scripts/release/bump-plugin-version.sh"
            HARD_ERRORS=$((HARD_ERRORS + 1))
            ;;
        "$RELEASE") ;;
        *)
            echo "⚠️  release surface drift: $file ($filter) = '$got', release.json = '$RELEASE'"
            ;;
    esac
}

dev_surface() {
    local file="$1" filter="$2"
    [ -f "$file" ] || return 0
    local got
    got=$(jq -r "$filter" "$file" 2>/dev/null || echo "")
    [ -n "$got" ] || return 0
    if [ "$got" != "$WANT_DEV" ]; then
        echo "⚠️  dev surface drift: $file ($filter) = '$got', want '$WANT_DEV' (release + '$DEV_SUFFIX')"
        echo "    Run ./scripts/release/bump-plugin-version.sh to derive the dev version from release.json"
    fi
}

# ── Release channel: bare version only ────────────────────────────────────
release_surface internal/version/release.json '.version'
release_surface .claude-plugin/marketplace.json '.plugins[0].version'
release_surface plugin-src/.codex-plugin/plugin.json '.version'
release_surface plugin-src/.antigravity-plugin/plugin.json '.version'
release_surface plugin-src/.codebuddy-plugin/plugin.json '.version'

ROOT_NAME=$(jq -r '.name // empty' .claude-plugin/marketplace.json 2>/dev/null)
if [ -n "$ROOT_NAME" ] && [ "$ROOT_NAME" != "$RELEASE_MARKETPLACE_NAME" ]; then
    echo "❌ root marketplace name = '$ROOT_NAME', want release channel '$RELEASE_MARKETPLACE_NAME'"
    HARD_ERRORS=$((HARD_ERRORS + 1))
fi

# ── Dev channel: derived <release>-dev ────────────────────────────────────
dev_surface plugin-src/.claude-plugin/plugin.json '.version'
dev_surface plugin-src/.claude-plugin/marketplace.json '.plugins[0].version'

DEV_NAME=$(jq -r '.name // empty' plugin-src/.claude-plugin/marketplace.json 2>/dev/null)
if [ -n "$DEV_NAME" ] && [ "$DEV_NAME" != "$DEV_MARKETPLACE_NAME" ]; then
    echo "❌ plugin-src marketplace name = '$DEV_NAME', want dev channel '$DEV_MARKETPLACE_NAME'"
    HARD_ERRORS=$((HARD_ERRORS + 1))
fi

# ── Tag parity (informational; releases are tagged after the bump) ────────
if [ -n "$LATEST" ]; then
    if [ "$LATEST" != "$RELEASE" ]; then
        echo "⚠️  Version mismatch: latest tag=v$LATEST, release.json=$RELEASE"
        echo "    (Expected while preparing a release; bump-plugin-version.sh reconciles them.)"
    fi
else
    echo "ℹ️  check-version-sync: no git tag yet; compared dev carriers to release.json ($WANT_DEV)"
fi

if [ "$HARD_ERRORS" -gt 0 ]; then
    echo "❌ check-version-sync: $HARD_ERRORS hard error(s) — a release surface carries the dev identity"
    exit 1
fi

# Warn-only drift does not block commits (matching the hook's original contract)
exit 0
