#!/bin/bash
# Automated release script
#
# Purpose: Create and publish a new release with full validation
# Usage: ./scripts/release/release.sh <version> [--skip-checks] [--dry-run]
# Example: ./scripts/release/release.sh v2.0.3
# Example: ./scripts/release/release.sh v2.0.3 --dry-run
#
# This script:
# 0. Runs fast preconditions (branch, clean tree) - seconds, before anything slow
# 1. Runs pre-release validation (fail-closed, time-bounded - see BOUND below)
# 2. Updates marketplace.json version
# 3. Generates CHANGELOG entry
# 4. Commits version changes
# 5. Creates and pushes git tag
# 6. Triggers GitHub Actions release workflow
#
# PATH RESOLUTION: the repo root and the validator path are derived from this
# script's own location (BASH_SOURCE), never from $PWD, so the script behaves
# identically however it is invoked. The validator lives at
# scripts/release/pre-release-check.sh - NOT scripts/pre-release-check.sh.
#
# FAIL-CLOSED: if the validator is missing or unreadable the release aborts with
# a non-zero exit and an actionable message. There is no warn-and-continue
# fallback: an unvalidated release is never silently produced. The only way to
# bypass validation is the explicit --skip-checks flag.
#
# BOUND: the validation phase is wrapped in `timeout` (default 300s, override
# with RELEASE_VALIDATION_TIMEOUT). The validator runs the suite in `-short`
# mode, so the whole release finishes well inside the loop-driver's 10-minute
# watchdog instead of being killed mid-run and left half-finished.

set -e

# Resolve the repo root from this script's location, not the caller's $PWD.
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"

# Validation time budget in seconds (see BOUND above).
VALIDATION_TIMEOUT="${RELEASE_VALIDATION_TIMEOUT:-300}"

VERSION=$1
VERSION_NUM=${VERSION#v}  # Remove 'v' prefix
SKIP_CHECKS=""
DRY_RUN=""

# Parse optional flags
shift || true
while [ $# -gt 0 ]; do
    case "$1" in
        --skip-checks)
            SKIP_CHECKS="--skip-checks"
            ;;
        --dry-run)
            DRY_RUN="--dry-run"
            ;;
        *)
            echo "Error: Unknown option: $1"
            echo "Usage: ./scripts/release/release.sh v1.0.0 [--skip-checks] [--dry-run]"
            exit 1
            ;;
    esac
    shift
done

if [ -z "$VERSION" ]; then
    echo "Error: Version required"
    echo "Usage: ./scripts/release/release.sh v1.0.0 [--skip-checks] [--dry-run]"
    exit 1
fi

# Validate version format
if [[ ! "$VERSION" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[a-zA-Z0-9]+)?$ ]]; then
    echo "Error: Invalid version format. Use v1.0.0 or v1.0.0-beta"
    exit 1
fi

# Check if jq is installed
if ! command -v jq &> /dev/null; then
    echo "Error: jq is required but not installed"
    echo "Install with: sudo apt-get install jq (Ubuntu/Debian) or brew install jq (macOS)"
    exit 1
fi

# Operate from the repo root so every relative path below (git status,
# .claude-plugin/marketplace.json, CHANGELOG.md, ...) is anchored to the
# repository rather than to whatever directory the caller happened to be in.
cd "${REPO_ROOT}"

if [ -n "$DRY_RUN" ]; then
    echo "========================================"
    echo "DRY RUN MODE - No changes will be made"
    echo "========================================"
    echo ""
fi

echo "=== Release $VERSION ==="
echo ""

# ==================================================================
# STEP 1: Pre-Release Validation
# ==================================================================

if [ "$SKIP_CHECKS" != "--skip-checks" ]; then
    echo "Step 1: Running pre-release validation..."
    echo ""

    # ----------------------------------------------------------------
    # Step 1a: Fast preconditions (seconds) - BEFORE any long-running phase.
    # A dirty tree or a wrong branch must fail the release immediately, not
    # after the validator has spent minutes on vet/tests/build/smoke.
    # ----------------------------------------------------------------

    BRANCH=$(git rev-parse --abbrev-ref HEAD)
    if [[ "$BRANCH" != "main" && "$BRANCH" != "develop" ]]; then
        echo "❌ ERROR: Must be on main or develop branch (current: $BRANCH)"
        echo "    Release aborted before validation."
        exit 1
    fi

    if [ -n "$(git status --porcelain)" ]; then
        echo "❌ ERROR: Working directory not clean. Commit or stash changes."
        echo "    Run 'git status' to see the uncommitted changes."
        echo "    Release aborted before validation."
        exit 1
    fi

    echo "✓ Preconditions: on '$BRANCH' with a clean working tree"
    echo ""

    # ----------------------------------------------------------------
    # Step 1b: Pre-release validator - resolved from the repo root.
    # Fail closed: a missing validator aborts the release. There is no
    # warn-and-continue fallback (an unvalidated release is never produced).
    # ----------------------------------------------------------------

    PRE_RELEASE_CHECK="${REPO_ROOT}/scripts/release/pre-release-check.sh"

    if [ ! -f "$PRE_RELEASE_CHECK" ]; then
        echo "❌ ERROR: pre-release validator not found:"
        echo "    $PRE_RELEASE_CHECK"
        echo ""
        echo "Refusing to release without validation (fail-closed)."
        echo "Restore the validator, or bypass validation explicitly with --skip-checks (not recommended)."
        exit 1
    fi

    # Bounded: see BOUND in the header. Exit 124 from `timeout` means the
    # validator was killed at the budget rather than reporting a verdict.
    validation_rc=0
    timeout "$VALIDATION_TIMEOUT" bash "$PRE_RELEASE_CHECK" "$VERSION" || validation_rc=$?

    if [ "$validation_rc" -eq 0 ]; then
        echo ""
        echo "✓ Pre-release validation passed"
        echo ""
    elif [ "$validation_rc" -eq 124 ]; then
        echo ""
        echo "❌ Pre-release validation TIMED OUT after ${VALIDATION_TIMEOUT}s"
        echo ""
        echo "Raise the budget with RELEASE_VALIDATION_TIMEOUT=<seconds> if the"
        echo "suite legitimately needs longer, or fix the slow phase."
        exit 1
    else
        echo ""
        echo "❌ Pre-release validation failed (exit $validation_rc)"
        echo ""
        echo "Fix the issues above or run with --skip-checks to bypass (not recommended)"
        exit 1
    fi
