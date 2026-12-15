#!/bin/bash
# Automated version bumping script
#
# Purpose: update EVERY version surface to the target release version. This is
# a thin wrapper over scripts/release/bump-plugin-version.sh, which owns the
# release/dev channel split (DEPLOY-002):
#   - release carriers get the bare X.Y.Z version;
#   - dev carriers (plugin-src/.claude-plugin/{plugin,marketplace}.json) get
#     <X.Y.Z>-dev.
# Bumping only the root marketplace here would leave release.json and the dev
# carriers stale, which internal/release's consistency tests reject.
#
# Usage: ./scripts/release/bump-version.sh <version>
# Example: ./scripts/release/bump-version.sh v2.0.3
#
# This script only updates version files - it does NOT create git tags.
# Use ./scripts/release/release.sh for the full release workflow.

set -e

VERSION=$1

if [ -z "$VERSION" ]; then
    echo "Usage: $0 <version>"
    echo "Example: $0 v2.0.3"
    exit 1
fi

# Validate version format
if [[ ! "$VERSION" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[a-zA-Z0-9]+)?$ ]]; then
    echo "Error: Invalid version format. Use v1.0.0 or v1.0.0-beta"
    exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
exec bash "${SCRIPT_DIR}/bump-plugin-version.sh" --version "${VERSION#v}"
