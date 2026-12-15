#!/usr/bin/env bash
#
# publish-plugin-dist.sh — assemble the installable marketplace plugin tree and
# publish it to the orphan `dist-plugin` branch (the gh-pages pattern).
#
# Why: a Claude Code marketplace entry that points at a source subdirectory
# ("./plugin-src") copies the *git tree*, which cannot carry the MCP binary
# (gitignored, built per platform in CI). The marketplace entry therefore
# points at {"source":"github","repo":"yaleh/meta-cc","ref":"dist-plugin"}, and
# this script publishes, to that branch, exactly the tree an install should
# receive: the committed plugin-src/ contents (including scripts/launch-mcp.js,
# which downloads + sha256-verifies the platform binary on first start).
#
# The branch is a generated artifact: it is force-updated on every publish and
# is not meant to be merged, reviewed as a diff, or branched from.
#
# Usage:
#   bash scripts/publish-plugin-dist.sh [options]
#
#   --out <dir>        assembled tree directory (default: build/plugin-dist)
#   --dry-run          assemble + validate only; never commit or push
#   --push             push the assembled tree to <remote>/<branch>
#   --branch <name>    orphan branch name (default: dist-plugin)
#   --remote <name>    git remote to push to (default: origin)
#   --checksums <f>    release checksums.txt to embed digests in dist-manifest.json
#   --skip-validate    skip `claude plugin validate` (offline/dev only)
#   -h, --help         show this help
#
# Only committed content is assembled (`git archive HEAD:plugin-src`), so the
# published tree always matches the recorded commit SHA. Uncommitted edits in a
# developer checkout are deliberately NOT published.
#
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd -P)"

OUT_DIR="build/plugin-dist"
BRANCH="dist-plugin"
REMOTE="origin"
CHECKS_FILE=""
DO_PUSH=false
DO_DRY_RUN=false
DO_VALIDATE=true

usage() {
  sed -n '2,30p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
}

while [ $# -gt 0 ]; do
  case "$1" in
    --out) OUT_DIR="${2:?--out needs a value}"; shift 2 ;;
    --branch) BRANCH="${2:?--branch needs a value}"; shift 2 ;;
    --remote) REMOTE="${2:?--remote needs a value}"; shift 2 ;;
    --checksums) CHECKS_FILE="${2:?--checksums needs a value}"; shift 2 ;;
    --push) DO_PUSH=true; shift ;;
    --dry-run) DO_DRY_RUN=true; shift ;;
    --skip-validate) DO_VALIDATE=false; shift ;;
    -h|--help) usage; exit 0 ;;
    *) echo "ERROR: unknown argument: $1 (see --help)" >&2; exit 2 ;;
  esac
done

if $DO_PUSH && $DO_DRY_RUN; then
  echo "ERROR: --dry-run and --push are mutually exclusive" >&2
  exit 2
fi

cd "$REPO_ROOT"

