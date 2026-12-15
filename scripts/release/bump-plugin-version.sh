#!/bin/bash
set -e

# Usage: ./scripts/bump-plugin-version.sh [patch|minor|major]
#        ./scripts/bump-plugin-version.sh --version X.Y.Z [--non-interactive]
#
# This script bumps the plugin version when plugin-src/ files change.
# It should be run ONLY when:
# - plugin-src/commands/*.md changes (e.g., /meta command logic)
# - plugin-src/agents/*.md changes (e.g., new/modified subagents)
#
# It should NOT be run when:
# - capabilities/ files change (content updates, not plugin API changes)
# - CLI/MCP code changes (separate versioning)

# Parse --version and --non-interactive flags before positional args
EXPLICIT_VERSION=""
NON_INTERACTIVE=""
POSITIONAL_ARGS=()

while [[ $# -gt 0 ]]; do
    case "$1" in
        --version)
            EXPLICIT_VERSION="$2"
            shift 2
            ;;
        --non-interactive)
            NON_INTERACTIVE="1"
            shift
            ;;
        *)
            POSITIONAL_ARGS+=("$1")
            shift
            ;;
    esac
done

# Restore positional args
set -- "${POSITIONAL_ARGS[@]:-}"

BUMP_TYPE=${1:-patch}  # Default to patch version

# If --version provided, validate format; otherwise validate bump type
if [ -n "$EXPLICIT_VERSION" ]; then
    if [[ ! "$EXPLICIT_VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
        echo "Error: Invalid version format '$EXPLICIT_VERSION'. Use X.Y.Z (e.g., 1.2.3)"
        exit 1
    fi
else
    # Validate bump type
    if [[ ! "$BUMP_TYPE" =~ ^(patch|minor|major)$ ]]; then
        echo "Error: Invalid bump type. Use: patch, minor, or major"
        echo "Usage: ./scripts/bump-plugin-version.sh [patch|minor|major]"
        exit 1
    fi
fi

# Check current branch (skip in non-interactive mode: release.sh manages branch checks)
if [ -z "$NON_INTERACTIVE" ]; then
    BRANCH=$(git rev-parse --abbrev-ref HEAD)
    if [[ "$BRANCH" != "main" && "$BRANCH" != "develop" ]]; then
        echo "Error: Must be on main or develop branch (current: $BRANCH)"
        exit 1
    fi
else
    BRANCH=$(git rev-parse --abbrev-ref HEAD)
fi

# Check working directory clean
# Skipped in --non-interactive mode: release.sh has already modified files; clean-dir guard is intentionally bypassed
if [ -z "$NON_INTERACTIVE" ] && [ -n "$(git status --porcelain)" ]; then
    echo "Error: Working directory not clean. Commit or stash changes first."
    exit 1
fi

# Check if jq is installed
if ! command -v jq &> /dev/null; then
    echo "Error: jq is required but not installed"
    echo "Install with: sudo apt-get install jq (Ubuntu/Debian) or brew install jq (macOS)"
    exit 1
fi

# Get current version from internal/version/release.json — the canonical
# RELEASE version. DEV carriers (plugin-src/.claude-plugin/{plugin,marketplace}.json)
# track this value with a "-dev" suffix derived by this script.
CURRENT=$(jq -r '.version' internal/version/release.json)
CURRENT=${CURRENT%-dev}
echo "Current release version: $CURRENT"

if [ -n "$EXPLICIT_VERSION" ]; then
    # Use explicitly provided version; skip bump arithmetic
    NEW_VERSION="$EXPLICIT_VERSION"
else
    # Parse version components
    IFS='.' read -r MAJOR MINOR PATCH <<< "$CURRENT"

    # Bump version based on type
    case $BUMP_TYPE in
        major)
            MAJOR=$((MAJOR + 1))
            MINOR=0
            PATCH=0
            ;;
        minor)
            MINOR=$((MINOR + 1))
            PATCH=0
            ;;
        patch)
            PATCH=$((PATCH + 1))
            ;;
    esac

    NEW_VERSION="${MAJOR}.${MINOR}.${PATCH}"
fi

# Dev identity = release version + "-dev" (derived; never a separate number).
DEV_VERSION="${NEW_VERSION}-dev"

echo "New release version: $NEW_VERSION (dev carriers: $NEW_VERSION-dev)"
echo ""

