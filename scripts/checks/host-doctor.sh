#!/usr/bin/env bash
#
# host-doctor.sh - READ-ONLY machine-state doctor for meta-cc's four in-session hosts.
#
# Answers ONE question per host: "does THIS MACHINE's registration give a session the
# meta-cc MCP surface the repo declares?" It reads only. It never installs, rewrites,
# or spawns a host CLI; a missing CLI or an unreadable record is not-evaluated, never
# compatible.
#
# Contract source: plugin-src/hosts.json (the single per-host declaration).
# Repo-side counterpart: scripts/checks/host-parity-check.sh (what the repo SHIPS).
#
# Three-valued by host -- compatible / incompatible / not-evaluated. Exit:
#   0 = every host compatible
#   1 = at least one host incompatible (drift: double enabled row, wrong host marker,
#       missing launcher, duplicate registration channel)
#   3 = no incompatibility, but at least one host could not be evaluated
#   2 = usage error
#
# Why this exists (DEPLOY-007): the repo can ship a correct per-host surface while a
# machine still has no registration, a duplicate enabled row, or a row whose launcher
# path no longer exists. Those are machine readings, so the repo-side parity checker
# cannot see them. Pre-release-check runs this doctor next to the parity checker and
# treats exit 1 as a release blocker; exit 3 is reported as not-evaluated (never as a
# pass) and does not block, because a CI/container host legitimately has no host CLI.
#
# Usage:
#   bash scripts/checks/host-doctor.sh [--json] [--workspace <dir>] [--home <dir>]
#        [--host claude|codex|agy|codebuddy] [--cli-dir <dir>] [--self-test]
#
# --cli-dir is a TEST SEAM: when provided, CLI presence is resolved as
# <dir>/<cli> instead of PATH. Production runs omit it.
#
# ⛔ READ-ONLY: no install, no write, no rewrite of any host config.

set -uo pipefail

# Host names are intentionally iterated as a space-separated list.
# shellcheck disable=SC2086

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"

WORKSPACE="$(pwd)"
HOME_DIR="${HOME:-}"
ONLY_HOST=""
AS_JSON=0
SELF_TEST=0
CLI_DIR=""

readonly CANONICAL_HOSTS="claude codex agy codebuddy"

usage() {
    cat <<'EOF'
host-doctor - READ-ONLY machine-state doctor for meta-cc's four hosts

usage: bash scripts/checks/host-doctor.sh [options]

  --workspace <dir>   project whose .claude/.codex/.agents state is judged (default: cwd)
  --home <dir>        HOME to read user-level installs from (default: $HOME)
  --host <id>         limit to one host: claude | codex | agy | codebuddy
  --json              machine-readable report (one object)
  --cli-dir <dir>     TEST SEAM: resolve host CLIs as <dir>/<cli> instead of PATH
  --self-test         run the doctor's fixture-based self-test
  -h, --help          this help

Exit: 0 compatible - 1 incompatible - 3 not-evaluated - 2 usage
READ-ONLY: no install, no write, no rewrite of any host config.
EOF
}

while [ $# -gt 0 ]; do
    case "$1" in
        --workspace)
            [ $# -ge 2 ] || { echo "host-doctor: --workspace needs a value" >&2; exit 2; }
            WORKSPACE="$2"; shift 2 ;;
        --home)
            [ $# -ge 2 ] || { echo "host-doctor: --home needs a value" >&2; exit 2; }
            HOME_DIR="$2"; shift 2 ;;
        --host)
            [ $# -ge 2 ] || { echo "host-doctor: --host needs a value" >&2; exit 2; }
            ONLY_HOST="$2"; shift 2 ;;
        --cli-dir)
            [ $# -ge 2 ] || { echo "host-doctor: --cli-dir needs a value" >&2; exit 2; }
            CLI_DIR="$2"; shift 2 ;;
        --json)
            AS_JSON=1; shift ;;
        --self-test)
            SELF_TEST=1; shift ;;
        -h|--help)
            usage; exit 0 ;;
        *)
            echo "host-doctor: unknown argument: $1" >&2
            usage >&2
            exit 2 ;;
    esac
done

if ! command -v jq >/dev/null 2>&1; then
    echo "host-doctor: not-evaluated: jq is required to read host records" >&2
    exit 3
fi

if ! WORKSPACE="$(cd "$WORKSPACE" 2>/dev/null && pwd)"; then
    echo "host-doctor: not-evaluated: --workspace is not a readable directory" >&2
    exit 3
fi
if [ -z "$HOME_DIR" ] || ! HOME_DIR="$(cd "$HOME_DIR" 2>/dev/null && pwd)"; then
    echo "host-doctor: not-evaluated: --home is not a readable directory" >&2
    exit 3
fi

if [ -n "$ONLY_HOST" ]; then
    case " $CANONICAL_HOSTS " in
        *" $ONLY_HOST "*) ;;
        *) echo "host-doctor: unknown host '$ONLY_HOST' (want: $CANONICAL_HOSTS)" >&2; exit 2 ;;
    esac
fi

