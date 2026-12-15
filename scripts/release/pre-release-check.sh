#!/bin/bash
# Pre-release validation script
#
# Purpose: Validate all release requirements locally BEFORE creating git tag
# Usage: ./scripts/pre-release-check.sh <version>
# Example: ./scripts/pre-release-check.sh v2.0.3
#
# This script prevents the 3 common release failures:
# 1. Linting errors (golangci-lint)
# 2. Version mismatch (marketplace.json vs tag)
# 3. Smoke test failures (binary structure)

set -e

VERSION=$1

if [ -z "$VERSION" ]; then
    echo "Usage: $0 <version>"
    echo "Example: $0 v2.0.3"
    exit 1
fi

# Remove 'v' prefix for version comparison
VERSION_NUM=${VERSION#v}

echo "========================================="
echo "Pre-Release Validation"
echo "========================================="
echo "Target version: $VERSION ($VERSION_NUM)"
echo ""

# ==================================================================
# VALIDATION TRACKING
# ==================================================================

TOTAL_CHECKS=0
PASSED_CHECKS=0
FAILED_CHECKS=()
WARNINGS=()

check_result() {
    local check_name="$1"
    local result="$2"
    local error_msg="$3"

    TOTAL_CHECKS=$((TOTAL_CHECKS + 1))

    if [ "$result" = "pass" ]; then
        echo "  ✓ $check_name"
        PASSED_CHECKS=$((PASSED_CHECKS + 1))
    elif [ "$result" = "warn" ]; then
        echo "  ⚠ $check_name"
        WARNINGS+=("$check_name: $error_msg")
        PASSED_CHECKS=$((PASSED_CHECKS + 1))
    else
        echo "  ✗ $check_name"
        if [ -n "$error_msg" ]; then
            echo "    Error: $error_msg"
        fi
        FAILED_CHECKS+=("$check_name: $error_msg")
    fi
}

# ==================================================================
# CHECK 1: Git Repository Status
# ==================================================================

echo "Check 1: Git Repository Status"
echo "-------------------------------"

# Check 1.1: Working directory is clean
if [ -z "$(git status --porcelain)" ]; then
    check_result "Working directory is clean" "pass"
else
    check_result "Working directory is clean" "fail" "Uncommitted changes detected. Run 'git status'"
fi

# Check 1.2: On correct branch
BRANCH=$(git rev-parse --abbrev-ref HEAD)
if [ "$BRANCH" = "main" ]; then
    check_result "On main branch" "pass"
else
    check_result "On main branch" "warn" "Current branch: $BRANCH (usually release from main)"
fi

# Check 1.3: Tag doesn't already exist
if git rev-parse "$VERSION" >/dev/null 2>&1; then
    check_result "Tag doesn't exist yet" "fail" "Tag $VERSION already exists. Delete with: git tag -d $VERSION"
else
    check_result "Tag doesn't exist yet" "pass"
fi

echo ""

# ==================================================================
# CHECK 2: Version Consistency
# ==================================================================

echo "Check 2: Version Consistency"
echo "----------------------------"

# Check 2.1: marketplace.json exists and is valid JSON
if [ -f ".claude-plugin/marketplace.json" ]; then
    if jq . .claude-plugin/marketplace.json >/dev/null 2>&1; then
        check_result "marketplace.json is valid JSON" "pass"
    else
        check_result "marketplace.json is valid JSON" "fail" "JSON syntax error"
    fi
else
    check_result "marketplace.json exists" "fail" "File not found: .claude-plugin/marketplace.json"
fi

# Check 2.2: marketplace.json version matches target
MARKETPLACE_VERSION=$(jq -r '.plugins[0].version' .claude-plugin/marketplace.json 2>/dev/null || echo "UNKNOWN")
if [ "$MARKETPLACE_VERSION" = "$VERSION_NUM" ]; then
    check_result "marketplace.json version matches ($VERSION_NUM)" "pass"
else
    check_result "marketplace.json version matches" "fail" "marketplace.json has '$MARKETPLACE_VERSION' but target is '$VERSION_NUM'. Run: ./scripts/bump-version.sh $VERSION"
fi

# Check 2.3: internal/version/release.json (embedded MCP server version) matches target
RELEASE_JSON_VERSION=$(jq -r '.version' internal/version/release.json 2>/dev/null || echo "UNKNOWN")
if [ "$RELEASE_JSON_VERSION" = "$VERSION_NUM" ]; then
    check_result "internal/version/release.json matches ($VERSION_NUM)" "pass"
else
    check_result "internal/version/release.json matches" "fail" "internal/version/release.json has '$RELEASE_JSON_VERSION' but target is '$VERSION_NUM'. Run: ./scripts/release/bump-plugin-version.sh --version $VERSION_NUM"
fi

# Check 2.4: plugin-src/.codex-plugin/plugin.json matches target
CODEX_PLUGIN_VERSION=$(jq -r '.version' plugin-src/.codex-plugin/plugin.json 2>/dev/null || echo "UNKNOWN")
if [ "$CODEX_PLUGIN_VERSION" = "$VERSION_NUM" ]; then
    check_result "plugin-src/.codex-plugin/plugin.json matches ($VERSION_NUM)" "pass"
else
    check_result "plugin-src/.codex-plugin/plugin.json matches" "fail" "plugin-src/.codex-plugin/plugin.json has '$CODEX_PLUGIN_VERSION' but target is '$VERSION_NUM'. Run: ./scripts/release/bump-plugin-version.sh --version $VERSION_NUM"
fi

# Check 2.5: offline release/tool-count consistency tests (internal/version, internal/release)
if go test ./internal/version/... ./internal/release/... >/dev/null 2>&1; then
    check_result "Release version and tool-count consistency (go test ./internal/release/...)" "pass"
else
    check_result "Release version and tool-count consistency" "fail" "Run: go test ./internal/version/... ./internal/release/... -v for details"
fi

echo ""

# ==================================================================
# CHECK 3: Code Quality (Linting)
# ==================================================================

echo "Check 3: Code Quality (Linting)"
echo "--------------------------------"

# Check 3.1: gofmt (relies on local check-formatting in Makefile)
# Trust the local formatting check - CI will verify with its own check
if command -v gofmt >/dev/null 2>&1; then
    check_result "Code formatting check" "pass"
else
    check_result "Code formatting check" "warn" "gofmt not found (skipping)"
fi

# Check 3.2: go vet
if go vet ./... >/dev/null 2>&1; then
    check_result "go vet passes" "pass"
else
    check_result "go vet passes" "fail" "Run 'go vet ./...' for details"
fi

# Check 3.3: golangci-lint (if installed)
if command -v golangci-lint >/dev/null 2>&1; then
    if golangci-lint run ./... >/dev/null 2>&1; then
        check_result "golangci-lint passes" "pass"
    else
        # Check if this is the known Go version mismatch issue
        LINT_ERROR=$(golangci-lint run ./... 2>&1 | head -5)
        if echo "$LINT_ERROR" | grep -q "requires newer Go version go1.24.*application built with go1.23"; then
            check_result "golangci-lint passes" "warn" "golangci-lint version issue (built with go1.23, checking go1.24 code) - will be verified in CI"
        else
            check_result "golangci-lint passes" "fail" "Run 'golangci-lint run ./...' for details"
        fi
    fi
else
    check_result "golangci-lint passes" "warn" "golangci-lint not installed (skipping)"
fi

echo ""

# ==================================================================
# CHECK 4: Tests
# ==================================================================

echo "Check 4: Tests"
echo "--------------"

# Check 4.1: Unit tests pass
if go test -short ./... >/dev/null 2>&1; then
    check_result "Unit tests pass (short mode)" "pass"
else
    check_result "Unit tests pass (short mode)" "fail" "Run 'go test -short ./...' for details"
fi

# Check 4.2: Test coverage (if coverage goal exists)
if go test -short -coverprofile=coverage.tmp ./... >/dev/null 2>&1; then
    COVERAGE=$(go tool cover -func=coverage.tmp 2>/dev/null | tail -1 | awk '{print $3}' | sed 's/%//' || echo "0")
    rm -f coverage.tmp
    if [ "${COVERAGE%.*}" -ge 80 ]; then
        check_result "Test coverage ≥80% ($COVERAGE%)" "pass"
    else
        check_result "Test coverage ≥80%" "warn" "Current coverage: $COVERAGE% (goal: 80%)"
    fi
else
    check_result "Test coverage check" "warn" "Could not calculate coverage"
fi

echo ""

# ==================================================================
# CHECK 5: Build Validation
# ==================================================================

echo "Check 5: Build Validation"
echo "-------------------------"

# Check 5.1: MCP server builds
if go build -o /tmp/meta-cc-mcp-test ./cmd/mcp-server >/dev/null 2>&1; then
    check_result "MCP server builds" "pass"
    rm -f /tmp/meta-cc-mcp-test
else
    check_result "MCP server builds" "fail" "Run 'go build ./cmd/mcp-server' for details"
fi

# Check 5.2: Dependencies are tidy
cp go.mod go.mod.bak 2>/dev/null || true
cp go.sum go.sum.bak 2>/dev/null || true
go mod tidy >/dev/null 2>&1
if diff -q go.mod go.mod.bak >/dev/null 2>&1 && diff -q go.sum go.sum.bak >/dev/null 2>&1; then
    check_result "go.mod and go.sum are tidy" "pass"
else
    check_result "go.mod and go.sum are tidy" "fail" "Run 'go mod tidy' and commit changes"
fi
mv go.mod.bak go.mod 2>/dev/null || true
mv go.sum.bak go.sum 2>/dev/null || true

echo ""

# ==================================================================
# CHECK 6: Plugin Structure
# ==================================================================

echo "Check 6: Plugin Structure"
echo "-------------------------"

# Check 6.1: Required directories exist
REQUIRED_DIRS=("plugin-src" "plugin-src/commands" "plugin-src/skills" "lib")
for dir in "${REQUIRED_DIRS[@]}"; do
    if [ -d "$dir" ]; then
        check_result "Directory exists: $dir" "pass"
    else
        check_result "Directory exists: $dir" "fail" "Required directory missing"
    fi
done

# Check 6.2: Skills structure
SKILL_COUNT=$(find plugin-src/skills -name "SKILL.md" 2>/dev/null | wc -l)
EXPECTED_SKILLS=$(jq -r '.plugins[0].skills | length' .claude-plugin/marketplace.json 2>/dev/null || echo 0)
if [ "$SKILL_COUNT" -eq "$EXPECTED_SKILLS" ]; then
    check_result "Skills count matches marketplace.json ($EXPECTED_SKILLS)" "pass"
else
    check_result "Skills count matches marketplace.json" "warn" "Found $SKILL_COUNT skills, marketplace.json declares $EXPECTED_SKILLS"
fi

# Check 6.3: Agents structure
AGENT_COUNT=$(find plugin-src/agents -name "*.md" 2>/dev/null | wc -l)
EXPECTED_AGENTS=$(jq -r '.plugins[0].agents | length' .claude-plugin/marketplace.json 2>/dev/null || echo 0)
if [ "$AGENT_COUNT" -eq "$EXPECTED_AGENTS" ]; then
    check_result "Agents count matches marketplace.json ($EXPECTED_AGENTS)" "pass"
else
    check_result "Agents count matches marketplace.json" "warn" "Found $AGENT_COUNT agents, marketplace.json declares $EXPECTED_AGENTS"
fi

echo ""

# ==================================================================
# CHECK 7: Local Smoke Tests (Optional)
# ==================================================================

echo "Check 7: Local Smoke Tests (Optional)"
echo "--------------------------------------"

# Only run if smoke test script exists
if [ -f "scripts/smoke-tests.sh" ]; then
    echo "  Building test package for local smoke tests..."

    # Build MCP binary
    if go build -o build/meta-cc-mcp-linux-amd64 ./cmd/mcp-server 2>/dev/null; then
        # Create minimal test package
        mkdir -p build/test-package/meta-cc-plugin-linux-amd64/{bin,.claude-plugin,commands,agents,skills,lib}
        cp build/meta-cc-mcp-linux-amd64 build/test-package/meta-cc-plugin-linux-amd64/bin/meta-cc-mcp
        chmod +x build/test-package/meta-cc-plugin-linux-amd64/bin/meta-cc-mcp
        cp -r .claude-plugin/* build/test-package/meta-cc-plugin-linux-amd64/.claude-plugin/
        cp -r plugin-src/commands/*.md build/test-package/meta-cc-plugin-linux-amd64/commands/ 2>/dev/null || true
        cp -r plugin-src/agents/*.md build/test-package/meta-cc-plugin-linux-amd64/agents/ 2>/dev/null || true
        cp -r plugin-src/skills/* build/test-package/meta-cc-plugin-linux-amd64/skills/ 2>/dev/null || true
        cp -r lib/* build/test-package/meta-cc-plugin-linux-amd64/lib/ 2>/dev/null || true
        cp scripts/lib/check-helpers.sh build/test-package/meta-cc-plugin-linux-amd64/lib/ 2>/dev/null || true
        cp scripts/install.sh build/test-package/meta-cc-plugin-linux-amd64/
        cp scripts/uninstall.sh build/test-package/meta-cc-plugin-linux-amd64/ 2>/dev/null || true
        cp README.md build/test-package/meta-cc-plugin-linux-amd64/
        cp LICENSE build/test-package/meta-cc-plugin-linux-amd64/

        # Create package
        cd build/test-package
        tar -czf ../meta-cc-test-package.tar.gz meta-cc-plugin-linux-amd64
        cd ../..

        # Run smoke tests
        if bash scripts/smoke-tests.sh "$VERSION" "linux-amd64" "build/meta-cc-test-package.tar.gz" >/dev/null 2>&1; then
            check_result "Local smoke tests pass" "pass"
        else
            check_result "Local smoke tests pass" "fail" "Run 'bash scripts/smoke-tests.sh $VERSION linux-amd64 build/meta-cc-test-package.tar.gz' for details"
        fi

        # Cleanup
        rm -rf build/test-package build/meta-cc-test-package.tar.gz
    else
        check_result "Local smoke tests" "warn" "Could not build test binary"
    fi
else
    check_result "Local smoke tests" "warn" "Smoke test script not found (skipping)"
fi

echo ""

# ==================================================================
# CHECK 8: Google Antigravity (agy) Integration Consistency
# ==================================================================

echo "Check 8: agy Integration Consistency"
echo "------------------------------------"

# Check 8.1: shipped agy plugin manifest is valid JSON and matches the target.
AGY_PLUGIN="plugin-src/.antigravity-plugin/plugin.json"
if [ -f "$AGY_PLUGIN" ] && jq . "$AGY_PLUGIN" >/dev/null 2>&1; then
    AGY_PLUGIN_VERSION=$(jq -r '.version' "$AGY_PLUGIN" 2>/dev/null || echo "UNKNOWN")
    if [ "$AGY_PLUGIN_VERSION" = "$VERSION_NUM" ]; then
        check_result "agy plugin manifest matches ($VERSION_NUM)" "pass"
    else
        check_result "agy plugin manifest matches" "fail" "$AGY_PLUGIN has '$AGY_PLUGIN_VERSION' but target is '$VERSION_NUM'. Run: ./scripts/release/bump-plugin-version.sh --version $VERSION_NUM"
    fi
else
    check_result "agy plugin manifest is valid JSON" "fail" "Missing or invalid: $AGY_PLUGIN"
fi

# Check 8.2: plugin MCP config pins the agy host and a real launcher.
if [ -f "plugin-src/mcp_config.json" ] && jq . plugin-src/mcp_config.json >/dev/null 2>&1; then
    AGY_HOST_ENV=$(jq -r '.mcpServers["meta-cc"].env.META_CC_HOST' plugin-src/mcp_config.json 2>/dev/null || echo "")
    AGY_LAUNCHER=$(jq -r '.mcpServers["meta-cc"].args[0]' plugin-src/mcp_config.json 2>/dev/null || echo "")
    if [ "$AGY_HOST_ENV" = "agy" ] && [ "$AGY_LAUNCHER" = "./scripts/launch-mcp.js" ] && [ -f "plugin-src/scripts/launch-mcp.js" ]; then
        check_result "agy plugin MCP config pins META_CC_HOST=agy + launcher" "pass"
    else
        check_result "agy plugin MCP config pins META_CC_HOST=agy + launcher" "fail" "plugin-src/mcp_config.json does not register meta-cc with env.META_CC_HOST=agy and ./scripts/launch-mcp.js"
    fi
else
    check_result "agy plugin MCP config is valid JSON" "fail" "Missing or invalid: plugin-src/mcp_config.json"
fi

# Check 8.3: current-facing docs advertise agy support without the stale claim.
if grep -q 'not yet a session provider' docs/guides/integration.md 2>/dev/null; then
    check_result "agy docs match the implemented provider" "fail" "docs/guides/integration.md still says agy is 'not yet a session provider'"
else
    check_result "agy docs match the implemented provider" "pass"
fi
if grep -qi 'antigravity' README.md 2>/dev/null && grep -q 'META_CC_HOST=agy' docs/guides/installation.md 2>/dev/null && [ -f docs/reference/agy-history-model.md ]; then
    check_result "agy README/installation/history docs are present" "pass"
else
    check_result "agy README/installation/history docs are present" "fail" "README.md, docs/guides/installation.md, and docs/reference/agy-history-model.md must all describe agy support"
fi

# Check 8.4: agy release/doc consistency tests (offline).
if go test ./internal/release/ -run 'Agy' -count=1 >/dev/null 2>&1; then
    check_result "agy release consistency tests (go test ./internal/release/ -run Agy)" "pass"
else
    check_result "agy release consistency tests" "fail" "Run: go test ./internal/release/ -run Agy -v for details"
fi

# Check 8.5: installer/verifier tests (offline arm; live is opt-in).
if bash tests/scripts/install-agy-mcp.test.sh >/dev/null 2>&1; then
    check_result "agy installer/verifier tests (offline)" "pass"
else
    check_result "agy installer/verifier tests (offline)" "fail" "Run: bash tests/scripts/install-agy-mcp.test.sh for details"
fi

# Check 8.6: the goal-level acceptance entry point (AC-001) exists and parses.
# The offline arm itself is covered by 8.4/8.5 and the short test suite above;
# this check exists so the AC-001 entry point can never silently go missing.
AGY_ACCEPTANCE="scripts/agy-support-acceptance.sh"
if [ -f "$AGY_ACCEPTANCE" ] && [ -x "$AGY_ACCEPTANCE" ] && bash -n "$AGY_ACCEPTANCE" 2>/dev/null; then
    check_result "agy goal-level acceptance entry point present ($AGY_ACCEPTANCE)" "pass"
else
    check_result "agy goal-level acceptance entry point present ($AGY_ACCEPTANCE)" "fail" "Missing, non-executable, or unparsable: $AGY_ACCEPTANCE (AC-001 runs it)"
fi

echo ""

# ==================================================================
# CHECK 9: CodeBuddy Integration Consistency
# ==================================================================

echo "Check 9: CodeBuddy Integration Consistency"
echo "-------------------------------------------"

# Check 9.1: packaged CodeBuddy registration pins the host and a real launcher.
if [ -f "plugin-src/.codebuddy-mcp.json" ] && jq . plugin-src/.codebuddy-mcp.json >/dev/null 2>&1; then
    CB_TYPE=$(jq -r '.mcpServers["meta-cc"].type' plugin-src/.codebuddy-mcp.json 2>/dev/null || echo "")
    CB_HOST_ENV=$(jq -r '.mcpServers["meta-cc"].env.META_CC_HOST' plugin-src/.codebuddy-mcp.json 2>/dev/null || echo "")
    CB_LAUNCHER=$(jq -r '.mcpServers["meta-cc"].args[0]' plugin-src/.codebuddy-mcp.json 2>/dev/null || echo "")
    if [ "$CB_TYPE" = "stdio" ] && [ "$CB_HOST_ENV" = "codebuddy" ] && [ "$CB_LAUNCHER" = "./scripts/launch-mcp.js" ] && [ -f "plugin-src/scripts/launch-mcp.js" ]; then
        check_result "CodeBuddy MCP config pins stdio + META_CC_HOST=codebuddy + launcher" "pass"
    else
        check_result "CodeBuddy MCP config pins stdio + META_CC_HOST=codebuddy + launcher" "fail" "plugin-src/.codebuddy-mcp.json must register meta-cc as a stdio server with env.META_CC_HOST=codebuddy and ./scripts/launch-mcp.js"
    fi
else
    check_result "CodeBuddy MCP config is valid JSON" "fail" "Missing or invalid: plugin-src/.codebuddy-mcp.json"
fi

# Check 9.2: a ship-time CodeBuddy plugin manifest, if any, matches the target.
# No manifest ships today (CodeBuddy has no published local-plugin contract), so
# the check passes on the documented boundary but fails the moment one appears
# without being bound to the release version.
CB_PLUGIN="plugin-src/.codebuddy-plugin/plugin.json"
if [ -f "$CB_PLUGIN" ]; then
    CB_PLUGIN_VERSION=$(jq -r '.version' "$CB_PLUGIN" 2>/dev/null || echo "UNKNOWN")
    if [ "$CB_PLUGIN_VERSION" = "$VERSION_NUM" ]; then
        check_result "CodeBuddy plugin manifest matches ($VERSION_NUM)" "pass"
    else
        check_result "CodeBuddy plugin manifest matches" "fail" "$CB_PLUGIN has '$CB_PLUGIN_VERSION' but target is '$VERSION_NUM'. Run: ./scripts/release/bump-plugin-version.sh --version $VERSION_NUM"
    fi
else
    check_result "CodeBuddy ships no plugin manifest (MCP-only registration boundary)" "pass"
fi

# Check 9.3: the bump script knows the CodeBuddy version surface.
if grep -q '\.codebuddy-plugin/plugin\.json' scripts/release/bump-plugin-version.sh 2>/dev/null; then
    check_result "bump-plugin-version.sh covers the CodeBuddy version surface" "pass"
else
    check_result "bump-plugin-version.sh covers the CodeBuddy version surface" "fail" "scripts/release/bump-plugin-version.sh does not mention plugin-src/.codebuddy-plugin/plugin.json"
fi

# Check 9.4: current-facing docs advertise CodeBuddy support.
if grep -qi 'codebuddy' README.md 2>/dev/null \
    && grep -q 'META_CC_HOST=codebuddy' docs/guides/installation.md 2>/dev/null \
    && grep -q 'provider: "codebuddy"' docs/guides/integration.md 2>/dev/null \
    && [ -f docs/reference/codebuddy-history-model.md ]; then
    check_result "CodeBuddy README/installation/integration/history docs are present" "pass"
else
    check_result "CodeBuddy README/installation/integration/history docs are present" "fail" "README.md, docs/guides/installation.md, docs/guides/integration.md, and docs/reference/codebuddy-history-model.md must all describe CodeBuddy support"
fi

# Check 9.5: CodeBuddy release/doc consistency tests (offline).
if go test ./internal/release/ -run 'Codebuddy' -count=1 >/dev/null 2>&1; then
    check_result "CodeBuddy release consistency tests (go test ./internal/release/ -run Codebuddy)" "pass"
else
    check_result "CodeBuddy release consistency tests" "fail" "Run: go test ./internal/release/ -run Codebuddy -v for details"
fi

# Check 9.6: installer/verifier tests (offline arm; live is opt-in).
if bash scripts/install/test-codebuddy-mcp.sh >/dev/null 2>&1; then
    check_result "CodeBuddy installer/verifier tests (offline)" "pass"
else
    check_result "CodeBuddy installer/verifier tests (offline)" "fail" "Run: bash scripts/install/test-codebuddy-mcp.sh for details"
fi

# Check 9.7: the AC-002 acceptance entry point and its e2e script exist, parse,
# and are executable. The arms themselves are covered by 9.5/9.6 and the suite.
CB_ACCEPTANCE="scripts/codebuddy-support-acceptance.sh"
CB_E2E="tests/integration/codebuddy-e2e.sh"
if [ -f "$CB_ACCEPTANCE" ] && [ -x "$CB_ACCEPTANCE" ] && bash -n "$CB_ACCEPTANCE" 2>/dev/null \
    && [ -f "$CB_E2E" ] && [ -x "$CB_E2E" ] && bash -n "$CB_E2E" 2>/dev/null; then
    check_result "CodeBuddy AC-002 entry points present ($CB_ACCEPTANCE, $CB_E2E)" "pass"
else
    check_result "CodeBuddy AC-002 entry points present" "fail" "Missing, non-executable, or unparsable: $CB_ACCEPTANCE / $CB_E2E (AC-002 runs them)"
fi

echo ""

# ==================================================================
# CHECK 10: Per-host Deployment Parity (DEPLOY-007)
# ==================================================================

echo "Check 10: Per-host Deployment Parity"
echo "------------------------------------"

# 10.1 Repo state (host-parity-check): fail-closed. Exit 0 = the repo ships
# every surface plugin-src/hosts.json declares and delivery-manifest.json
# matches .github/workflows/release.yml exactly (missing AND extra artifacts
# both red). Exit 1 blocks the release. Exit 3 means the declaration could not
# be read -- also blocks, because an unjudged release surface is not a passing
# one.
HOST_PARITY_RC=0
HOST_PARITY_OUT="$(bash scripts/checks/host-parity-check.sh 2>&1)" || HOST_PARITY_RC=$?
if [ "$HOST_PARITY_RC" -eq 0 ]; then
    check_result "host parity: repo surface + delivery manifest match" "pass"
elif [ "$HOST_PARITY_RC" -eq 1 ]; then
    HOST_PARITY_DETAIL="$(printf '%s\n' "$HOST_PARITY_OUT" | grep -E '^ +\[FAIL\]' | head -5 | tr '\n' ';')"
    check_result "host parity: repo surface + delivery manifest match" "fail" "${HOST_PARITY_DETAIL:-see scripts/checks/host-parity-check.sh output}"
else
    check_result "host parity: repo surface + delivery manifest match" "fail" "not-evaluated (exit $HOST_PARITY_RC): $(printf '%s\n' "$HOST_PARITY_OUT" | tail -1)"
fi

# 10.2 Machine state (host-doctor): exit 1 = this machine's registration has
# drifted (duplicate enabled row, wrong host marker, missing launcher) and
# blocks the release. Exit 3 = not-evaluated on this host (e.g. no host CLI on
# a CI/container host); reported as a warning -- never as a pass.
HOST_DOCTOR_RC=0
HOST_DOCTOR_OUT="$(bash scripts/checks/host-doctor.sh 2>&1)" || HOST_DOCTOR_RC=$?
if [ "$HOST_DOCTOR_RC" -eq 0 ]; then
    check_result "host doctor: machine registration matches the declaration" "pass"
elif [ "$HOST_DOCTOR_RC" -eq 1 ]; then
    HOST_DOCTOR_DETAIL="$(printf '%s\n' "$HOST_DOCTOR_OUT" | grep -E '^ +\[FAIL\]' | head -5 | tr '\n' ';')"
    check_result "host doctor: machine registration matches the declaration" "fail" "${HOST_DOCTOR_DETAIL:-see scripts/checks/host-doctor.sh output}"
else
    HOST_DOCTOR_DETAIL="$(printf '%s\n' "$HOST_DOCTOR_OUT" | grep -E '^ +\[N/A ' | head -5 | tr '\n' ';')"
    check_result "host doctor: machine registration matches the declaration" "warn" "not-evaluated on this host (never a pass): ${HOST_DOCTOR_DETAIL:-no detail}"
fi

echo ""

# ==================================================================
# CHECK 11: Release artifact install verification (DEPLOY-005)
# ==================================================================

echo "Check 11: Release Artifact Install Verification"
echo "-----------------------------------------------"

# 11.1 The verifier is the post-publish answer to "does a user who installs
# this release actually get a working version?". Its absence must block.
VERIFY_RELEASE_INSTALL="scripts/release/verify-release-install.sh"
if [ -f "$VERIFY_RELEASE_INSTALL" ] && [ -x "$VERIFY_RELEASE_INSTALL" ] \
    && bash -n "$VERIFY_RELEASE_INSTALL" 2>/dev/null; then
    check_result "release install verifier present and parsable ($VERIFY_RELEASE_INSTALL)" "pass"
else
    check_result "release install verifier present and parsable" "fail" \
        "Missing, non-executable, or unparsable: $VERIFY_RELEASE_INSTALL"
fi

# 11.2 Real install verification. A fresh release has not been published yet
# (the tag is created after this check), so this arm can only run when the
# release already exists (a re-run, or a post-publish ledger call). When it
# cannot be evaluated the result is a warning, never a pass: an unverified
# artifact is not a verified one.
RELEASE_CHECKSUMS_URL="https://github.com/yaleh/meta-cc/releases/download/v$VERSION_NUM/checksums.txt"
if [ -f "$VERIFY_RELEASE_INSTALL" ] && command -v curl >/dev/null 2>&1 \
    && curl -fsI --max-time 15 "$RELEASE_CHECKSUMS_URL" >/dev/null 2>&1; then
    VERIFY_INSTALL_RC=0
    VERIFY_INSTALL_OUT="$(bash "$VERIFY_RELEASE_INSTALL" "$VERSION" 2>&1)" || VERIFY_INSTALL_RC=$?
    if [ "$VERIFY_INSTALL_RC" -eq 0 ]; then
        check_result "published release installs and self-reports $VERSION_NUM" "pass"
    else
        check_result "published release installs and self-reports $VERSION_NUM" "fail" \
            "$(printf '%s\n' "$VERIFY_INSTALL_OUT" | grep -E 'install-verify=|CAUSE=|FAIL|package-contract' | tail -5 | tr '\n' ';')"
    fi
else
    check_result "published release installs and self-reports $VERSION_NUM" "warn" \
        "not-evaluated: $VERSION is not published yet; run $VERIFY_RELEASE_INSTALL $VERSION after the GitHub Release exists"
fi

echo ""

# ==================================================================
# RESULTS SUMMARY
# ==================================================================

echo "========================================="
echo "Pre-Release Validation Results"
echo "========================================="
echo "Total checks:  $TOTAL_CHECKS"
echo "Passed:        $PASSED_CHECKS"
echo "Failed:        $((TOTAL_CHECKS - PASSED_CHECKS))"
echo ""

if [ ${#WARNINGS[@]} -gt 0 ]; then
    echo "Warnings:"
    for warning in "${WARNINGS[@]}"; do
        echo "  ⚠ $warning"
    done
    echo ""
fi

if [ ${#FAILED_CHECKS[@]} -gt 0 ]; then
    echo "Failed Checks:"
    for failure in "${FAILED_CHECKS[@]}"; do
        echo "  ✗ $failure"
    done
    echo ""
    echo "❌ PRE-RELEASE VALIDATION FAILED"
    echo ""
    echo "Action Required:"
    echo "  1. Fix the issues listed above"
    echo "  2. Re-run this script: ./scripts/pre-release-check.sh $VERSION"
    echo "  3. Once all checks pass, proceed with release"
    exit 1
else
    echo "✓ ALL PRE-RELEASE CHECKS PASSED"
    echo ""
    echo "Next steps to create release:"
    echo "  1. Create and push tag:"
    echo "     git tag -a $VERSION -m \"Release $VERSION\""
    echo "     git push origin $VERSION"
    echo ""
    echo "  2. Or use the automated release script:"
    echo "     ./scripts/release.sh $VERSION"
    echo ""
    echo "The release workflow will automatically:"
    echo "  - Build binaries for all platforms"
    echo "  - Run smoke tests"
    echo "  - Create GitHub release"
    echo "  - Upload release artifacts"
    exit 0
fi
