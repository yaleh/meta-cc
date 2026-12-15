#!/usr/bin/env bash
#
# host-parity-check.sh - READ-ONLY repo-state parity checker for meta-cc's four hosts.
#
# Companion to host-doctor.sh:
#   * host-doctor        answers "what does THIS MACHINE actually have installed?"
#   * host-parity-check  answers "what does THIS REPO actually ship for each host?"
#
# Both read plugin-src/hosts.json (the single host declaration). This checker makes the
# repo-side claim falsifiable without a host CLI:
#   * every declared host appears in hostOrder and hosts, with every required field;
#   * every tracked registration file exists, parses, pins META_CC_HOST=<host> and
#     names a launcher whose source exists in the repo;
#   * every declared skill is shipped at its declared source path and manifest;
#   * the hosts' skill sets cannot drift apart (the quay 15/12/1 defect);
#   * the six version surfaces agree with internal/version/release.json
#     (release carriers bare, Claude dev carriers -dev);
#   * delivery-manifest.json declares exactly the release artifacts that
#     .github/workflows/release.yml produces -- missing AND extra both fail closed.
#
# Exit semantics (three-valued, same contract as host-doctor.sh):
#   0 = every repo surface is present and consistent (compatible)
#   1 = at least one violation (incompatible)
#   3 = the check could not be evaluated: hosts.json / release.json /
#       delivery-manifest.json unreadable, a required command missing, ...
#   2 = usage error
#
# Usage:
#   bash scripts/checks/host-parity-check.sh [--root <dir>] [--json]
#        [--delivery-dir <staged-packages-dir>] [--self-test]
#        [--print-expected-staged]
#
# READ-ONLY: nothing outside an explicit --self-test temp dir is written.

set -uo pipefail

# Host and skill names are intentionally iterated as space-separated lists.
# shellcheck disable=SC2086

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEFAULT_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"

ROOT="$DEFAULT_ROOT"
AS_JSON=0
SELF_TEST=0
DELIVERY_DIR=""
PRINT_STAGED=0

readonly CANONICAL_HOSTS="claude codex agy codebuddy"

usage() {
    cat <<'EOF'
host-parity-check - READ-ONLY repo-state parity checker for meta-cc's four hosts

usage: bash scripts/checks/host-parity-check.sh [options]

  --root <dir>               repository root to judge (default: this script's repo)
  --json                     machine-readable report (one object)
  --delivery-dir <dir>       also compare a staged packages/ directory with the
                             delivery-manifest (missing AND extra both fail)
  --print-expected-staged    print the concrete artifact names the manifest expects
                             for the current release version (one per line)
  --self-test                run the checker's fixture-based self-test
  -h, --help                 this help

Exit: 0 = parity holds - 1 = at least one violation - 3 = not evaluable - 2 = usage
EOF
}

while [ $# -gt 0 ]; do
    case "$1" in
        --root)
            [ $# -ge 2 ] || { echo "host-parity-check: --root needs a value" >&2; exit 2; }
            ROOT="$2"
            shift 2
            ;;
        --json)
            AS_JSON=1
            shift
            ;;
        --delivery-dir)
            [ $# -ge 2 ] || { echo "host-parity-check: --delivery-dir needs a value" >&2; exit 2; }
            DELIVERY_DIR="$2"
            shift 2
            ;;
        --print-expected-staged)
            PRINT_STAGED=1
            shift
            ;;
        --self-test)
            SELF_TEST=1
            shift
            ;;
        -h|--help)
            usage
            exit 0
            ;;
        *)
            echo "host-parity-check: unknown argument: $1" >&2
            usage >&2
            exit 2
            ;;
    esac
done

if ! command -v jq >/dev/null 2>&1; then
    echo "host-parity-check: not-evaluated: jq is required to read the JSON declarations" >&2
    exit 3
fi

if ! ROOT="$(cd "$ROOT" 2>/dev/null && pwd)"; then
    echo "host-parity-check: not-evaluated: --root is not a readable directory" >&2
    exit 3
fi

# ---------------------------------------------------------------------------
# check accumulation
# ---------------------------------------------------------------------------

CHECKS_FILE="$(mktemp "${TMPDIR:-/tmp}/meta-cc-host-parity.XXXXXX")"
trap 'rm -f "$CHECKS_FILE"' EXIT