# The machine reading must judge the SAME declaration the repo-side parity
# checker reads. An unreadable or non-canonical declaration is not-evaluated:
# there is nothing reproducible to compare the machine against.
HOSTS_JSON="$REPO_ROOT/plugin-src/hosts.json"
if ! [ -f "$HOSTS_JSON" ] || ! jq . "$HOSTS_JSON" >/dev/null 2>&1; then
    echo "host-doctor: not-evaluated: cannot read or parse $HOSTS_JSON" >&2
    exit 3
fi
DECLARED_HOSTS="$(jq -r '.hostOrder[]?' "$HOSTS_JSON" 2>/dev/null | tr '\n' ' ' | sed 's/ *$//')"
if [ "$DECLARED_HOSTS" != "$CANONICAL_HOSTS" ]; then
    echo "host-doctor: not-evaluated: plugin-src/hosts.json hostOrder is '$(printf '%s ' $DECLARED_HOSTS)', want '$CANONICAL_HOSTS'" >&2
    exit 3
fi

# Read a host declaration field. $1 host, $2 jq path expression.
host_decl() {
    jq -r --arg h "$1" "(.hosts[\$h] | $2) // empty" "$HOSTS_JSON" 2>/dev/null
}

# Resolve a declared pathSuffix (e.g. .codex/config.toml) against $HOME.
home_suffix_path() {
    printf '%s/%s' "$HOME_DIR" "$1"
}

# Resolve a declared projectConfig (<workspace>/... or a plain relative path).
workspace_project_path() {
    local p="$1"
    case "$p" in
        '<workspace>'*) printf '%s' "${p/<workspace>/$WORKSPACE}" ;;
        /*) printf '%s' "$p" ;;
        *) printf '%s/%s' "$WORKSPACE" "$p" ;;
    esac
}

# ---------------------------------------------------------------------------
# check accumulation
# ---------------------------------------------------------------------------

CHECKS_FILE="$(mktemp "${TMPDIR:-/tmp}/meta-cc-host-doctor.XXXXXX")"
trap 'rm -f "$CHECKS_FILE"' EXIT

record() { printf '%s\t%s\t%s\n' "$1" "$2" "$3" >> "$CHECKS_FILE"; }
pass() { record "$1" passed "$2"; }
fail() { record "$1" failed "$2"; }
not_evaluated() { record "$1" not-evaluated "$2"; }

exists_f() { [ -f "$1" ] && [ -r "$1" ]; }
json_ok() { jq . "$1" >/dev/null 2>&1; }

host_cli_for() {
    case "$1" in
        claude) printf 'claude' ;;
        codex) printf 'codex' ;;
        agy) printf 'agy' ;;
        codebuddy) printf 'codebuddy' ;;
    esac
}

cli_present() {
    local bin="$1"
    if [ -n "$CLI_DIR" ]; then
        [ -x "$CLI_DIR/$bin" ]
        return
    fi
    command -v "$bin" >/dev/null 2>&1
}

# JSON MCP row readers (Claude top-level and mcpServers-wrapped shapes).
row_enabled_json() {
    # $1 file -- "true" when a meta-cc row exists and is not disabled.
    jq -r '
        ((.mcpServers // {})["meta-cc"] // .["meta-cc"] // null) as $row
        | if $row == null then "absent"
          elif ($row.disabled == true) then "disabled"
          elif ((.disabledMcpServers // []) | index("meta-cc")) != null then "disabled"
          else "enabled" end
    ' "$1" 2>/dev/null
}

row_marker_json() {
    jq -r '((.mcpServers // {})["meta-cc"] // .["meta-cc"] // {}) | (.env // {}) | .META_CC_HOST // empty' "$1" 2>/dev/null
}

row_launcher_json() {
    jq -r '((.mcpServers // {})["meta-cc"] // .["meta-cc"] // {}) | (.args // []) | .[0] // empty' "$1" 2>/dev/null
}

row_binary_json() {
    jq -r '((.mcpServers // {})["meta-cc"] // .["meta-cc"] // {}) | (.env // {}) | .META_CC_MCP_BINARY // empty' "$1" 2>/dev/null
}

# TOML readers (Codex managed block shape).
toml_mcp_field() {
    # $1 file, $2 key in [mcp_servers.meta-cc] (enabled|command|cwd)
    awk -v want="$2" '
        /^[[:space:]]*\[/ {
            sec = $0
            gsub(/^[[:space:]]*\[/, "", sec)
            gsub(/\][[:space:]]*$/, "", sec)
            next
        }
        sec == "mcp_servers.meta-cc" && $0 ~ ("^[[:space:]]*" want "[[:space:]]*=") {
            v = $0
            sub(/^[^=]*=[[:space:]]*/, "", v)
            gsub(/^"|"[[:space:]]*$/, "", v)
            sub(/[[:space:]]*#.*$/, "", v)
            print v
            exit
        }
    ' "$1" 2>/dev/null
}