else
    echo "⚠️  SKIPPING PRE-RELEASE CHECKS (--skip-checks flag used)"
    echo ""
fi

# Get current branch after validation
BRANCH=$(git rev-parse --abbrev-ref HEAD)

# ==================================================================
# STEP 2: Update Version Files
# ==================================================================

echo "Step 2: Updating version files..."
echo ""

# Update marketplace.json version
CURRENT_VERSION=$(jq -r '.plugins[0].version' .claude-plugin/marketplace.json)
echo "  Current version: v$CURRENT_VERSION"
echo "  Target version:  $VERSION ($VERSION_NUM)"
echo ""

if [ -n "$DRY_RUN" ]; then
    echo "[DRY RUN] Would call bump-plugin-version.sh --version $VERSION_NUM --non-interactive"
    echo ""
else
    bash scripts/release/bump-plugin-version.sh --version "$VERSION_NUM" --non-interactive
    echo ""

    # Verify channel parity (DEPLOY-002): release carriers are bare, dev
    # carriers are the derived <release>-dev. release.json is the anchor.
    RELEASE_JSON_VER=$(jq -r '.version' internal/version/release.json)
    MARKET_VER=$(jq -r '.plugins[0].version' .claude-plugin/marketplace.json)
    DEV_PLUGIN_VER=$(jq -r '.version' plugin-src/.claude-plugin/plugin.json 2>/dev/null || echo "N/A")
    DEV_MARKET_VER=$(jq -r '.plugins[0].version' plugin-src/.claude-plugin/marketplace.json 2>/dev/null || echo "N/A")
    if [ "$MARKET_VER" != "$RELEASE_JSON_VER" ]; then
        echo "ERROR: Release version mismatch after update: marketplace=$MARKET_VER release.json=$RELEASE_JSON_VER"
        exit 1
    fi
    if [ "$DEV_PLUGIN_VER" != "$RELEASE_JSON_VER-dev" ] || [ "$DEV_MARKET_VER" != "$RELEASE_JSON_VER-dev" ]; then
        echo "ERROR: Dev channel drift after update: plugin=$DEV_PLUGIN_VER marketplace=$DEV_MARKET_VER want=$RELEASE_JSON_VER-dev"
        exit 1
    fi
    echo "✓ Version channels verified: release=$RELEASE_JSON_VER, dev=$RELEASE_JSON_VER-dev"
    echo ""
fi

# ==================================================================
# STEP 3: Generate CHANGELOG Entry
# ==================================================================

echo "Step 3: Generating CHANGELOG entry..."
echo ""

if [ -n "$DRY_RUN" ]; then
    echo "[DRY RUN] Would generate CHANGELOG entry for $VERSION"
    if [ -f "scripts/release/generate-changelog-entry.sh" ]; then
        echo "[DRY RUN] Using: scripts/release/generate-changelog-entry.sh"
    else
        echo "[DRY RUN] Warning: scripts/release/generate-changelog-entry.sh not found"
        echo "[DRY RUN] Would require manual CHANGELOG update"
    fi
    echo ""