case "$OUT_DIR" in
  /*) OUT_ABS="$OUT_DIR" ;;
  *) OUT_ABS="${REPO_ROOT}/${OUT_DIR}" ;;
esac

COMMIT_SHA="$(git rev-parse HEAD)"
COMMIT_SHORT="$(git rev-parse --short HEAD)"

PLUGIN_JSON="plugin-src/.claude-plugin/plugin.json"
if [ ! -f "$PLUGIN_JSON" ]; then
  echo "ERROR: $PLUGIN_JSON not found — refusing to publish" >&2
  exit 1
fi
# The published tree is the RELEASE identity: take its version from the
# canonical release carrier, never from the working tree's dev carrier
# (plugin-src/.claude-plugin/plugin.json carries "<release>-dev").
RELEASE_JSON="internal/version/release.json"
if [ ! -f "$RELEASE_JSON" ]; then
  echo "ERROR: $RELEASE_JSON not found — refusing to publish" >&2
  exit 1
fi
VERSION="$(jq -r '.version // empty' "$RELEASE_JSON")"
if [ -z "$VERSION" ]; then
  echo "ERROR: $RELEASE_JSON has no version — refusing to publish" >&2
  exit 1
fi
TAG="v${VERSION#v}"
VERSION="${TAG#v}"
case "$VERSION" in
  *-dev)
    echo "ERROR: $RELEASE_JSON carries the dev suffix ($VERSION); a published tree must be the bare release version" >&2
    exit 1
    ;;
esac

if [ -n "$CHECKS_FILE" ] && [ ! -f "$CHECKS_FILE" ]; then
  echo "ERROR: --checksums file not found: $CHECKS_FILE" >&2
  exit 1
fi

if [ -n "$(git status --porcelain -- plugin-src .claude-plugin 2>/dev/null)" ]; then
  echo "[publish-plugin-dist] WARNING: plugin-src/ or .claude-plugin/ has uncommitted changes;" >&2
  echo "[publish-plugin-dist]          publishing committed content only (HEAD=${COMMIT_SHORT})." >&2
fi

# ── Assemble ────────────────────────────────────────────────────────────────
# `git archive HEAD:plugin-src` is the load-bearing choice: it walks the git
# index-at-HEAD, so a gitignored `plugin-src/bin/` (or any untracked scratch
# file) can never leak into the published tree, and two runs over the same
# commit produce byte-identical files.
echo "[publish-plugin-dist] assembling plugin-src@${COMMIT_SHORT} -> ${OUT_ABS}"
rm -rf "$OUT_ABS"
mkdir -p "$OUT_ABS"
git archive --format=tar "HEAD:plugin-src" | tar -x -C "$OUT_ABS"

if [ ! -s "${OUT_ABS}/.claude-plugin/plugin.json" ]; then
  echo "ERROR: assembled tree has no .claude-plugin/plugin.json" >&2
  exit 1
fi
if [ ! -s "${OUT_ABS}/.mcp.json" ]; then
  echo "ERROR: assembled tree has no .mcp.json" >&2
  exit 1
fi
if [ ! -s "${OUT_ABS}/scripts/launch-mcp.js" ]; then
  echo "ERROR: assembled tree has no scripts/launch-mcp.js — an install would have no working MCP entry" >&2
  exit 1
fi

# Stamp the shipped tree back to the RELEASE identity (DEPLOY-002): the source
# tree is the dev channel (marketplace name meta-cc-dev, version <release>-dev),
# while a published copy must claim the marketplace name consumers registered
# and the bare release version. The release name is read from the repo-root
# marketplace — the file `claude plugin marketplace add yaleh/meta-cc` uses —
# so the two cannot disagree.
ROOT_MARKETPLACE=".claude-plugin/marketplace.json"
RELEASE_MARKETPLACE_NAME="$(jq -r '.name // empty' "$ROOT_MARKETPLACE" 2>/dev/null || true)"
if [ -z "$RELEASE_MARKETPLACE_NAME" ]; then
  echo "ERROR: $ROOT_MARKETPLACE has no marketplace name — refusing to publish a tree with an unknown channel" >&2
  exit 1
fi

MARKETPLACE="${OUT_ABS}/.claude-plugin/marketplace.json"
if [ -f "$MARKETPLACE" ]; then
  jq --arg ver "$VERSION" --arg name "$RELEASE_MARKETPLACE_NAME" \
    '.name = $name | .plugins[0].version = $ver | .plugins[0].source = "."' \
    "$MARKETPLACE" > "${MARKETPLACE}.tmp"
  mv "${MARKETPLACE}.tmp" "$MARKETPLACE"
else
  echo "ERROR: assembled tree has no .claude-plugin/marketplace.json" >&2
  exit 1
fi

# Stamp the plugin's own manifest too: the dev carrier's -dev suffix must not
# reach the published tree (the plugin manager reads its version from here).
ASSEMBLED_PLUGIN="${OUT_ABS}/.claude-plugin/plugin.json"
if [ ! -s "$ASSEMBLED_PLUGIN" ]; then
  echo "ERROR: assembled tree has no .claude-plugin/plugin.json" >&2
  exit 1
fi
jq --arg ver "$VERSION" '.version = $ver' "$ASSEMBLED_PLUGIN" > "${ASSEMBLED_PLUGIN}.tmp"
mv "${ASSEMBLED_PLUGIN}.tmp" "$ASSEMBLED_PLUGIN"

# Fail closed: no shipped manifest may still carry the dev identity in a
# version or marketplace-name field (descriptions may legitimately say "dev").
while IFS= read -r manifest; do
  [ -n "$manifest" ] || continue
  bad=$(jq -r '(.. | objects | (.version?, .name?)) | select(type == "string") | select(test("-dev$"))' "$manifest" 2>/dev/null || true)
  if [ -n "$bad" ]; then
    echo "ERROR: released manifest still carries a dev marker: ${manifest#${OUT_ABS}/} -> $bad" >&2
    exit 1
  fi
done <<< "$(find "$OUT_ABS" -type f -name '*.json' \( -path '*/.claude-plugin/*' -o -path '*/.codex-plugin/*' -o -path '*/.antigravity-plugin/*' -o -path '*/.codebuddy-plugin/*' \))"

# ── Manifest ────────────────────────────────────────────────────────────────
GENERATED_AT="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
ASSETS_TMP="$(mktemp)"
trap 'rm -f "$ASSETS_TMP"' EXIT

CHECKS_STATUS="unavailable"
CHECKS_SOURCE="none"
if [ -n "$CHECKS_FILE" ]; then
  CHECKS_SOURCE="local:$(basename "$CHECKS_FILE")"
  CHECKS_STATUS="verified"
fi

for entry in "linux:linux-amd64:" "linux:linux-arm64:" "darwin:darwin-amd64:" "darwin:darwin-arm64:" "win32:windows-amd64:.exe"; do
  platform_label="${entry#*:}"
  platform_label="${platform_label%%:*}"
  asset="meta-cc-mcp-${TAG}-${platform_label}${entry##*:}"
  sha=""
  if [ -n "$CHECKS_FILE" ]; then
    sha="$(awk -v name="$asset" '$2 == name || $2 == "*"name { print $1 }' "$CHECKS_FILE" | head -n1)"
    if [ -z "$sha" ]; then
      echo "ERROR: $CHECKS_FILE has no digest for $asset — refusing to emit a manifest with a partial asset set" >&2
      exit 1
    fi
  fi
  jq -n --arg platform "$platform_label" --arg name "$asset" --arg sha "$sha" \
    '{platform: $platform, name: $name, sha256: (if $sha == "" then null else $sha end)}' >> "$ASSETS_TMP"
done

jq -s --arg name "meta-cc" \
  --arg version "$VERSION" \
  --arg tag "$TAG" \
  --arg commit "$COMMIT_SHA" \
  --arg node ">=18" \
  --arg generated_at "$GENERATED_AT" \
  --arg launcher "scripts/launch-mcp.js" \
  --arg checks_source "$CHECKS_SOURCE" \
  --arg checks_status "$CHECKS_STATUS" \
  '{
     name: $name,
     version: $version,
     tag: $tag,
     commit: $commit,
     node: $node,
     generated_at: $generated_at,
     source: "plugin-src",
     launcher: $launcher,
     assets: .,
     checksums: {source: $checks_source, status: $checks_status}
   }' "$ASSETS_TMP" > "${OUT_ABS}/dist-manifest.json"
rm -f "$ASSETS_TMP"
trap - EXIT

echo "[publish-plugin-dist] manifest: version=${VERSION} commit=${COMMIT_SHA} checksums=${CHECKS_STATUS}"

# ── Validate ────────────────────────────────────────────────────────────────
if $DO_VALIDATE; then
  if ! command -v claude >/dev/null 2>&1; then
    echo "ERROR: 'claude' CLI not found — cannot run 'claude plugin validate' (use --skip-validate only for offline dev)" >&2
    exit 1
  fi
  echo "[publish-plugin-dist] claude plugin validate ${OUT_ABS}"
  claude plugin validate "$OUT_ABS"
else
  echo "[publish-plugin-dist] WARNING: --skip-validate given; the assembled tree was NOT validated" >&2
fi

FILE_COUNT="$(find "$OUT_ABS" -type f | wc -l | tr -d ' ')"
echo "[publish-plugin-dist] assembled ${FILE_COUNT} file(s) at ${OUT_ABS}"

if ! $DO_PUSH; then
  echo "[publish-plugin-dist] no --push given; nothing committed or pushed."
  echo "[publish-plugin-dist] tree: ${OUT_ABS}"
  exit 0
fi

# ── Publish to the orphan branch ────────────────────────────────────────────
# The throwaway worktree is a `git worktree add` off this repository (not a
# separate `git init`), so the push reuses the caller's credentials — in CI
# that is actions/checkout's http.extraheader token, locally the credential
# helper.
WORK_BASE="${REPO_ROOT}/build/.plugin-dist-worktree"
WORK="${WORK_BASE}/${BRANCH}"
cleanup() {
  git -C "$REPO_ROOT" worktree remove --force "$WORK" >/dev/null 2>&1 || true
  rm -rf "$WORK" "$WORK_BASE"
}
trap cleanup EXIT

rm -rf "$WORK" "$WORK_BASE"
mkdir -p "$WORK_BASE"
git branch -D "$BRANCH" >/dev/null 2>&1 || true
git worktree add --quiet --detach "$WORK" HEAD
git -C "$WORK" checkout --quiet --orphan "$BRANCH"
git -C "$WORK" rm -rf --quiet . >/dev/null 2>&1 || true
find "$WORK" -mindepth 1 -maxdepth 1 ! -name '.git' -exec rm -rf {} +

rsync -a "${OUT_ABS}/" "${WORK}/"

git -C "$WORK" add -A
git -C "$WORK" -c user.name="meta-cc-dist-publish" -c user.email="dist-publish@meta-cc.invalid" \
  commit -q --no-verify -m "dist-plugin: build from ${COMMIT_SHORT}

Assembled by scripts/publish-plugin-dist.sh from plugin-src at ${COMMIT_SHA}
(version ${VERSION}). This branch is force-updated on every publish and exists
only so a marketplace install can fetch an installable plugin tree: the MCP
binary is fetched and sha256-verified at first start by scripts/launch-mcp.js."

NEW_SHA="$(git -C "$WORK" rev-parse HEAD)"

# --force-with-lease with the remote's current value when the branch already
# exists; a plain (creating) push when it does not.
LEASE_ARGS=()
if git fetch --quiet "$REMOTE" "+refs/heads/${BRANCH}:refs/remotes/${REMOTE}/${BRANCH}" 2>/dev/null; then
  REMOTE_SHA="$(git rev-parse "refs/remotes/${REMOTE}/${BRANCH}")"
  LEASE_ARGS=("--force-with-lease=refs/heads/${BRANCH}:${REMOTE_SHA}")
fi
echo "[publish-plugin-dist] pushing ${NEW_SHA} -> ${REMOTE}/${BRANCH}"
git -C "$WORK" push "${LEASE_ARGS[@]}" "$REMOTE" "HEAD:refs/heads/${BRANCH}"
echo "[publish-plugin-dist] published: ${REMOTE}/${BRANCH} = ${NEW_SHA}"