# Confirm with user (skipped in --non-interactive mode)
if [ -z "$NON_INTERACTIVE" ]; then
    echo "This will update README/release carriers to bare $NEW_VERSION:"
    echo "  - .claude-plugin/marketplace.json: $CURRENT → $NEW_VERSION"
    echo "  - internal/version/release.json: $CURRENT → $NEW_VERSION (embedded MCP server version)"
    echo "  - plugin-src/.codex-plugin/plugin.json: $CURRENT → $NEW_VERSION"
    echo "  - plugin-src/.antigravity-plugin/plugin.json: $CURRENT → $NEW_VERSION"
    if [ -f plugin-src/.codebuddy-plugin/plugin.json ]; then
        echo "  - plugin-src/.codebuddy-plugin/plugin.json: $CURRENT → $NEW_VERSION"
    else
        echo "  - plugin-src/.codebuddy-plugin/plugin.json: not shipped (CodeBuddy registration is MCP-only)"
    fi
    echo "and the DEV carriers to $NEW_VERSION-dev (this checkout's dogfood identity):"
    echo "  - plugin-src/.claude-plugin/plugin.json: $CURRENT-dev → $NEW_VERSION-dev"
    echo "  - plugin-src/.claude-plugin/marketplace.json: $CURRENT-dev → $NEW_VERSION-dev"
    echo ""
    echo "Press Enter to continue, or Ctrl+C to abort..."
    read
fi

# Update plugin-src/.claude-plugin/plugin.json version (DEV carrier: -dev)
echo "Updating plugin-src/.claude-plugin/plugin.json (dev carrier)..."
jq --arg ver "$DEV_VERSION" '.version = $ver' plugin-src/.claude-plugin/plugin.json > plugin-src/.claude-plugin/plugin.json.tmp
mv plugin-src/.claude-plugin/plugin.json.tmp plugin-src/.claude-plugin/plugin.json
echo "✓ plugin-src/.claude-plugin/plugin.json updated to $DEV_VERSION"

# Update marketplace.json version
echo "Updating marketplace.json..."
jq --arg ver "$NEW_VERSION" '.plugins[0].version = $ver' .claude-plugin/marketplace.json > .claude-plugin/marketplace.json.tmp
mv .claude-plugin/marketplace.json.tmp .claude-plugin/marketplace.json
echo "✓ marketplace.json updated to $NEW_VERSION"

# Update plugin-src/.claude-plugin/marketplace.json version (DEV carrier)
echo "Updating plugin-src/.claude-plugin/marketplace.json (dev carrier)..."
jq --arg ver "$DEV_VERSION" '.plugins[0].version = $ver' plugin-src/.claude-plugin/marketplace.json > plugin-src/.claude-plugin/marketplace.json.tmp
mv plugin-src/.claude-plugin/marketplace.json.tmp plugin-src/.claude-plugin/marketplace.json
echo "✓ plugin-src/.claude-plugin/marketplace.json updated to $DEV_VERSION"

# Update plugin-src/.codex-plugin/plugin.json version
# (the Codex plugin manager reads its version from THIS file, not from
# .claude-plugin/plugin.json or marketplace.json — keep them in lockstep)
echo "Updating plugin-src/.codex-plugin/plugin.json..."
jq --arg ver "$NEW_VERSION" '.version = $ver' plugin-src/.codex-plugin/plugin.json > plugin-src/.codex-plugin/plugin.json.tmp
mv plugin-src/.codex-plugin/plugin.json.tmp plugin-src/.codex-plugin/plugin.json
echo "✓ plugin-src/.codex-plugin/plugin.json updated to $NEW_VERSION"

# Update plugin-src/.antigravity-plugin/plugin.json version
# (the agy plugin manager reads its version from THIS manifest; the release
# consistency test and pre-release-check bind it to internal/version/release.json
# like every other shipped surface, so it must be bumped in the same step)
echo "Updating plugin-src/.antigravity-plugin/plugin.json..."
jq --arg ver "$NEW_VERSION" '.version = $ver' plugin-src/.antigravity-plugin/plugin.json > plugin-src/.antigravity-plugin/plugin.json.tmp
mv plugin-src/.antigravity-plugin/plugin.json.tmp plugin-src/.antigravity-plugin/plugin.json
echo "✓ plugin-src/.antigravity-plugin/plugin.json updated to $NEW_VERSION"