record() { printf '%s\t%s\t%s\n' "$1" "$2" "$3" >> "$CHECKS_FILE"; }
pass() { record "$1" passed "$2"; }
fail() { record "$1" failed "$2"; }
not_evaluated() { record "$1" not-evaluated "$2"; }

exists() { [ -e "$ROOT/$1" ]; }
is_file() { [ -f "$ROOT/$1" ]; }
is_dir() { [ -d "$ROOT/$1" ]; }

json_ok() { jq . "$1" >/dev/null 2>&1; }

# Print the concrete artifact names delivery-manifest.json expects for $1 version.
expected_staged_names() {
    local manifest="$1" version="$2"
    jq -r --arg ver "$version" '
        . as $m
        | .artifacts[]
        | if (.pattern | test("\\$\\{PLATFORM\\}")) then
              ($m.platformSets[.platformSet][]) as $p
              | .pattern | gsub("\\$\\{VERSION\\}"; $ver) | gsub("\\$\\{PLATFORM\\}"; $p)
          else
              .pattern | gsub("\\$\\{VERSION\\}"; $ver)
          end
    ' "$manifest" | sort -u
}

# Print the artifact templates .github/workflows/release.yml produces.
# Normalisation: ${platform}/${PLATFORM} -> ${PLATFORM}; a concrete non-Windows
# platform suffix -> ${PLATFORM}; only artifact-shaped tokens are kept
# (plugin/skills tokens must be .tar.gz; mcp tokens may be bare binaries).
workflow_artifact_templates() {
    local workflow="$1"
    grep -oE 'meta-cc-(plugin|skills|mcp)-[A-Za-z0-9._${}-]+|checksums\.txt' "$workflow" 2>/dev/null \
        | sed -e 's/\${platform}/${PLATFORM}/g' -e 's/\${PLATFORM}/${PLATFORM}/g' \
        | while IFS= read -r token; do
            # GitHub expressions (${{ ... }}) are not literal file names, and the
            # job-summary table uses human placeholders ({version}/{platform}).
            case "$token" in
                *'${{'*|*'{version}'*|*'{platform}'*) continue ;;
            esac
            case "$token" in
                meta-cc-plugin-*|meta-cc-skills-*)
                    case "$token" in
                        *.tar.gz) printf '%s\n' "$token" ;;
                    esac
                    ;;
                meta-cc-mcp-*)
                    printf '%s\n' "$token" \
                        | sed -E -e 's/-(linux|darwin)-(amd64|arm64)$/-${PLATFORM}/' \
                                 -e 's/-windows-amd64\.exe$/-${PLATFORM}.exe/'
                    ;;
                checksums.txt)
                    printf '%s\n' "$token"
                    ;;
            esac
        done | sort -u
}

# ---------------------------------------------------------------------------
# main checker
# ---------------------------------------------------------------------------

