#!/usr/bin/env bash
#
# meta-cc-mcp-sync.sh - one-key dev/release channel switch for meta-cc hosts.
#
# The four hosts do not share a registration mechanism, so "which build does
# this host run?" used to be a different incantation per host, and agy/CodeBuddy
# could end up with two enabled meta-cc rows (a release row in the user config
# plus a dev row elsewhere). This script gives every host the same verbs:
#
#   --dev       run a build from THIS checkout's HEAD
#   --release   run the stable user-scope install
#   --status    read the channel actually configured: dev | release |
#               ambiguous | none | not-evaluated
#   --install-only   install the official build at the version-independent
#               stable path ($RELEASE_ROOT/meta-cc-mcp) plus the stable
#               launcher ($RELEASE_ROOT/scripts/launch-mcp.js), write the
#               .version/.sha256 sidecars, and read them back
#   --verify-install re-check the stable install: present, non-empty, digest
#               matches the sidecar, version readable, and (when a source
#               build is available) byte-identical to it (cmp)
#
# Stable-install contract (DEPLOY-004): the stable path never carries a
# version. Upgrading = replace the file's CONTENT with --install-only; the host
# registration row (which points at the stable launcher) is never rewritten.
# The launcher prefers <stable root>/meta-cc-mcp over its versioned download
# cache, so a host cannot silently keep running an old cached build. Rerun
# --install-only after ANY plugin upgrade (make install-user rsyncs over the
# stable root), then --verify-install.
#
# Per-host channel:
#   claude     dev  = make install-local (directory marketplace meta-cc-dev)
#              rel  = make uninstall-local + make install-user
#   codex      dev  = make dev-codex (project .codex/config.toml block)
#              rel  = make install-user-codex + remove that project block
#   agy        dev  = workspace row <workspace>/.agents/mcp_config.json with
#                     META_CC_MCP_BINARY=<HEAD build>; the user-scope meta-cc
#                     row is removed first
#              rel  = user row $HOME/.gemini/config/mcp_config.json -> stable
#                     launcher; the workspace meta-cc row is removed first
#   codebuddy  dev  = user row $HOME/.codebuddy/.mcp.json with
#                     META_CC_MCP_BINARY=<HEAD build>
#              rel  = the same row -> stable launcher, marker removed
#
# agy/CodeBuddy therefore hold AT MOST ONE enabled meta-cc row at every instant
# (remove-then-add on the host that has two surfaces; a single row otherwise),
# and unrelated servers / top-level keys / extra fields are preserved by the
# same verbatim-merge engines the installers use.
#
# Usage:
#   ./scripts/install/meta-cc-mcp-sync.sh --host <claude|codex|agy|codebuddy|all>
#       (--dev | --release | --status)
#       [--root DIR] [--workspace DIR] [--binary PATH] [--release-root DIR]
#       [--no-build] [--force] [--dry-run] [--json]
#
#   ./scripts/install/meta-cc-mcp-sync.sh (--install-only | --verify-install)
#       [--root DIR] [--binary PATH] [--version VERSION] [--release-root DIR]
#       [--dry-run] [--json]
#
#   --install-only sources the binary from --binary, else <root>/plugin-src/bin/
#   meta-cc-mcp (run 'make stage' first); --version overrides the version read
#   from <root>/internal/version/release.json, else the plugin manifest.
#
# Environment:
#   META_CC_AGY_CONFIG          user-scope agy config (default $HOME/.gemini/config/mcp_config.json)
#   META_CC_CODEBUDDY_CONFIG    CodeBuddy config (default $HOME/.codebuddy/.mcp.json)
#   META_CC_SYNC_RELEASE_ROOT   stable install root (default $HOME/.local/share/meta-cc)
#
# Exit codes: 0 ok/no-op, 1 usage, 2 --status channel read failed or
#             --verify-install failed (missing/empty/tampered/unreadable),
#             3 foreign entry refused, 4 install source (binary or launcher)
#             missing, 5 install/copy/hash failed.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
HOST=""
ACTION=""
NAME="meta-cc"
WORKSPACE=""
BINARY=""
NO_BUILD=0
FORCE=0
DRY_RUN=0
JSON=0
RELEASE_ROOT="${META_CC_SYNC_RELEASE_ROOT:-${HOME:?HOME is required}/.local/share/meta-cc}"
VERSION=""