toml_mcp_env() {
    awk -v want="$2" '
        /^[[:space:]]*\[/ {
            sec = $0
            gsub(/^[[:space:]]*\[/, "", sec)
            gsub(/\][[:space:]]*$/, "", sec)
            next
        }
        sec == "mcp_servers.meta-cc.env" && $0 ~ ("^[[:space:]]*" want "[[:space:]]*=") {
            v = $0
            sub(/^[^=]*=[[:space:]]*/, "", v)
            gsub(/^"|"[[:space:]]*$/, "", v)
            sub(/[[:space:]]*#.*$/, "", v)
            print v
            exit
        }
    ' "$1" 2>/dev/null
}

toml_meta_cc_plugin_enabled_count() {
    # count [plugins."meta-cc@..."] tables whose enabled = true
    awk '
        /^[[:space:]]*\[/ {
            sec = $0
            gsub(/^[[:space:]]*\[/, "", sec)
            gsub(/\][[:space:]]*$/, "", sec)
            next
        }
        sec ~ /^plugins\."meta-cc@/ && $0 ~ /^[[:space:]]*enabled[[:space:]]*=/ {
            v = $0
            sub(/^[^=]*=[[:space:]]*/, "", v)
            gsub(/[[:space:]]/, "", v)
            if (v == "true") c++
        }
        END { print c + 0 }
    ' "$1" 2>/dev/null
}

# Resolve a launcher path to a readable file. Relative paths resolve against $2.
launcher_state() {
    # $1 launcher, $2 base dir (may be empty)
    local launcher="$1" base="$2" p
    if [ -z "$launcher" ]; then
        printf 'missing'
        return
    fi
    case "$launcher" in
        '${CLAUDE_PLUGIN_ROOT}'*)
            p="${base}${launcher#\$\{CLAUDE_PLUGIN_ROOT\}}"
            ;;
        /*)
            p="$launcher"
            ;;
        *)
            p="${base}/${launcher}"
            ;;
    esac
    if exists_f "$p"; then printf 'ok:%s' "$p"; else printf 'missing:%s' "$p"; fi
}

read_version() {
    # best-effort; prints the version or empty
    local f="$1" expr="${2:-.version}"
    jq -r "${expr} // empty" "$f" 2>/dev/null
}

# ---------------------------------------------------------------------------
# host checks
# ---------------------------------------------------------------------------

check_claude() {
    local h="claude" bin install_file user_settings user_local ws_settings ws_local
    bin="$(host_cli_for "$h")"
    install_file="$(home_suffix_path "$(host_decl "$h" '.userInstall.pathSuffix')")"
    user_settings="$(host_decl "$h" '.userInstall.settingsFile')"
    user_settings="${user_settings/#\$HOME/$HOME_DIR}"
    [ -n "$user_settings" ] || user_settings="$HOME_DIR/.claude/settings.json"
    user_local="$HOME_DIR/.claude/settings.local.json"
    ws_settings="$WORKSPACE/.claude/settings.json"
    ws_local="$WORKSPACE/.claude/settings.local.json"

    if cli_present "$bin"; then pass "$h.cli" "$bin on PATH"; else not_evaluated "$h.cli" "$bin CLI not found (cannot read the install from a missing client)"; fi

    local readable=0 f
    for f in "$install_file" "$user_settings" "$user_local" "$ws_settings" "$ws_local"; do
        [ -f "$f" ] && readable=1
    done
    if [ "$readable" -eq 0 ]; then
        not_evaluated "$h.config" "no Claude Code install/settings file under $HOME_DIR or $WORKSPACE"
    else
        pass "$h.config" "Claude Code install/settings files are present"
    fi

    # enabled rows, per settings file; more than one meta-cc row in one file is drift
    local doubled="" total_enabled=0 count unreadable=0
    for f in "$user_settings" "$user_local" "$ws_settings" "$ws_local"; do
        [ -f "$f" ] || continue
        if ! json_ok "$f"; then
            not_evaluated "$h.settingsReadable" "cannot parse $f"
            unreadable=1
            continue
        fi
        count="$(jq -r '[.enabledPlugins // {} | to_entries[] | select(.key | startswith("meta-cc@")) | select(.value == true)] | length' "$f" 2>/dev/null)"
        count="${count:-0}"
        total_enabled=$((total_enabled + count))
        [ "$count" -gt 1 ] && doubled="$doubled $f($count)"
    done
    if [ -n "$doubled" ]; then
        fail "$h.singleEnabled" "more than one enabled meta-cc plugin row in:$doubled"
    elif [ "$total_enabled" -eq 0 ]; then
        if [ "$unreadable" -gt 0 ]; then
            not_evaluated "$h.registration" "no enabled meta-cc plugin row in the readable settings; a settings file is unparseable, so the row cannot be judged"
        elif cli_present "$bin"; then
            fail "$h.registration" "no enabled meta-cc plugin row although the $bin CLI is installed (deployment drift)"
        else
            not_evaluated "$h.registration" "no enabled meta-cc plugin row and no $bin CLI to judge"
        fi
    else
        pass "$h.singleEnabled" "$total_enabled enabled meta-cc plugin row(s), at most one per scope"
    fi

    # install record, marker, launcher
    if ! [ -f "$install_file" ] || ! json_ok "$install_file"; then
        not_evaluated "$h.installRecord" "cannot read $install_file"
        return
    fi
    local install_path version plugin_key
    install_path="$(jq -r '
        [.plugins | to_entries[] | select(.key | startswith("meta-cc@")) | .value[]?]
        | (last // {}) | .installPath // empty
    ' "$install_file" 2>/dev/null)"
    plugin_key="$(jq -r '[.plugins | keys[] | select(startswith("meta-cc@"))] | last // empty' "$install_file" 2>/dev/null)"
    version="$(jq -r '
        [.plugins | to_entries[] | select(.key | startswith("meta-cc@")) | .value[]?]
        | (last // {}) | .version // empty
    ' "$install_file" 2>/dev/null)"
    if [ -z "$install_path" ]; then
        not_evaluated "$h.installRecord" "no installed meta-cc plugin record to inspect"
        return
    fi
    pass "$h.installRecord" "${plugin_key:-meta-cc} installed at $install_path"
    if [ -n "$version" ]; then
        pass "$h.versionReading" "installed version $version (informational)"
    else
        not_evaluated "$h.versionReading" "installed record carries no version"
    fi
    if [ -f "$install_path/.mcp.json" ] && json_ok "$install_path/.mcp.json"; then
        local marker
        marker="$(row_marker_json "$install_path/.mcp.json")"
        if [ "$marker" = "$h" ]; then
            pass "$h.hostMarker" "installed plugin pins META_CC_HOST=$h"
        else
            fail "$h.hostMarker" "installed plugin pins META_CC_HOST='${marker:-<missing>}', want '$h'"
        fi
    else
        not_evaluated "$h.hostMarker" "cannot read $install_path/.mcp.json"
    fi
    if [ -f "$install_path/scripts/launch-mcp.js" ]; then
        pass "$h.launcher" "$install_path/scripts/launch-mcp.js is readable"
    else
        fail "$h.launcher" "installed launcher is missing: $install_path/scripts/launch-mcp.js"
    fi
}

check_codex() {
    local h="codex" bin user_cfg ws_cfg
    bin="$(host_cli_for "$h")"
    user_cfg="$(home_suffix_path "$(host_decl "$h" '.userInstall.pathSuffix')")"
    ws_cfg="$(workspace_project_path "$(host_decl "$h" '.projectConfig')")"

    if cli_present "$bin"; then pass "$h.cli" "$bin on PATH"; else not_evaluated "$h.cli" "$bin CLI not found"; fi

    local readable=0
    [ -f "$user_cfg" ] && readable=1
    [ -f "$ws_cfg" ] && readable=1
    if [ "$readable" -eq 0 ]; then
        not_evaluated "$h.config" "no Codex config under $HOME_DIR or $WORKSPACE"
        return
    fi
    pass "$h.config" "Codex config file(s) present"

    local user_plugin_count=0 ws_enabled=""
    if [ -f "$user_cfg" ]; then
        user_plugin_count="$(toml_meta_cc_plugin_enabled_count "$user_cfg")"
        user_plugin_count="${user_plugin_count:-0}"
    fi
    if [ -f "$ws_cfg" ]; then
        ws_enabled="$(toml_mcp_field "$ws_cfg" enabled)"
        if [ -z "$ws_enabled" ]; then
            # a [mcp_servers.meta-cc] table without an explicit enabled key is enabled
            if grep -qE '^[[:space:]]*\[mcp_servers\.meta-cc\]' "$ws_cfg"; then ws_enabled="true"; fi
        fi
    fi
    local channels=0
    [ "$user_plugin_count" -gt 0 ] && channels=$((channels + 1))
    [ "$ws_enabled" = "true" ] && channels=$((channels + 1))

    if [ "$channels" -gt 1 ]; then
        fail "$h.singleEnabled" "user plugin and project MCP row are both enabled (two channels coexist)"
    elif [ "$channels" -eq 0 ]; then
        if cli_present "$bin"; then
            fail "$h.registration" "no enabled meta-cc channel although the $bin CLI is installed (deployment drift)"
        else
            not_evaluated "$h.registration" "no enabled meta-cc channel and no $bin CLI to judge"
        fi
    else
        pass "$h.singleEnabled" "exactly one enabled meta-cc channel"
    fi

    if [ "$ws_enabled" = "true" ]; then
        local marker command cwd launcher
        marker="$(toml_mcp_env "$ws_cfg" META_CC_HOST)"
        command="$(toml_mcp_field "$ws_cfg" command)"
        cwd="$(toml_mcp_field "$ws_cfg" cwd)"
        if [ "$marker" = "$h" ]; then
            pass "$h.hostMarker" "project MCP row pins META_CC_HOST=$h"
        else
            fail "$h.hostMarker" "project MCP row pins META_CC_HOST='${marker:-<missing>}', want '$h'"
        fi
        if [ -n "$cwd" ]; then
            cwd="${cwd/#\~/$HOME_DIR}"
            if [ -d "$cwd" ]; then
                pass "$h.cwd" "declared cwd resolves: $cwd"
            else
                fail "$h.cwd" "declared cwd does not exist: $cwd"
            fi
        else
            not_evaluated "$h.cwd" "MCP row declares no cwd"
        fi
        local base="${cwd:-$WORKSPACE}"
        launcher="$(launcher_state "$command" "$base")"
        case "$launcher" in
            ok:*) pass "$h.launcher" "launcher is readable: ${launcher#ok:}" ;;
            missing:*) fail "$h.launcher" "launcher does not resolve: ${launcher#missing:}" ;;
            *) not_evaluated "$h.launcher" "MCP row declares no command" ;;
        esac
    else
        # user-plugin channel: read the package cache for the marker/version
        local pkg=""
        pkg="$(find "$HOME_DIR/.codex/plugins/cache" -maxdepth 5 -type d -path '*/meta-cc/*' -name '[0-9]*' 2>/dev/null | sort -V | tail -1)"
        if [ -n "$pkg" ] && [ -f "$pkg/.codex-plugin/plugin.json" ]; then
            local marker version
            version="$(read_version "$pkg/.codex-plugin/plugin.json")"
            marker=""
            if [ -f "$pkg/.codex-mcp.json" ]; then
                marker="$(jq -r '.mcpServers["meta-cc"].env.META_CC_HOST // empty' "$pkg/.codex-mcp.json" 2>/dev/null)"
            fi
            if [ -z "$marker" ] && [ -f "$pkg/.codex-plugin/.mcp.json" ]; then
                marker="$(jq -r '.mcpServers["meta-cc"].env.META_CC_HOST // empty' "$pkg/.codex-plugin/.mcp.json" 2>/dev/null)"
            fi
            if [ "$marker" = "$h" ]; then
                pass "$h.hostMarker" "installed plugin package pins META_CC_HOST=$h"
            elif [ -z "$marker" ]; then
                not_evaluated "$h.hostMarker" "cannot read a host marker from $pkg"
            else
                fail "$h.hostMarker" "installed plugin package pins META_CC_HOST='$marker', want '$h'"
            fi
            if [ -n "$version" ]; then
                pass "$h.versionReading" "installed plugin version $version (informational)"
            else
                not_evaluated "$h.versionReading" "installed plugin manifest has no version"
            fi
        else
            not_evaluated "$h.hostMarker" "cannot locate the installed meta-cc Codex plugin package"
            not_evaluated "$h.versionReading" "cannot locate the installed meta-cc Codex plugin package"
        fi
    fi
}

check_json_mcp_host() {
    # shared by agy and codebuddy: user + workspace JSON mcp_config surfaces
    local h="$1" bin user_cfg ws_cfg user_base ws_base
    bin="$(host_cli_for "$h")"
    user_cfg="$(home_suffix_path "$(host_decl "$h" '.userInstall.pathSuffix')")"
    ws_cfg="$(workspace_project_path "$(host_decl "$h" '.projectConfig')")"
    # projectScoped=false declares projectConfig=false -> no workspace surface
    if [ "$ws_cfg" = "false" ] || [ -z "$ws_cfg" ]; then ws_cfg=""; fi
    user_base="$HOME_DIR/.local/share/meta-cc"
    ws_base="$WORKSPACE"

    if cli_present "$bin"; then pass "$h.cli" "$bin on PATH"; else not_evaluated "$h.cli" "$bin CLI not found"; fi

    local readable=0
    [ -n "$user_cfg" ] && [ -f "$user_cfg" ] && readable=1
    [ -n "$ws_cfg" ] && [ -f "$ws_cfg" ] && readable=1
    if [ "$readable" -eq 0 ]; then
        not_evaluated "$h.config" "no $h MCP config found"
        return
    fi
    pass "$h.config" "$h MCP config file(s) present"

    local user_state="absent" ws_state="absent" f unreadable=0
    if [ -n "$user_cfg" ] && [ -f "$user_cfg" ]; then
        if json_ok "$user_cfg"; then user_state="$(row_enabled_json "$user_cfg")"; else not_evaluated "$h.settingsReadable" "cannot parse $user_cfg"; unreadable=1; fi
    fi
    if [ -n "$ws_cfg" ] && [ -f "$ws_cfg" ]; then
        if json_ok "$ws_cfg"; then ws_state="$(row_enabled_json "$ws_cfg")"; else not_evaluated "$h.settingsReadable" "cannot parse $ws_cfg"; unreadable=1; fi
    fi

    local enabled=0
    [ "$user_state" = "enabled" ] && enabled=$((enabled + 1))
    [ "$ws_state" = "enabled" ] && enabled=$((enabled + 1))
    if [ "$enabled" -gt 1 ]; then
        fail "$h.singleEnabled" "two enabled meta-cc rows coexist (user + workspace)"
    elif [ "$enabled" -eq 0 ]; then
        if [ "$unreadable" -gt 0 ]; then
            not_evaluated "$h.registration" "no enabled meta-cc MCP row in the readable config; a config file is unparseable, so the row cannot be judged"
        elif cli_present "$bin"; then
            fail "$h.registration" "no enabled meta-cc MCP row although the $bin CLI is installed (deployment drift)"
        else
            not_evaluated "$h.registration" "no enabled meta-cc MCP row and no $bin CLI to judge (user=$user_state workspace=$ws_state)"
        fi
        return
    else
        pass "$h.singleEnabled" "exactly one enabled meta-cc row"
    fi

    local row_file row_base marker launcher binary version base
    if [ "$ws_state" = "enabled" ]; then
        row_file="$ws_cfg"; row_base="$ws_base"
    else
        row_file="$user_cfg"; row_base="$user_base"
    fi
    marker="$(row_marker_json "$row_file")"
    if [ "$marker" = "$h" ]; then
        pass "$h.hostMarker" "row pins META_CC_HOST=$h"
    else
        fail "$h.hostMarker" "row pins META_CC_HOST='${marker:-<missing>}', want '$h'"
    fi

    binary="$(row_binary_json "$row_file")"
    if [ -n "$binary" ]; then
        if exists_f "$binary"; then
            pass "$h.devBinary" "META_CC_MCP_BINARY is readable: $binary"
        else
            fail "$h.devBinary" "META_CC_MCP_BINARY does not exist: $binary"
        fi
    fi
    launcher="$(row_launcher_json "$row_file")"
    launcher="$(launcher_state "$launcher" "$row_base")"
    case "$launcher" in
        ok:*) pass "$h.launcher" "launcher is readable: ${launcher#ok:}" ;;
        missing:*) fail "$h.launcher" "launcher does not resolve: ${launcher#missing:}" ;;
        *) not_evaluated "$h.launcher" "row declares no launcher" ;;
    esac

    base="$row_base"
    if [ -n "$binary" ]; then
        base="$(dirname "$binary")"
        [ -d "$base" ] || base="$row_base"
    fi
    version=""
    for f in "$base/.antigravity-plugin/plugin.json" "$base/.claude-plugin/plugin.json" "$base/plugin-src/.antigravity-plugin/plugin.json" "$base/plugin-src/.claude-plugin/plugin.json"; do
        if [ -f "$f" ]; then version="$(read_version "$f")"; [ -n "$version" ] && break; fi
    done
    if [ -n "$version" ]; then
        pass "$h.versionReading" "installed version $version (informational)"
    else
        not_evaluated "$h.versionReading" "no readable plugin manifest under $base"
    fi
}

# ---------------------------------------------------------------------------
# report
# ---------------------------------------------------------------------------

host_verdict() {
    local h="$1" f na
    # .versionReading is informational: it is printed but never decides the verdict.
    f="$(awk -F'\t' -v p="$h." '$1 ~ ("^" p) && $1 !~ /\.versionReading$/ && $2 == "failed" {c++} END {print c+0}' "$CHECKS_FILE")"
    na="$(awk -F'\t' -v p="$h." '$1 ~ ("^" p) && $1 !~ /\.versionReading$/ && $2 == "not-evaluated" {c++} END {print c+0}' "$CHECKS_FILE")"
    if [ "$f" -gt 0 ]; then printf 'incompatible'
    elif [ "$na" -gt 0 ]; then printf 'not-evaluated'
    else printf 'compatible'; fi
}

emit_report() {
    local n_fail n_na verdict code hosts_to_show="$CANONICAL_HOSTS"
    n_fail="$(awk -F'\t' '$1 !~ /\.versionReading$/ && $2 == "failed" {c++} END {print c+0}' "$CHECKS_FILE")"
    n_na="$(awk -F'\t' '$1 !~ /\.versionReading$/ && $2 == "not-evaluated" {c++} END {print c+0}' "$CHECKS_FILE")"
    if [ "$n_fail" -gt 0 ]; then
        verdict="incompatible"; code=1
    elif [ "$n_na" -gt 0 ]; then
        verdict="not-evaluated"; code=3
    else
        verdict="compatible"; code=0
    fi

    if [ "$AS_JSON" -eq 1 ]; then
        local checks_json hosts_json
        checks_json="$(jq -R -s '
            split("\n")
            | map(select(length > 0) | split("\t") | {name: .[0], state: .[1], detail: (.[2:] | join("\t"))})
        ' "$CHECKS_FILE")"
        hosts_json="$(for h in $hosts_to_show; do
            printf '%s\t%s\n' "$h" "$(host_verdict "$h")"
        done | jq -R -s 'split("\n") | map(select(length > 0) | split("\t") | {host: .[0], verdict: .[1]})')"
        jq -n --arg workspace "$WORKSPACE" --arg home "$HOME_DIR" \
            --arg verdict "$verdict" --argjson exitCode "$code" \
            --argjson checks "$checks_json" --argjson hosts "$hosts_json" \
            '{workspace: $workspace, home: $home, hosts: $hosts, checks: $checks, verdict: $verdict, exit: $exitCode}'
    else
        echo "host-doctor - READ-ONLY machine-state doctor for meta-cc's four hosts"
        echo "workspace: $WORKSPACE"
        echo "home: $HOME_DIR"
        if [ -n "$ONLY_HOST" ]; then echo "host filter: $ONLY_HOST"; fi
        echo ""
        while IFS=$'\t' read -r name state detail; do
            case "$state" in
                passed) tag="PASS" ;;
                failed) tag="FAIL" ;;
                *) tag="N/A " ;;
            esac
            printf '  [%s] %-32s %s\n' "$tag" "$name" "$detail"
        done < "$CHECKS_FILE"
        echo ""
        echo "Per-host:"
        local h
        for h in $hosts_to_show; do
            printf '  %-10s %s\n' "$h" "$(host_verdict "$h")"
        done
        echo ""
        printf 'verdict: %s (checks=%s failed=%s not-evaluated=%s)\n' \
            "$verdict" "$(wc -l < "$CHECKS_FILE" | tr -d ' ')" "$n_fail" "$n_na"
    fi
    return "$code"
}

# ---------------------------------------------------------------------------
# self-test
# ---------------------------------------------------------------------------

write_cli() {
    mkdir -p "$1"
    printf '#!/bin/sh\nexit 0\n' > "$1/$2"
    chmod +x "$1/$2"
}

build_self_test_fixture() {
    local fix="$1"
    local home="$fix/home" ws="$fix/workspace" cli="$fix/cli"
    mkdir -p "$home" "$ws" "$cli"

    # claude: user-scope release row + workspace-scope dev row, installed plugin
    mkdir -p "$home/.claude/plugins" "$home/.claude" "$ws/.claude"
    cat > "$home/.claude/plugins/installed_plugins.json" <<EOF
{"version":2,"plugins":{"meta-cc@meta-cc-marketplace":[{"scope":"user","installPath":"$home/.claude/plugins/cache/meta-cc-marketplace/meta-cc/1.0.0","version":"1.0.0"}]}}
EOF
    mkdir -p "$home/.claude/plugins/cache/meta-cc-marketplace/meta-cc/1.0.0/scripts"
    cat > "$home/.claude/plugins/cache/meta-cc-marketplace/meta-cc/1.0.0/.mcp.json" <<'EOF'
{"meta-cc":{"command":"node","args":["${CLAUDE_PLUGIN_ROOT}/scripts/launch-mcp.js"],"env":{"META_CC_HOST":"claude"}}}
EOF
    : > "$home/.claude/plugins/cache/meta-cc-marketplace/meta-cc/1.0.0/scripts/launch-mcp.js"
    printf '{"enabledPlugins":{"meta-cc@meta-cc-marketplace":true}}\n' > "$home/.claude/settings.json"
    printf '{"enabledPlugins":{"meta-cc@meta-cc-dev":true}}\n' > "$ws/.claude/settings.json"

    # codex: user plugin disabled, project MCP row enabled with a staged binary
    mkdir -p "$home/.codex" "$ws/.codex" "$ws/plugin-src/bin"
    cat > "$home/.codex/config.toml" <<'EOF'
[plugins."meta-cc@meta-cc-marketplace"]
enabled = false
EOF
    cat > "$ws/.codex/config.toml" <<EOF
[plugins."meta-cc@meta-cc-marketplace"]
enabled = false

[mcp_servers.meta-cc]
enabled = true
command = "./plugin-src/bin/meta-cc-mcp"
args = []
cwd = "$ws"

[mcp_servers.meta-cc.env]
META_CC_HOST = "codex"
EOF
    : > "$ws/plugin-src/bin/meta-cc-mcp"
    chmod +x "$ws/plugin-src/bin/meta-cc-mcp"

    # agy: workspace-scope row only
    mkdir -p "$home/.gemini/config" "$ws/.agents" "$ws/scripts" "$ws/plugin-src/.antigravity-plugin"
    printf '{"mcpServers":{"other":{"command":"node"}}}\n' > "$home/.gemini/config/mcp_config.json"
    cat > "$ws/.agents/mcp_config.json" <<EOF
{"mcpServers":{"meta-cc":{"command":"node","args":["$ws/scripts/launch-mcp.js"],"env":{"META_CC_HOST":"agy"}}}}
EOF
    : > "$ws/scripts/launch-mcp.js"
    printf '{"version":"1.0.0"}\n' > "$ws/plugin-src/.antigravity-plugin/plugin.json"

    # codebuddy: user-scope row only, stable install launcher
    mkdir -p "$home/.codebuddy" "$home/.local/share/meta-cc/scripts" "$home/.local/share/meta-cc/.claude-plugin"
    : > "$home/.local/share/meta-cc/scripts/launch-mcp.js"
    cat > "$home/.codebuddy/.mcp.json" <<EOF
{"mcpServers":{"meta-cc":{"type":"stdio","command":"node","args":["$home/.local/share/meta-cc/scripts/launch-mcp.js"],"env":{"META_CC_HOST":"codebuddy"}}}}
EOF
    printf '{"version":"1.0.0"}\n' > "$home/.local/share/meta-cc/.claude-plugin/plugin.json"

    write_cli "$cli" claude
    write_cli "$cli" codex
    write_cli "$cli" agy
    write_cli "$cli" codebuddy
}

run_self_test() {
    local tmp failures=0
    tmp="$(mktemp -d "${TMPDIR:-/tmp}/meta-cc-host-doctor-selftest.XXXXXX")"
    # shellcheck disable=SC2064
    trap "rm -rf '$tmp'" EXIT

    run_case() {
        local name="$1" want="$2"
        shift 2
        local got=0
        "$@" >"$tmp/case.log" 2>&1 || got=$?
        if [ "$got" -eq "$want" ]; then
            echo "self-test: $name expected=$want got=$got PASS"
        else
            echo "self-test: $name expected=$want got=$got FAIL"
            sed 's/^/    /' "$tmp/case.log" | tail -25
            failures=$((failures + 1))
        fi
    }

    local base="$tmp/base"
    build_self_test_fixture "$base"

    # The fixture embeds machine-local absolute paths (install dirs, launcher
    # paths). A copied arm must rewrite those to its own root, otherwise the arm
    # would still read the base fixture's files.
    clone_arm() {
        local arm="$1"
        cp -R "$base" "$arm"
        find "$arm" -type f \( -name '*.json' -o -name '*.toml' \) -print0 \
            | xargs -0 sed -i "s|$base|$arm|g"
    }

    doctor() {
        bash "$0" --workspace "$1/workspace" --home "$1/home" --cli-dir "$1/cli"
    }

    run_case "clean machine state" 0 doctor "$base"

    local arm

    arm="$tmp/double-claude-row"
    clone_arm "$arm"
    jq '.enabledPlugins["meta-cc@meta-cc-marketplace"] = true | .enabledPlugins["meta-cc@meta-cc-dev"] = true' \
        "$arm/home/.claude/settings.json" > "$arm/tmp.json" && mv "$arm/tmp.json" "$arm/home/.claude/settings.json"
    run_case "two enabled rows in one scope is incompatible" 1 doctor "$arm"

    arm="$tmp/wrong-marker"
    clone_arm "$arm"
    jq '.mcpServers["meta-cc"].env.META_CC_HOST = "claude"' \
        "$arm/workspace/.agents/mcp_config.json" > "$arm/tmp.json" && mv "$arm/tmp.json" "$arm/workspace/.agents/mcp_config.json"
    run_case "wrong host marker is incompatible" 1 doctor "$arm"

    arm="$tmp/double-agy-channel"
    clone_arm "$arm"
    cat > "$arm/home/.gemini/config/mcp_config.json" <<EOF
{"mcpServers":{"meta-cc":{"command":"node","args":["$arm/home/.local/share/meta-cc/scripts/launch-mcp.js"],"env":{"META_CC_HOST":"agy"}}}}
EOF
    mkdir -p "$arm/home/.local/share/meta-cc/scripts"
    : > "$arm/home/.local/share/meta-cc/scripts/launch-mcp.js"
    run_case "two enabled agy channels is incompatible" 1 doctor "$arm"

    arm="$tmp/missing-launcher"
    clone_arm "$arm"
    rm -f "$arm/home/.local/share/meta-cc/scripts/launch-mcp.js"
    run_case "registered launcher missing is incompatible" 1 doctor "$arm"

    arm="$tmp/missing-cli"
    clone_arm "$arm"
    rm -f "$arm/cli/codebuddy"
    run_case "missing host CLI is not-evaluated, not incompatible" 3 doctor "$arm"

    arm="$tmp/unreadable-config"
    clone_arm "$arm"
    printf '{ not json\n' > "$arm/workspace/.agents/mcp_config.json"
    run_case "unreadable config is not-evaluated, not incompatible" 3 doctor "$arm"

    arm="$tmp/absent-registration"
    clone_arm "$arm"
    rm -f "$arm/home/.codebuddy/.mcp.json"
    printf '{"mcpServers":{}}\n' > "$arm/home/.codebuddy/.mcp.json"
    run_case "missing registration with the host CLI installed is incompatible" 1 doctor "$arm"

    arm="$tmp/absent-registration-no-cli"
    clone_arm "$arm"
    printf '{"mcpServers":{}}\n' > "$arm/home/.codebuddy/.mcp.json"
    rm -f "$arm/cli/codebuddy"
    run_case "missing registration without the host CLI is not-evaluated" 3 doctor "$arm"

    # The doctor judges the SAME declaration the parity checker reads; an
    # unreadable declaration has no reproducible machine comparison.
    arm="$tmp/fake-repo"
    mkdir -p "$arm/plugin-src" "$arm/scripts/checks"
    cp "$0" "$arm/scripts/checks/host-doctor.sh"
    printf '{ not json\n' > "$arm/plugin-src/hosts.json"
    run_case "unreadable hosts.json declaration is not-evaluated" 3 \
        bash "$arm/scripts/checks/host-doctor.sh" --workspace "$base/workspace" --home "$base/home" --cli-dir "$base/cli"

    if [ "$failures" -eq 0 ]; then
        echo "self-test: all arms passed"
        return 0
    fi
    echo "self-test: $failures arm(s) FAILED"
    return 1
}

# ---------------------------------------------------------------------------
# entry
# ---------------------------------------------------------------------------

if [ "$SELF_TEST" -eq 1 ]; then
    run_self_test
    exit $?
fi

for h in $CANONICAL_HOSTS; do
    if [ -n "$ONLY_HOST" ] && [ "$h" != "$ONLY_HOST" ]; then
        continue
    fi
    case "$h" in
        claude) check_claude ;;
        codex) check_codex ;;
        agy) check_json_mcp_host agy ;;
        codebuddy) check_json_mcp_host codebuddy ;;
    esac
done

emit_report
exit $?