run_check() {
    local hosts_json="$ROOT/plugin-src/hosts.json"

    # -- hosts.json ------------------------------------------------------
    if ! is_file "plugin-src/hosts.json" || ! json_ok "$hosts_json"; then
        not_evaluated "hostsJson.readable" "cannot read or parse plugin-src/hosts.json"
        return
    fi

    local host_order expected_order host_keys expected_keys
    host_order="$(jq -r '.hostOrder[]?' "$hosts_json" 2>/dev/null)"
    expected_order="$(printf '%s\n' $CANONICAL_HOSTS)"
    host_keys="$(jq -r '.hosts | keys[]?' "$hosts_json" 2>/dev/null | sort)"
    expected_keys="$(printf '%s\n' $CANONICAL_HOSTS | sort)"

    if [ "$host_order" = "$expected_order" ] && [ "$host_keys" = "$expected_keys" ]; then
        pass "hosts.declared" "hostOrder and hosts are exactly: $(printf '%s ' $CANONICAL_HOSTS)"
    else
        fail "hosts.declared" "hostOrder='$(printf '%s ' $host_order)' hosts='$(printf '%s ' $host_keys)' do not match the canonical four-host set"
    fi

    local h
    local skill_sets=""
    for h in $CANONICAL_HOSTS; do
        # -- required fields ---------------------------------------------
        if jq -e --arg h "$h" '
            (.hosts[$h]) as $x
            | ($x != null)
              and ($x.provider == $h)
              and (($x.role | type) == "string" and ($x.role | length) > 0)
              and (($x.invocation | type) == "string" and ($x.invocation | length) > 0)
              and (($x.config.path | type) == "string" and ($x.config.path | length) > 0)
              and ($x.config.hostEnvKey == "META_CC_HOST")
              and ($x.config.hostEnvValue == $h)
              and (($x.config.launcher | type) == "string" and ($x.config.launcher | length) > 0)
              and (($x.projectScoped | type) == "boolean")
              and (($x.skills | type) == "object")
              and (($x.userInstall | type) == "object")
              and (($x.userInstall.script | type) == "string" and ($x.userInstall.script | length) > 0)
              and ((($x.userInstall.configFile // $x.userInstall.pathSuffix // "") | length) > 0)
              and (($x.devChannel.command | type) == "string" and ($x.devChannel.command | length) > 0)
              and (($x.devChannel.script | type) == "string" and ($x.devChannel.script | length) > 0)
              and (($x.verify.cmd | type) == "string" and ($x.verify.cmd | length) > 0)
              and (($x.verify.exit | type) == "string" and ($x.verify.exit | length) > 0)
              and (($x.verify.script | type) == "string" and ($x.verify.script | length) > 0)
              and (($x.docs | type) == "array" and ($x.docs | length) > 0)
        ' "$hosts_json" >/dev/null 2>&1; then
            pass "$h.fields" "provider/config/skills/userInstall/devChannel/verify/docs all declared"
        else
            fail "$h.fields" "a required declaration field is missing or inconsistent"
        fi

        # -- tracked registration ---------------------------------------
        local cfg marker launcher
        cfg="$(jq -r --arg h "$h" '.hosts[$h].config.path // empty' "$hosts_json")"
        launcher="$(jq -r --arg h "$h" '.hosts[$h].config.launcher // empty' "$hosts_json")"
        if ! is_file "$cfg"; then
            fail "$h.registration" "tracked registration missing: $cfg"
        elif ! json_ok "$ROOT/$cfg"; then
            fail "$h.registration" "tracked registration is not valid JSON: $cfg"
        else
            marker="$(jq -r '((.mcpServers // {})["meta-cc"] // .["meta-cc"] // {}) | (.env // {}) | .META_CC_HOST // empty' "$ROOT/$cfg" 2>/dev/null)"
            local has_row
            has_row="$(jq -r '((.mcpServers // {})["meta-cc"] // .["meta-cc"] // null) != null' "$ROOT/$cfg" 2>/dev/null)"
            if [ "$has_row" != "true" ]; then
                fail "$h.registration" "$cfg has no meta-cc server row"
            elif [ "$marker" != "$h" ]; then
                fail "$h.registration" "$cfg pins META_CC_HOST='${marker:-<missing>}', want '$h'"
            elif ! is_file "plugin-src/scripts/launch-mcp.js"; then
                fail "$h.registration" "launcher source plugin-src/scripts/launch-mcp.js is missing (declared: $launcher)"
            elif printf '%s' "$launcher" | grep -q 'meta-cc-mcp' && ! is_dir "cmd/mcp-server"; then
                fail "$h.registration" "launcher names a staged binary but cmd/mcp-server is missing"
            else
                pass "$h.registration" "$cfg pins META_CC_HOST=$h and the launcher source exists"
            fi
        fi

        # -- skills delivery --------------------------------------------
        local delivery src manifest skills_missing="" skill_names
        delivery="$(jq -r --arg h "$h" '.hosts[$h].skills.delivery // empty' "$hosts_json")"
        src="$(jq -r --arg h "$h" '.hosts[$h].skills.source // empty' "$hosts_json")"
        manifest="$(jq -r --arg h "$h" '.hosts[$h].skills.manifest // empty' "$hosts_json")"
        skill_names="$(jq -r --arg h "$h" '.hosts[$h].skills.set[]?' "$hosts_json")"

        if [ "$delivery" = "none" ]; then
            if [ -z "$skill_names" ] && [ -z "$src" ] && [ -z "$manifest" ]; then
                pass "$h.skills" "delivery=none and no skill surface is declared"
            else
                fail "$h.skills" "delivery=none but a skill set/source/manifest is still declared"
            fi
        elif [ -z "$delivery" ]; then
            fail "$h.skills" "skills.delivery is not declared"
        else
            [ -n "$src" ] && [ -d "$ROOT/$src" ] || skills_missing="source dir '$src'"
            [ -n "$manifest" ] && is_file "$manifest" || skills_missing="$skills_missing manifest '$manifest'"
            local n
            for n in $skill_names; do
                is_file "$src/$n/SKILL.md" || skills_missing="$skills_missing $src/$n/SKILL.md"
            done
            if [ -z "$skill_names" ]; then
                fail "$h.skills" "delivery=$delivery but the declared skill set is empty"
            elif [ -n "$skills_missing" ]; then
                fail "$h.skills" "missing:$skills_missing"
            else
                pass "$h.skills" "delivery=$delivery ships $(printf '%s ' $skill_names)"
            fi
            skill_sets="$skill_sets$h:$(printf '%s ' $skill_names | tr ' ' ',' | sed 's/,$//') "
        fi

        # -- user install -------------------------------------------------
        local ui_script ui_surface
        ui_script="$(jq -r --arg h "$h" '.hosts[$h].userInstall.script // empty' "$hosts_json")"
        ui_surface="$(jq -r --arg h "$h" '(.hosts[$h].userInstall.configFile // .hosts[$h].userInstall.pathSuffix // empty)' "$hosts_json")"
        if [ "$ui_script" = "Makefile" ]; then
            if is_file "Makefile" && [ -n "$ui_surface" ]; then
                pass "$h.userInstall" "Makefile target with surface '$ui_surface'"
            else
                fail "$h.userInstall" "Makefile or the user-install surface declaration is missing"
            fi
        elif [ -n "$ui_script" ] && is_file "$ui_script" && [ -n "$ui_surface" ]; then
            pass "$h.userInstall" "$ui_script declares surface '$ui_surface'"
        else
            fail "$h.userInstall" "installer '$ui_script' or its surface declaration is missing"
        fi

        # -- dev channel ---------------------------------------------------
        local dc_script dc_cmd
        dc_script="$(jq -r --arg h "$h" '.hosts[$h].devChannel.script // empty' "$hosts_json")"
        dc_cmd="$(jq -r --arg h "$h" '.hosts[$h].devChannel.command // empty' "$hosts_json")"
        if [ -n "$dc_script" ] && { [ "$dc_script" = "Makefile" ] && is_file "Makefile" || is_file "$dc_script"; } && [ -n "$dc_cmd" ]; then
            pass "$h.devChannel" "$dc_script is present"
        else
            fail "$h.devChannel" "dev-channel script '$dc_script' is missing or has no command"
        fi

        # -- verify command ------------------------------------------------
        local v_script v_cmd v_exit
        v_script="$(jq -r --arg h "$h" '.hosts[$h].verify.script // empty' "$hosts_json")"
        v_cmd="$(jq -r --arg h "$h" '.hosts[$h].verify.cmd // empty' "$hosts_json")"
        v_exit="$(jq -r --arg h "$h" '.hosts[$h].verify.exit // empty' "$hosts_json")"
        if [ -n "$v_cmd" ] && [ -n "$v_exit" ] && printf '%s' "$v_exit" | grep -q '0=' && is_file "$v_script"; then
            pass "$h.verify" "$v_script exists; exit semantics declared"
        else
            fail "$h.verify" "verify cmd/exit/script incomplete (script '$v_script')"
        fi

        # -- docs ----------------------------------------------------------
        local missing_docs="" d
        while IFS= read -r d; do
            [ -z "$d" ] && continue
            is_file "$d" || missing_docs="$missing_docs $d"
        done <<EOF
$(jq -r --arg h "$h" '.hosts[$h].docs[]?' "$hosts_json")
EOF
        if [ -z "$missing_docs" ]; then
            pass "$h.docs" "all declared docs exist"
        else
            fail "$h.docs" "missing docs:$missing_docs"
        fi
    done

    # -- no cross-host skill drift ----------------------------------------
    local distinct_sets
    distinct_sets="$(printf '%s\n' $skill_sets | sed 's/^[^:]*://' | sort -u | wc -l | tr -d ' ')"
    if [ "$distinct_sets" -eq 1 ]; then
        pass "skills.setConsistent" "every skill-delivering host ships the same set"
    else
        fail "skills.setConsistent" "skill-delivering hosts disagree: $skill_sets"
    fi

    # -- version surfaces ---------------------------------------------------
    local release_version
    if ! is_file "internal/version/release.json" || ! json_ok "$ROOT/internal/version/release.json"; then
        not_evaluated "versions.releaseJson" "cannot read or parse internal/version/release.json"
        release_version=""
    else
        release_version="$(jq -r '.version // empty' "$ROOT/internal/version/release.json" 2>/dev/null)"
        if [ -n "$release_version" ]; then
            pass "versions.releaseJson" "release version $release_version"
        else
            not_evaluated "versions.releaseJson" "release.json has no version field"
        fi
    fi

    if [ -n "$release_version" ]; then
        local dev_version
        dev_version="${release_version}-dev"
        check_surface() {
            local name="$1" path="$2" expr="$3" want="$4"
            local got
            if ! is_file "$path" || ! json_ok "$ROOT/$path"; then
                fail "$name" "cannot read or parse $path"
                return
            fi
            got="$(jq -r "${expr} // empty" "$ROOT/$path" 2>/dev/null)"
            if [ "$got" = "$want" ]; then
                pass "$name" "$path = $want"
            else
                fail "$name" "$path has '$got', want '$want'"
            fi
        }
        check_surface "versions.claudeReleaseMarketplace" ".claude-plugin/marketplace.json" ".plugins[0].version" "$release_version"
        check_surface "versions.codexPlugin" "plugin-src/.codex-plugin/plugin.json" ".version" "$release_version"
        check_surface "versions.agyPlugin" "plugin-src/.antigravity-plugin/plugin.json" ".version" "$release_version"
        if is_file "plugin-src/.codebuddy-plugin/plugin.json"; then
            check_surface "versions.codebuddyPlugin" "plugin-src/.codebuddy-plugin/plugin.json" ".version" "$release_version"
        else
            pass "versions.codebuddyPlugin" "no CodeBuddy plugin manifest ships (MCP-only registration)"
        fi
        check_surface "versions.claudeDevPlugin" "plugin-src/.claude-plugin/plugin.json" ".version" "$dev_version"
        check_surface "versions.claudeDevMarketplace" "plugin-src/.claude-plugin/marketplace.json" ".plugins[0].version" "$dev_version"
    fi

    # -- delivery manifest: declared artifacts -------------------------------
    local manifest_path="$ROOT/delivery-manifest.json"
    local manifest_ok=0
    if ! is_file "delivery-manifest.json" || ! json_ok "$manifest_path"; then
        not_evaluated "delivery.manifest" "cannot read or parse delivery-manifest.json"
    else
        manifest_ok=1
        pass "delivery.manifest" "delivery-manifest.json parses"
    fi

    if [ "$manifest_ok" -eq 1 ]; then
        # host coverage / registration parity with hosts.json
        local dm_hosts dm_order
        dm_hosts="$(jq -r '.hosts | keys[]?' "$manifest_path" 2>/dev/null | sort)"
        dm_order="$(jq -r '.hostOrder[]?' "$manifest_path" 2>/dev/null)"
        if [ "$dm_hosts" = "$expected_keys" ] && [ "$dm_order" = "$expected_order" ]; then
            local reg_mismatch="" reg_expected reg_got
            for h in $CANONICAL_HOSTS; do
                reg_expected="$(jq -r --arg h "$h" '.hosts[$h].config.path // empty' "$hosts_json")"
                reg_got="$(jq -r --arg h "$h" '.hosts[$h].registration // empty' "$manifest_path")"
                [ "$reg_expected" = "$reg_got" ] || reg_mismatch="$reg_mismatch $h(manifest=$reg_got hosts.json=$reg_expected)"
            done
            if [ -z "$reg_mismatch" ]; then
                pass "delivery.hosts" "four hosts and their registration files match hosts.json"
            else
                fail "delivery.hosts" "registration drift:$reg_mismatch"
            fi
        else
            fail "delivery.hosts" "manifest hostOrder/hosts do not match the canonical four-host set"
        fi

        # artifact family sanity: unique ids/patterns, platformSet references resolve
        local bad_families
        bad_families="$(jq -r '
            (.platformSets // {}) as $ps
            | (.artifacts // []) as $a
            | [
                (if ($a | length) == 0 then "artifacts[] is empty" else empty end),
                (if (($a | map(.id) | length)) != (($a | map(.id) | unique | length)) then "duplicate artifact id" else empty end),
                (if (($a | map(.pattern) | length)) != (($a | map(.pattern) | unique | length)) then "duplicate artifact pattern" else empty end),
                ($a[]
                 | select((.id | type) != "string" or (.kind | type) != "string" or (.pattern | type) != "string")
                 | "artifact entry with missing id/kind/pattern"),
                ($a[]
                 | select((.pattern | test("\\$\\{PLATFORM\\}")) and (((.platformSet // "") as $s | $ps | has($s)) | not))
                 | "artifact \(.id) uses an undeclared platformSet")
              ] | .[]
        ' "$manifest_path" 2>/dev/null)"
        if [ -z "$bad_families" ]; then
            pass "delivery.families" "$(jq -r '.artifacts | length' "$manifest_path") artifact families declared"
        else
            fail "delivery.families" "$(printf '%s' "$bad_families" | tr '\n' ';')"
        fi

        # workflow parity: exactly the declared templates, missing AND extra
        local workflow
        workflow="$(jq -r '.releaseWorkflow // empty' "$manifest_path")"
        if [ -z "$workflow" ] || ! is_file "$workflow"; then
            fail "delivery.workflow" "release workflow '$workflow' is missing"
        else
            local expected_templates observed_templates missing_templates extra_templates
            expected_templates="$(jq -r '.artifacts[].pattern' "$manifest_path" | sed -e 's/\${platform}/${PLATFORM}/g' | sort -u)"
            observed_templates="$(workflow_artifact_templates "$ROOT/$workflow")"
            missing_templates="$(comm -23 <(printf '%s\n' "$expected_templates") <(printf '%s\n' "$observed_templates") | sed '/^$/d' | tr '\n' ' ')"
            extra_templates="$(comm -13 <(printf '%s\n' "$expected_templates") <(printf '%s\n' "$observed_templates") | sed '/^$/d' | tr '\n' ' ')"
            if [ -z "$missing_templates" ] && [ -z "$extra_templates" ]; then
                pass "delivery.workflow" "$workflow produces exactly the declared artifact families"
            elif [ -n "$missing_templates" ] && [ -n "$extra_templates" ]; then
                fail "delivery.workflow" "missing from pipeline: $missing_templates | undeclared in pipeline: $extra_templates"
            elif [ -n "$missing_templates" ]; then
                fail "delivery.workflow" "declared but not produced: $missing_templates"
            else
                fail "delivery.workflow" "produced but not declared (extra): $extra_templates"
            fi

            local expected_platforms observed_platforms
            expected_platforms="$(jq -r '.platformSets // {} | to_entries[] | .value[]?' "$manifest_path" | sort -u)"
            observed_platforms="$(grep -oE '(linux|darwin|windows)-(amd64|arm64)' "$ROOT/$workflow" 2>/dev/null | sort -u)"
            if [ "$expected_platforms" = "$observed_platforms" ]; then
                pass "delivery.platforms" "platform set matches the release workflow"
            else
                fail "delivery.platforms" "manifest='$(printf '%s ' $expected_platforms)' workflow='$(printf '%s ' $observed_platforms)'"
            fi
        fi
    fi

    # -- optional: a staged package directory --------------------------------
    if [ -n "$DELIVERY_DIR" ]; then
        if [ "$manifest_ok" -ne 1 ] || [ -z "$release_version" ]; then
            not_evaluated "delivery.staged" "cannot expand the manifest without delivery-manifest.json and release.json"
        elif [ ! -d "$DELIVERY_DIR" ]; then
            not_evaluated "delivery.staged" "staged directory does not exist: $DELIVERY_DIR"
        else
            local expected_staged actual_staged missing_staged extra_staged
            expected_staged="$(expected_staged_names "$manifest_path" "$release_version")"
            actual_staged="$(find "$DELIVERY_DIR" -maxdepth 1 -type f -printf '%f\n' 2>/dev/null | sort -u)"
            missing_staged="$(comm -23 <(printf '%s\n' "$expected_staged") <(printf '%s\n' "$actual_staged") | sed '/^$/d' | tr '\n' ' ')"
            extra_staged="$(comm -13 <(printf '%s\n' "$expected_staged") <(printf '%s\n' "$actual_staged") | sed '/^$/d' | tr '\n' ' ')"
            if [ -z "$missing_staged" ] && [ -z "$extra_staged" ]; then
                pass "delivery.staged" "$DELIVERY_DIR matches $(printf '%s\n' "$expected_staged" | wc -l | tr -d ' ') declared artifacts"
            else
                fail "delivery.staged" "missing: ${missing_staged:-none} | extra: ${extra_staged:-none}"
            fi
        fi
    fi
}

# ---------------------------------------------------------------------------
# report
# ---------------------------------------------------------------------------

emit_report() {
    local n_fail n_na verdict code
    n_fail="$(awk -F'\t' '$2 == "failed" {c++} END {print c+0}' "$CHECKS_FILE")"
    n_na="$(awk -F'\t' '$2 == "not-evaluated" {c++} END {print c+0}' "$CHECKS_FILE")"
    if [ "$n_fail" -gt 0 ]; then
        verdict="incompatible"; code=1
    elif [ "$n_na" -gt 0 ]; then
        verdict="not-evaluated"; code=3
    else
        verdict="compatible"; code=0
    fi

    if [ "$AS_JSON" -eq 1 ]; then
        local checks_json
        checks_json="$(jq -R -s '
            split("\n")
            | map(select(length > 0) | split("\t") | {name: .[0], state: .[1], detail: (.[2:] | join("\t"))})
        ' "$CHECKS_FILE")"
        jq -n --arg root "$ROOT" --arg verdict "$verdict" --argjson exitCode "$code" \
            --argjson checks "$checks_json" \
            '{root: $root, checks: $checks, verdict: $verdict, exit: $exitCode}'
    else
        echo "host-parity-check - READ-ONLY repo-state parity for meta-cc's four hosts"
        echo "root: $ROOT"
        echo ""
        while IFS=$'\t' read -r name state detail; do
            case "$state" in
                passed) tag="PASS" ;;
                failed) tag="FAIL" ;;
                *) tag="N/A " ;;
            esac
            printf '  [%s] %-36s %s\n' "$tag" "$name" "$detail"
        done < "$CHECKS_FILE"
        echo ""
        echo "Per-host:"
        local h state host_fail host_na
        for h in $CANONICAL_HOSTS; do
            host_fail="$(awk -F'\t' -v p="$h." '$1 ~ ("^" p) && $2 == "failed" {c++} END {print c+0}' "$CHECKS_FILE")"
            host_na="$(awk -F'\t' -v p="$h." '$1 ~ ("^" p) && $2 == "not-evaluated" {c++} END {print c+0}' "$CHECKS_FILE")"
            if [ "$host_fail" -gt 0 ]; then state="FAIL"
            elif [ "$host_na" -gt 0 ]; then state="N/A "
            else state="PASS"; fi
            printf '  %-10s %s\n' "$h" "$state"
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

copy_into() {
    local dest="$1" rel="$2"
    [ -e "$DEFAULT_ROOT/$rel" ] || return 0
    mkdir -p "$dest/$(dirname "$rel")"
    cp -R "$DEFAULT_ROOT/$rel" "$dest/$rel"
}

build_fixture_root() {
    local dest="$1" rel
    local paths
    paths="$(jq -r '
        .hosts as $hosts
        | [
            ($hosts[] | .config.path),
            ($hosts[] | .userInstall.script),
            ($hosts[] | .devChannel.script),
            ($hosts[] | .verify.script),
            ($hosts[] | .skills.source),
            ($hosts[] | .skills.manifest),
            ($hosts[] | .docs[]?)
          ]
        | map(select(. != null and . != "" and . != "Makefile" and ((startswith("$")) | not)))
        | unique[]
    ' "$DEFAULT_ROOT/plugin-src/hosts.json")"
    while IFS= read -r rel; do
        [ -z "$rel" ] && continue
        copy_into "$dest" "$rel"
    done <<EOF
$paths
EOF
    for rel in \
        plugin-src/hosts.json \
        delivery-manifest.json \
        .github/workflows/release.yml \
        internal/version/release.json \
        .claude-plugin/marketplace.json \
        plugin-src/.claude-plugin/plugin.json \
        plugin-src/.claude-plugin/marketplace.json \
        plugin-src/.codex-plugin/plugin.json \
        plugin-src/.antigravity-plugin/plugin.json \
        plugin-src/scripts/launch-mcp.js \
        Makefile; do
        copy_into "$dest" "$rel"
    done
    mkdir -p "$dest/cmd/mcp-server"
}

run_self_test() {
    local tmp failures=0
    tmp="$(mktemp -d "${TMPDIR:-/tmp}/meta-cc-host-parity-selftest.XXXXXX")"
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
            sed 's/^/    /' "$tmp/case.log" | tail -20
            failures=$((failures + 1))
        fi
    }

    local base="$tmp/base"
    build_fixture_root "$base"

    run_case "clean repo state" 0 bash "$0" --root "$base"

    local arm

    arm="$tmp/missing-skill"
    cp -R "$base" "$arm"
    rm -rf "$arm/plugin-src/skills/prompt-find"
    run_case "missing skill" 1 bash "$0" --root "$arm"

    arm="$tmp/version-drift"
    cp -R "$base" "$arm"
    jq '.version = "9.9.9"' "$arm/plugin-src/.codex-plugin/plugin.json" > "$arm/tmp.json" && mv "$arm/tmp.json" "$arm/plugin-src/.codex-plugin/plugin.json"
    run_case "version surface drift" 1 bash "$0" --root "$arm"

    arm="$tmp/unreadable-hosts"
    cp -R "$base" "$arm"
    printf '{ not json\n' > "$arm/plugin-src/hosts.json"
    run_case "unreadable hosts.json is not-evaluated" 3 bash "$0" --root "$arm"

    arm="$tmp/manifest-declares-more"
    cp -R "$base" "$arm"
    jq '.artifacts += [{"id":"bogus","kind":"archive","pattern":"meta-cc-bogus-${VERSION}.tar.gz"}]' \
        "$arm/delivery-manifest.json" > "$arm/tmp.json" && mv "$arm/tmp.json" "$arm/delivery-manifest.json"
    run_case "manifest declares an artifact the pipeline does not produce" 1 bash "$0" --root "$arm"

    arm="$tmp/manifest-declares-less"
    cp -R "$base" "$arm"
    jq '.artifacts = [.artifacts[] | select(.id != "checksums")]' \
        "$arm/delivery-manifest.json" > "$arm/tmp.json" && mv "$arm/tmp.json" "$arm/delivery-manifest.json"
    run_case "pipeline produces an undeclared artifact (extra)" 1 bash "$0" --root "$arm"

    # staged-directory arms: exact set passes, missing/extra both fail
    local version staged
    version="$(jq -r '.version' "$base/internal/version/release.json")"
    staged="$tmp/staged"
    mkdir -p "$staged"
    expected_staged_names "$base/delivery-manifest.json" "$version" | while IFS= read -r name; do
        : > "$staged/$name"
    done
    run_case "staged directory matches the manifest" 0 bash "$0" --root "$base" --delivery-dir "$staged"

    arm="$tmp/staged-missing"
    cp -R "$staged" "$arm"
    rm -f "$arm/checksums.txt"
    run_case "staged directory missing an artifact" 1 bash "$0" --root "$base" --delivery-dir "$arm"

    arm="$tmp/staged-extra"
    cp -R "$staged" "$arm"
    : > "$arm/undeclared-artifact.zip"
    run_case "staged directory has an extra artifact" 1 bash "$0" --root "$base" --delivery-dir "$arm"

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

if [ "$PRINT_STAGED" -eq 1 ]; then
    if ! is_file "delivery-manifest.json" || ! is_file "internal/version/release.json"; then
        echo "host-parity-check: cannot print expected staged names: manifest or release.json missing" >&2
        exit 3
    fi
    expected_staged_names "$ROOT/delivery-manifest.json" "$(jq -r '.version' "$ROOT/internal/version/release.json")"
    exit 0
fi

run_check
emit_report
exit $?