usage() {
    sed -n '2,71p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
    exit 1
}

die() {
    local code="$1"; shift
    echo "meta-cc-mcp-sync: $*" >&2
    exit "$code"
}

need_value() {
    [ "$#" -ge 2 ] || die 1 "$1 requires a value"
}

while [ "$#" -gt 0 ]; do
    case "$1" in
        --host)         need_value "$@"; HOST="$2"; shift 2 ;;
        --dev)          ACTION="dev"; shift ;;
        --release)      ACTION="release"; shift ;;
        --status)       ACTION="status"; shift ;;
        --install-only) ACTION="install"; shift ;;
        --verify-install) ACTION="verify"; shift ;;
        --root)         need_value "$@"; ROOT="$2"; shift 2 ;;
        --workspace)    need_value "$@"; WORKSPACE="$2"; shift 2 ;;
        --binary)       need_value "$@"; BINARY="$2"; shift 2 ;;
        --version)      need_value "$@"; VERSION="$2"; shift 2 ;;
        --release-root) need_value "$@"; RELEASE_ROOT="$2"; shift 2 ;;
        --name)         need_value "$@"; NAME="$2"; shift 2 ;;
        --no-build)     NO_BUILD=1; shift ;;
        --force)        FORCE=1; shift ;;
        --dry-run)      DRY_RUN=1; shift ;;
        --json)         JSON=1; shift ;;
        -h|--help)      usage ;;
        *)              die 1 "unknown argument: $1 (try --help)" ;;
    esac
done

[ -n "$ACTION" ] || die 1 \
    "one of --dev, --release, --status, --install-only, --verify-install is required"
case "$ACTION" in
    install|verify)
        # Host-independent: these verbs manage the stable binary, not a host row.
        ;;
    *)
        [ -n "$HOST" ] || die 1 "--host is required (claude|codex|agy|codebuddy|all)"
        case "$HOST" in
            claude|codex|agy|codebuddy|all) ;;
            *) die 1 "--host must be claude, codex, agy, codebuddy, or all" ;;
        esac
        ;;
esac