else
    # CHANGELOG generation is MANDATORY for releases
    if [ -f "scripts/release/generate-changelog-entry.sh" ]; then
        echo "Attempting automatic CHANGELOG generation..."
        if bash scripts/release/generate-changelog-entry.sh "$VERSION"; then
            echo "✓ CHANGELOG.md updated automatically"
            echo ""
        else
            echo ""
            echo "❌ ERROR: Automatic CHANGELOG generation failed"
            echo ""
            echo "CHANGELOG.md must be updated for release $VERSION."
            echo "Please manually add a CHANGELOG entry, then press Enter to continue..."
            echo "(Or press Ctrl+C to abort and fix the issue)"
            read

            # Verify CHANGELOG was actually updated
            if ! grep -q "\[$VERSION_NUM\]" CHANGELOG.md; then
                echo ""
                echo "❌ ERROR: CHANGELOG.md does not contain entry for [$VERSION_NUM]"
                echo "Release aborted - CHANGELOG entry is required"
                exit 1
            fi
            echo "✓ CHANGELOG.md entry verified"
            echo ""
        fi
    else
        echo "❌ ERROR: scripts/release/generate-changelog-entry.sh not found"
        echo ""
        echo "CHANGELOG.md must be updated for release $VERSION."
        echo "Please manually add a CHANGELOG entry, then press Enter to continue..."
        echo "(Or press Ctrl+C to abort)"
        read

        # Verify CHANGELOG was actually updated
        if ! grep -q "\[$VERSION_NUM\]" CHANGELOG.md; then
            echo ""
            echo "❌ ERROR: CHANGELOG.md does not contain entry for [$VERSION_NUM]"
            echo "Release aborted - CHANGELOG entry is required"
            exit 1
        fi
        echo "✓ CHANGELOG.md entry verified"
        echo ""
    fi
fi

# ==================================================================
# STEP 4: Commit Version Updates
# ==================================================================

echo "Step 4: Committing version updates..."
echo ""

# Every surface bump-plugin-version.sh writes must be staged here. A surface
# left out of this list stays dirty in the tree, so the tag is created on a
# commit WITHOUT it and the release workflow's version-consistency test fails
# (the Antigravity manifest was missing from this list until DEPLOY-006).
VERSION_SURFACES=(
    .claude-plugin/marketplace.json
    plugin-src/.claude-plugin/plugin.json
    plugin-src/.claude-plugin/marketplace.json
    plugin-src/.codex-plugin/plugin.json
    plugin-src/.antigravity-plugin/plugin.json
    internal/version/release.json
    CHANGELOG.md
)
if [ -f plugin-src/.codebuddy-plugin/plugin.json ]; then
    VERSION_SURFACES+=(plugin-src/.codebuddy-plugin/plugin.json)
fi

if [ -n "$DRY_RUN" ]; then
    echo "[DRY RUN] Would run: git add ${VERSION_SURFACES[*]}"
    echo "[DRY RUN] Would commit with message:"
    echo "    chore: release $VERSION"
    echo ""
    echo "    Update every version surface and CHANGELOG.md to version $VERSION_NUM."
    echo ""
else
    git add "${VERSION_SURFACES[@]}"
    git commit -m "chore: release $VERSION

Update every version surface (Claude, Codex, Antigravity, marketplace,
internal/version/release.json) and CHANGELOG.md to version $VERSION_NUM.

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
    echo "✓ Version updates committed"
    echo ""
fi

# ==================================================================
# STEP 5: Create Git Tag
# ==================================================================

echo "Step 5: Creating git tag..."
echo ""

if [ -n "$DRY_RUN" ]; then
    echo "[DRY RUN] Would create annotated tag: $VERSION"
    echo "[DRY RUN] Tag message: Release $VERSION"
    echo ""
else
    git tag -a "$VERSION" -m "Release $VERSION

See CHANGELOG.md for release notes.

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
    echo "✓ Tag $VERSION created"
    echo ""
fi

# ==================================================================
# STEP 6: Push to Remote
# ==================================================================

echo "Step 6: Pushing to remote..."
echo ""

if [ -n "$DRY_RUN" ]; then
    echo "[DRY RUN] Would run: git push origin $BRANCH"
    echo "[DRY RUN] Would run: git push origin $VERSION"
    echo ""
else
    git push origin "$BRANCH"
    git push origin "$VERSION"
    echo "✓ Pushed commits and tag to remote"
    echo ""
fi

# ==================================================================
# RELEASE COMPLETE
# ==================================================================

if [ -n "$DRY_RUN" ]; then
    echo "========================================="
    echo "DRY RUN COMPLETE - No changes were made"
    echo "========================================="
    echo ""
    echo "To perform the actual release, run:"
    echo "  ./scripts/release/release.sh $VERSION"
    echo ""
    echo "Summary of what would happen:"
    echo "  1. Update marketplace.json: v$CURRENT_VERSION → $VERSION_NUM"
    echo "  2. Generate/update CHANGELOG.md entry"
    echo "  3. Commit changes to $BRANCH branch"
    echo "  4. Create annotated tag: $VERSION"
    echo "  5. Push commits and tag to origin"
    echo "  6. Trigger GitHub Actions release workflow"
    echo ""
else
    echo "========================================="
    echo "Release $VERSION Complete"
    echo "========================================="
    echo ""
    echo "GitHub Actions will now:"
    echo "  1. Verify marketplace.json version"
    echo "  2. Build MCP server binaries (5 platforms)"
    echo "  3. Run smoke tests"
    echo "  4. Create GitHub Release"
    echo "  5. Upload release artifacts"
    echo ""
    echo "Monitor progress:"
    echo "  https://github.com/yaleh/meta-cc/actions"
    echo ""
    echo "Expected release URL:"
    echo "  https://github.com/yaleh/meta-cc/releases/tag/$VERSION"
    echo ""
fi