# Update plugin-src/.codebuddy-plugin/plugin.json when it ships.
# CodeBuddy has no published contract for locally built plugins, so meta-cc
# currently registers only the MCP row (plugin-src/.codebuddy-mcp.json, which
# carries no version). If a CodeBuddy plugin manifest is ever added, the
# launcher resolves the release asset from it and it becomes a version surface
# exactly like the agy manifest — so it is bumped here in the same step.
CODEBUDDY_PLUGIN="plugin-src/.codebuddy-plugin/plugin.json"
if [ -f "$CODEBUDDY_PLUGIN" ]; then
    echo "Updating $CODEBUDDY_PLUGIN..."
    jq --arg ver "$NEW_VERSION" '.version = $ver' "$CODEBUDDY_PLUGIN" > "$CODEBUDDY_PLUGIN.tmp"
    mv "$CODEBUDDY_PLUGIN.tmp" "$CODEBUDDY_PLUGIN"
    echo "✓ $CODEBUDDY_PLUGIN updated to $NEW_VERSION"
else
    echo "Note: $CODEBUDDY_PLUGIN is not shipped (CodeBuddy registration is MCP-only); nothing to bump."
fi

# Update internal/version/release.json — the embedded MCP server version
# (see internal/version/version.go and internal/release for the offline
# consistency checks that keep this in sync with every manifest above).
echo "Updating internal/version/release.json..."
jq --arg ver "$NEW_VERSION" '.version = $ver' internal/version/release.json > internal/version/release.json.tmp
mv internal/version/release.json.tmp internal/version/release.json
echo "✓ internal/version/release.json updated to $NEW_VERSION"
echo ""

# Fail closed if any surface still disagrees with its channel's expected
# version. Release carriers must be the bare version (a -dev suffix here is
# always wrong); dev carriers must be exactly <release>-dev.
RELEASE_SURFACES=(
    ".claude-plugin/marketplace.json:.plugins[0].version"
    "plugin-src/.codex-plugin/plugin.json:.version"
    "plugin-src/.antigravity-plugin/plugin.json:.version"
    "$CODEBUDDY_PLUGIN:.version"
    "internal/version/release.json:.version"
)
DEV_SURFACES=(
    "plugin-src/.claude-plugin/plugin.json:.version"
    "plugin-src/.claude-plugin/marketplace.json:.plugins[0].version"
)
for surface in "${RELEASE_SURFACES[@]}"; do
    file="${surface%%:*}"
    filter="${surface#*:}"
    [ -f "$file" ] || continue
    got=$(jq -r "$filter" "$file")
    if [ "$got" != "$NEW_VERSION" ]; then
        echo "Error: release surface $file ($filter) = '$got', expected bare '$NEW_VERSION'" >&2
        exit 1
    fi
done
for surface in "${DEV_SURFACES[@]}"; do
    file="${surface%%:*}"
    filter="${surface#*:}"
    [ -f "$file" ] || continue
    got=$(jq -r "$filter" "$file")
    if [ "$got" != "$DEV_VERSION" ]; then
        echo "Error: dev surface $file ($filter) = '$got', expected '$DEV_VERSION'" >&2
        exit 1
    fi
done
echo "✓ release surfaces agree on $NEW_VERSION; dev surfaces agree on $DEV_VERSION"

# Commit changes
# Skipped in --non-interactive mode: release.sh owns the release commit
if [ -z "$NON_INTERACTIVE" ]; then
    echo "Committing version bump..."
    git add plugin-src/.claude-plugin/plugin.json .claude-plugin/marketplace.json plugin-src/.claude-plugin/marketplace.json plugin-src/.codex-plugin/plugin.json plugin-src/.antigravity-plugin/plugin.json internal/version/release.json
    if [ -f "$CODEBUDDY_PLUGIN" ]; then
        git add "$CODEBUDDY_PLUGIN"
    fi
    git commit -m "chore: bump plugin version to $NEW_VERSION

Updated plugin.json and marketplace.json version.

This version bump reflects changes to plugin-src/ plugin structure
(commands or agents), not capabilities content updates.

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
    echo "✓ Version bump committed"
    echo ""
fi

echo "=== Plugin Version Bumped ==="
echo ""
echo "Next steps:"
echo "  1. Review the commit: git show HEAD"
echo "  2. Push to remote: git push origin $BRANCH"
echo ""
echo "Note: This only updates the plugin version."
echo "To create a full release (CLI + MCP + Plugin), use:"
echo "  ./scripts/release.sh v$NEW_VERSION"