ROOT_INPUT="$ROOT"
[ -d "$ROOT_INPUT" ] || die 1 "checkout root does not exist: $ROOT_INPUT"
ROOT="$(cd "$ROOT_INPUT" && pwd)"
FORCE_ARGS=()
if [ "$FORCE" -eq 1 ]; then FORCE_ARGS+=(--force); fi
WORKSPACE="${WORKSPACE:-$ROOT}"
case "$WORKSPACE" in /*) ;; *) WORKSPACE="$PWD/$WORKSPACE" ;; esac

DEV_LAUNCHER="$ROOT/plugin-src/scripts/launch-mcp.js"
RELEASE_LAUNCHER="$RELEASE_ROOT/scripts/launch-mcp.js"
DEV_BINARY="${BINARY:-$ROOT/plugin-src/bin/meta-cc-mcp}"
# Version-independent stable install (DEPLOY-004). The launcher resolves the
# same path (META_CC_SYNC_RELEASE_ROOT / META_CC_STABLE_ROOT / XDG default).
STABLE_BINARY="$RELEASE_ROOT/meta-cc-mcp"
case "$(uname -s 2>/dev/null || true)" in
    MINGW*|MSYS*|CYGWIN*) STABLE_BINARY="$STABLE_BINARY.exe" ;;
esac
STABLE_VERSION_FILE="$STABLE_BINARY.version"
STABLE_SHA_FILE="$STABLE_BINARY.sha256"
AGY_ENGINE="$SCRIPT_DIR/agy-mcp-config.js"
CB_ENGINE="$SCRIPT_DIR/codebuddy-mcp-config.js"
AGY_USER_CONFIG="${META_CC_AGY_CONFIG:-$HOME/.gemini/config/mcp_config.json}"
AGY_WORKSPACE_CONFIG="$WORKSPACE/.agents/mcp_config.json"
CB_CONFIG="${META_CC_CODEBUDDY_CONFIG:-$HOME/.codebuddy/.mcp.json}"
CLAUDE_LOCAL="$ROOT/.claude/settings.local.json"
CLAUDE_USER="$HOME/.claude/settings.json"
CODEX_PROJECT="$ROOT/.codex/config.toml"
CODEX_USER="${CODEX_HOME:-$HOME/.codex}/config.toml"

case "$HOST" in
    all) HOSTS=(claude codex agy codebuddy) ;;
    *)   HOSTS=("$HOST") ;;
esac
# install/verify are host-independent and dispatch before HOSTS is read.
if [ "$ACTION" = "install" ] || [ "$ACTION" = "verify" ]; then HOSTS=(); fi

run() {
    if [ "$DRY_RUN" -eq 1 ]; then
        printf '+ %s\n' "$*"
        return 0
    fi
    "$@"
}

run_make() {
    run make -C "$ROOT" "$@"
}

ensure_dev_binary() {
    if [ "$DRY_RUN" -eq 1 ]; then
        if [ -z "$BINARY" ] && [ "$NO_BUILD" -eq 0 ]; then
            printf '+ make -C %q stage\n' "$ROOT"
        fi
        return 0
    fi
    if [ -z "$BINARY" ] && [ "$NO_BUILD" -eq 0 ]; then
        make -C "$ROOT" stage >/dev/null
    fi
    [ -x "$DEV_BINARY" ] || die 4 "dev binary is missing or not executable: $DEV_BINARY (run 'make stage' or pass --binary)"
    [ -f "$DEV_LAUNCHER" ] || die 4 "checkout launcher is missing: $DEV_LAUNCHER"
}

ensure_release_launcher() {
    [ -f "$RELEASE_LAUNCHER" ] || die 4 \
        "stable install is missing: $RELEASE_LAUNCHER (run --install-only, or 'make install-user')"
}

engine() {
    local engine="$1"; shift
    run node "$engine" "$@"
}

# ---------------------------------------------------------------------------
# Stable install: --install-only / --verify-install (DEPLOY-004).
#
# The stable path is version-independent by construction. --install-only copies
# the binary and the launcher, writes .version/.sha256 sidecars, then READS THEM
# BACK (cmp against the source, digest recomputed) so a partial copy cannot be
# mistaken for a successful install. --verify-install repeats those assertions
# and exits non-zero on any missing/empty/tampered/unreadable copy.
# ---------------------------------------------------------------------------

sha256_of() { # path
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$1" | awk '{print $1}'
    elif command -v shasum >/dev/null 2>&1; then
        shasum -a 256 "$1" | awk '{print $1}'
    else
        die 5 "no sha256 tool (sha256sum or shasum) on PATH"
    fi
}

resolve_version() {
    if [ -n "$VERSION" ]; then
        printf '%s' "$VERSION"
        return 0
    fi
    local file value
    for file in \
        "$ROOT/internal/version/release.json" \
        "$ROOT/plugin-src/.claude-plugin/plugin.json" \
        "$ROOT/plugin-src/.antigravity-plugin/plugin.json"; do
        [ -f "$file" ] || continue
        value="$(node -e '
          const fs = require("node:fs");
          try {
            const v = JSON.parse(fs.readFileSync(process.argv[1], "utf8")).version;
            if (v) process.stdout.write(String(v));
          } catch {}
        ' "$file")"
        if [ -n "$value" ]; then
            printf '%s' "$value"
            return 0
        fi
    done
    return 1
}

read_version_sidecar() {
    [ -r "$STABLE_VERSION_FILE" ] || return 1
    tr -d '[:space:]' <"$STABLE_VERSION_FILE"
}

emit_install_json() { # action source version sha
    [ "$JSON" -eq 1 ] || return 0
    printf '{"action":"%s","binary":"%s","version":"%s","sha256":"%s","launcher":"%s","source":"%s"}\n' \
        "$1" "$STABLE_BINARY" "$3" "$4" "$RELEASE_LAUNCHER" "$2"
}

install_action() {
    local source="$DEV_BINARY"
    [ -f "$source" ] || die 4 \
        "install source binary is missing: $source (run 'make stage' or pass --binary)"
    [ -s "$source" ] || die 4 "install source binary is empty: $source"
    [ -f "$DEV_LAUNCHER" ] || die 4 "checkout launcher is missing: $DEV_LAUNCHER"

    local version
    version="$(resolve_version)" || die 1 \
        "cannot resolve the install version (no release.json/manifest version); pass --version"
    local digest launcher_digest
    digest="$(sha256_of "$source")" || die 5 "cannot hash $source"
    launcher_digest="$(sha256_of "$DEV_LAUNCHER")" || die 5 "cannot hash $DEV_LAUNCHER"

    if [ "$DRY_RUN" -eq 1 ]; then
        printf '+ install %s -> %s (version %s, sha256 %s)\n' "$source" "$STABLE_BINARY" "$version" "$digest"
        printf '+ install %s -> %s\n' "$DEV_LAUNCHER" "$RELEASE_LAUNCHER"
        emit_install_json install "$source" "$version" "$digest"
        return 0
    fi

    mkdir -p "$RELEASE_ROOT/scripts"
    local tmp_launcher="$RELEASE_ROOT/scripts/.launch-mcp.js.$$.tmp"
    local tmp_binary="$RELEASE_ROOT/.meta-cc-mcp.$$.tmp"
    cp "$DEV_LAUNCHER" "$tmp_launcher" || die 5 "cannot copy $DEV_LAUNCHER"
    chmod 0644 "$tmp_launcher"
    cp "$source" "$tmp_binary" || die 5 "cannot copy $source"
    chmod 0755 "$tmp_binary"
    # Atomic replace: an interrupted install leaves the previous stable copy.
    mv -f "$tmp_launcher" "$RELEASE_LAUNCHER" || die 5 "cannot install $RELEASE_LAUNCHER"
    mv -f "$tmp_binary" "$STABLE_BINARY" || die 5 "cannot install $STABLE_BINARY"
    printf '%s\n' "$version" >"$STABLE_VERSION_FILE"
    printf '%s\n' "$digest" >"$STABLE_SHA_FILE"

    # Read back what just landed at the version-independent path.
    cmp -s "$source" "$STABLE_BINARY" || die 5 \
        "installed binary is not byte-identical to $source"
    local readback_version readback_digest
    readback_version="$(read_version_sidecar)" || die 5 \
        "version sidecar is unreadable after install: $STABLE_VERSION_FILE"
    [ "$readback_version" = "$version" ] || die 5 \
        "version readback mismatch: installed $readback_version, expected $version"
    readback_digest="$(sha256_of "$STABLE_BINARY")" || die 5 "cannot hash $STABLE_BINARY"
    [ "$readback_digest" = "$digest" ] || die 5 \
        "digest readback mismatch: installed $readback_digest, expected $digest"

    if [ "$JSON" -eq 1 ]; then
        emit_install_json install "$source" "$version" "$digest"
    else
        printf 'meta-cc-mcp-sync: installed %s (version %s, sha256 %s)\n' "$STABLE_BINARY" "$version" "$digest"
        printf 'meta-cc-mcp-sync: installed launcher %s (sha256 %s)\n' "$RELEASE_LAUNCHER" "$launcher_digest"
        printf 'meta-cc-mcp-sync: readback OK — byte-identical to %s\n' "$source"
    fi
}

verify_action() {
    local source="$DEV_BINARY"
    [ -e "$STABLE_BINARY" ] || die 2 \
        "installed binary is missing: $STABLE_BINARY (run --install-only)"
    [ -f "$STABLE_BINARY" ] || die 2 \
        "installed binary is not a regular file: $STABLE_BINARY"
    [ -s "$STABLE_BINARY" ] || die 2 \
        "installed binary is empty: $STABLE_BINARY (run --install-only)"

    local version
    version="$(read_version_sidecar)" || die 2 \
        "version sidecar is missing or unreadable: $STABLE_VERSION_FILE"
    [ -n "$version" ] || die 2 "version sidecar is empty: $STABLE_VERSION_FILE"

    [ -r "$STABLE_SHA_FILE" ] || die 2 \
        "digest sidecar is missing or unreadable: $STABLE_SHA_FILE (run --install-only)"
    local recorded
    recorded="$(tr -d '[:space:]' <"$STABLE_SHA_FILE" | tr 'A-F' 'a-f')"
    case "$recorded" in
        ''|*[!0-9a-f]*) die 2 "digest sidecar is malformed: $STABLE_SHA_FILE" ;;
    esac
    [ "${#recorded}" -eq 64 ] || die 2 "digest sidecar is not a sha256: $STABLE_SHA_FILE"

    local actual
    actual="$(sha256_of "$STABLE_BINARY")" || die 5 "cannot hash $STABLE_BINARY"
    [ "$recorded" = "$actual" ] || die 2 \
        "installed binary is tampered: recorded sha256 $recorded != actual $actual"

    [ -f "$source" ] || die 2 \
        "cannot byte-compare: source binary is missing: $source (run 'make stage' or pass --binary)"
    cmp -s "$source" "$STABLE_BINARY" || die 2 \
        "installed binary differs from source: $STABLE_BINARY vs $source"

    # The stable launcher must exist and match the checkout launcher too.
    [ -f "$RELEASE_LAUNCHER" ] || die 2 \
        "stable launcher is missing: $RELEASE_LAUNCHER (run --install-only)"
    cmp -s "$DEV_LAUNCHER" "$RELEASE_LAUNCHER" || die 2 \
        "stable launcher differs from the checkout launcher: $RELEASE_LAUNCHER vs $DEV_LAUNCHER"

    if [ "$JSON" -eq 1 ]; then
        emit_install_json verify "$source" "$version" "$actual"
    else
        printf 'meta-cc-mcp-sync: verified %s (version %s, sha256 %s)\n' "$STABLE_BINARY" "$version" "$actual"
        printf 'meta-cc-mcp-sync: byte-identical to %s; launcher matches %s\n' "$source" "$DEV_LAUNCHER"
    fi
}


# ---------------------------------------------------------------------------
# Channel readers. Each prints dev|release|ambiguous|none|not-evaluated.
# ---------------------------------------------------------------------------

json_row_channel() { # config host-value
    node -e '
      (() => {
      const fs = require("node:fs");
      const config = process.argv[1], name = process.argv[2], host = process.argv[3];
      let cfg;
      try { cfg = JSON.parse(fs.readFileSync(config, "utf8")); }
      catch (e) {
        if (e.code === "ENOENT") { console.log("absent"); return; }
        console.log("unreadable"); return;
      }
      if (!cfg || typeof cfg !== "object" || Array.isArray(cfg)) { console.log("unreadable"); return; }
      const servers = cfg.mcpServers;
      if (servers !== undefined && (!servers || typeof servers !== "object" || Array.isArray(servers))) {
        console.log("unreadable"); return;
      }
      const entry = (servers || {})[name];
      const disabled = Array.isArray(cfg.disabledMcpServers) && cfg.disabledMcpServers.includes(name);
      if (entry === undefined || disabled || entry.disabled === true) { console.log("absent"); return; }
      const managed = entry.command === "node" && Array.isArray(entry.args) && entry.args.length > 0 &&
        entry.env && typeof entry.env === "object" && entry.env.META_CC_HOST === host;
      if (!managed) { console.log("foreign"); return; }
      console.log(entry.env.META_CC_MCP_BINARY ? "dev" : "release");
      })();
    ' "$1" "$NAME" "$2"
}

agy_channel() {
    local user workspace
    user="$(json_row_channel "$AGY_USER_CONFIG" agy)"
    workspace="$(json_row_channel "$AGY_WORKSPACE_CONFIG" agy)"
    if [ "$user" = "unreadable" ] || [ "$workspace" = "unreadable" ] || \
       [ "$user" = "foreign" ] || [ "$workspace" = "foreign" ]; then
        printf 'not-evaluated'
        return
    fi
    local active=() value
    for value in "$user" "$workspace"; do
        case "$value" in dev|release) active+=("$value") ;; esac
    done
    case "${#active[@]}" in
        0) printf 'none' ;;
        1) printf '%s' "${active[0]}" ;;
        *) printf 'ambiguous' ;;
    esac
}

codebuddy_channel() {
    local value
    value="$(json_row_channel "$CB_CONFIG" codebuddy)"
    case "$value" in
        absent) printf 'none' ;;
        dev|release) printf '%s' "$value" ;;
        *) printf 'not-evaluated' ;;
    esac
}

claude_channel() {
    node -e '
      (() => {
      const fs = require("node:fs");
      const read = (p) => {
        try { return JSON.parse(fs.readFileSync(p, "utf8")); }
        catch (e) { if (e.code === "ENOENT") return null; return { __error: true }; }
      };
      const local = read(process.argv[1]);
      const user = read(process.argv[2]);
      if ((local && local.__error) || (user && user.__error)) { console.log("not-evaluated"); return; }
      const enabled = (cfg, id) => Boolean(cfg && cfg.enabledPlugins && cfg.enabledPlugins[id] === true);
      const dev = enabled(local, "meta-cc@meta-cc-dev");
      const localRelease = enabled(local, "meta-cc@meta-cc-marketplace");
      const userRelease = enabled(user, "meta-cc@meta-cc-marketplace");
      if (dev && localRelease) console.log("ambiguous");
      else if (dev) console.log("dev");
      else if (localRelease || userRelease) console.log("release");
      else console.log("none");
      })();
    ' "$CLAUDE_LOCAL" "$CLAUDE_USER"
}

codex_channel() {
    python3 - "$CODEX_PROJECT" "$CODEX_USER" <<'PY'
import sys

try:
    import tomllib
except ImportError:  # Python < 3.11
    print("not-evaluated")
    raise SystemExit(0)


def load(path):
    try:
        with open(path, "rb") as stream:
            return tomllib.load(stream)
    except FileNotFoundError:
        return None
    except Exception:
        return "error"


project = load(sys.argv[1])
user = load(sys.argv[2])
if project == "error" or user == "error":
    print("not-evaluated")
    raise SystemExit(0)

# The project block deliberately disables the release plugin, so a project dev
# block is the effective channel even when the user-scope release exists.
dev = bool(
    project
    and project.get("mcp_servers", {}).get("meta-cc", {}).get("enabled") is True
)
release = bool(
    user
    and user.get("plugins", {}).get("meta-cc@meta-cc-marketplace", {}).get("enabled") is True
)
if dev:
    print("dev")
elif release:
    print("release")
else:
    print("none")
PY
}

channel_of() {
    case "$1" in
        claude) claude_channel ;;
        codex) codex_channel ;;
        agy) agy_channel ;;
        codebuddy) codebuddy_channel ;;
    esac
}

print_status() {
    local host value
    STATUS_FAILED=0
    if [ "$JSON" -eq 1 ]; then
        printf '{'
        local first=1
        for host in "${HOSTS[@]}"; do
            value="$(channel_of "$host")"
            [ "$first" -eq 1 ] || printf ', '
            first=0
            printf '"%s": "%s"' "$host" "$value"
            [ "$value" = "not-evaluated" ] && STATUS_FAILED=1
        done
        printf '}\n'
    else
        for host in "${HOSTS[@]}"; do
            value="$(channel_of "$host")"
            printf '%-10s %s\n' "$host" "$value"
            [ "$value" = "not-evaluated" ] && STATUS_FAILED=1
        done
    fi
    return 0
}

# ---------------------------------------------------------------------------
# Channel switches.
# ---------------------------------------------------------------------------

agy_switch() { # dev|release
    if [ "$1" = "dev" ]; then
        ensure_dev_binary
        # Remove the other surface's row first: at no instant are two enabled.
        engine "$AGY_ENGINE" --action uninstall --config "$AGY_USER_CONFIG" --name "$NAME" "${FORCE_ARGS[@]}"
        engine "$AGY_ENGINE" --action install --config "$AGY_WORKSPACE_CONFIG" --name "$NAME" \
            --launcher "$DEV_LAUNCHER" --env "META_CC_MCP_BINARY=$DEV_BINARY" \
            --unset-env "META_CC_STABLE_ROOT"
    else
        ensure_release_launcher
        engine "$AGY_ENGINE" --action uninstall --config "$AGY_WORKSPACE_CONFIG" --name "$NAME" "${FORCE_ARGS[@]}"
        # Pin the stable root on the row so a custom --release-root is
        # self-consistent: the launcher resolves the same root at spawn time.
        engine "$AGY_ENGINE" --action install --config "$AGY_USER_CONFIG" --name "$NAME" \
            --launcher "$RELEASE_LAUNCHER" --unset-env "META_CC_MCP_BINARY" \
            --env "META_CC_STABLE_ROOT=$RELEASE_ROOT"
    fi
}

codebuddy_switch() { # dev|release
    if [ "$1" = "dev" ]; then
        ensure_dev_binary
        engine "$CB_ENGINE" --action install --config "$CB_CONFIG" --name "$NAME" \
            --launcher "$DEV_LAUNCHER" --env "META_CC_MCP_BINARY=$DEV_BINARY" \
            --unset-env "META_CC_STABLE_ROOT" "${FORCE_ARGS[@]}"
    else
        ensure_release_launcher
        engine "$CB_ENGINE" --action install --config "$CB_CONFIG" --name "$NAME" \
            --launcher "$RELEASE_LAUNCHER" --unset-env "META_CC_MCP_BINARY" \
            --env "META_CC_STABLE_ROOT=$RELEASE_ROOT" "${FORCE_ARGS[@]}"
    fi
}

claude_switch() { # dev|release
    if [ "$1" = "dev" ]; then
        run_make install-local
    else
        run_make uninstall-local
        run_make install-user
    fi
}

codex_switch() { # dev|release
    if [ "$1" = "dev" ]; then
        run_make dev-codex
    else
        ensure_release_launcher
        run_make install-user-codex
        run python3 "$SCRIPT_DIR/configure-codex-dev.py" --remove --root "$ROOT"
    fi
}

switch_host() { # host channel
    case "$1" in
        claude) claude_switch "$2" ;;
        codex) codex_switch "$2" ;;
        agy) agy_switch "$2" ;;
        codebuddy) codebuddy_switch "$2" ;;
    esac
}

case "$ACTION" in
    install) install_action; exit 0 ;;
    verify)  verify_action; exit 0 ;;
esac

if [ "$ACTION" = "status" ]; then
    print_status
    [ "$STATUS_FAILED" -eq 0 ] || exit 2
    exit 0
fi

for host in "${HOSTS[@]}"; do
    switch_host "$host" "$ACTION"
done

print_status
[ "$STATUS_FAILED" -eq 0 ] || exit 2
