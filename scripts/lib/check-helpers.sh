#!/bin/bash
# check-helpers.sh - shared pass/fail/warn/info reporting helpers.
#
# Sourced, never executed:
#
#   CHECK_FORMAT=validation
#   CHECK_FAIL_MODE=array
#   . "$(dirname "${BASH_SOURCE[0]}")/../lib/check-helpers.sh"
#
# Every caller sets the knobs it needs *before* sourcing; the defaults keep the
# most common shape (plain `✓`/`✗`, fail exits 1). This replaces the 34
# per-script copies collected by the architecture-analysis routine, where the
# same helper names meant different things in different files (fail() exiting
# in one test suite, incrementing a counter in another, appending to an array
# in a third).
#
# Knobs
# ----
# CHECK_FORMAT   Output shape:
#                  plain        `✓ msg` / `✗ msg` (default)
#                  e2e          `  PASS - msg` / `FAILED: msg` on stderr
#                  validation   `  ✓ msg` / `  ✗ msg — detail`, cyan info
#                  installer    green info / yellow warn / red ERROR
#                  loud         emoji diagnostics on stderr
#                  plain-error  fail prints `ERROR: msg` on stderr
#
# CHECK_FAIL_MODE  Side effect of fail():
#                  exit   exit 1 (default)
#                  count  increment CHECK_FAIL_VAR
#                  array  append the message to CHECK_FAIL_ARRAY and bump
#                         CHECK_TOTAL_VAR (when set)
#
# CHECK_PASS_MODE  Side effect of pass():
#                  none   nothing (default)
#                  count  increment CHECK_PASS_VAR and CHECK_TOTAL_VAR
#
# CHECK_PASS_VAR / CHECK_FAIL_VAR / CHECK_TOTAL_VAR / CHECK_FAIL_ARRAY
#                Counter/array variable names; counters are created on first
#                use, so callers need not initialise them. CHECK_TOTAL_VAR is
#                empty by default (no total tracking).
#
# Colours are only defined when the caller has not already set them, so a
# script can keep its own palette (or disable colour) by exporting RED='' etc.
# Everything here is POSIX-shell-friendly bash-3.2 syntax (macOS CI runs it).

CHECK_FORMAT="${CHECK_FORMAT:-plain}"
CHECK_FAIL_MODE="${CHECK_FAIL_MODE:-exit}"
CHECK_PASS_MODE="${CHECK_PASS_MODE:-none}"
CHECK_PASS_VAR="${CHECK_PASS_VAR:-PASSED}"
CHECK_FAIL_VAR="${CHECK_FAIL_VAR:-FAILED_COUNT}"
CHECK_FAIL_ARRAY="${CHECK_FAIL_ARRAY:-FAILED}"
CHECK_TOTAL_VAR="${CHECK_TOTAL_VAR:-}"

[ -n "${RED+x}" ]    || RED='\033[0;31m'
[ -n "${GREEN+x}" ]  || GREEN='\033[0;32m'
[ -n "${YELLOW+x}" ] || YELLOW='\033[1;33m'
[ -n "${CYAN+x}" ]   || CYAN='\033[0;36m'
[ -n "${BLUE+x}" ]   || BLUE='\033[0;34m'
[ -n "${NC+x}" ]     || NC='\033[0m'

# _check_bump <var> - increment an integer counter, creating it if unset.
_check_bump() {
    local _var="$1"
    eval "${_var}=\$(( \${${_var}:-0} + 1 ))"
}

# _check_append <array> <value> - append one element, creating the array if
# unset. The value is expanded quoted at eval time, so messages containing
# spaces, globs or quote characters are preserved verbatim.
_check_append() {
    local _arr="$1" _val="$2"
    eval "${_arr}+=( \"\$_val\" )"
}

pass() {
    local _msg="$1"
    case "$CHECK_FORMAT" in
        e2e)        echo -e "  ${GREEN}PASS${NC} - $_msg" ;;
        validation) echo -e "  ${GREEN}✓${NC} $_msg" ;;
        loud)       echo -e "${GREEN}✅ ${_msg}${NC}" >&2 ;;
        *)          echo -e "${GREEN}✓${NC} $_msg" ;;
    esac
    if [ "$CHECK_PASS_MODE" = "count" ]; then
        _check_bump "$CHECK_PASS_VAR"
        if [ -n "$CHECK_TOTAL_VAR" ]; then
            _check_bump "$CHECK_TOTAL_VAR"
        fi
    fi
    return 0
}

fail() {
    local _msg="$1" _detail="${2:-}"
    case "$CHECK_FORMAT" in
        e2e)         echo -e "${RED}FAILED:${NC} $_msg" >&2 ;;
        validation)  echo -e "  ${RED}✗${NC} $_msg${_detail:+ — $_detail}" ;;
        loud)        echo -e "${RED}❌ Error: $_msg${NC}" >&2 ;;
        plain-error) printf 'ERROR: %s\n' "$*" >&2 ;;
        *)           echo -e "${RED}✗${NC} $_msg" ;;
    esac
    case "$CHECK_FAIL_MODE" in
        exit)  exit 1 ;;
        count) _check_bump "$CHECK_FAIL_VAR" ;;
        array)
            _check_append "$CHECK_FAIL_ARRAY" "$_msg"
            if [ -n "$CHECK_TOTAL_VAR" ]; then
                _check_bump "$CHECK_TOTAL_VAR"
            fi
            ;;
    esac
    return 0
}

warn() {
    local _msg="$1"
    case "$CHECK_FORMAT" in
        validation) echo -e "${YELLOW}⚠  ${_msg}${NC}" ;;
        loud)       echo -e "${YELLOW}⚠️  Warning: ${_msg}${NC}" >&2 ;;
        *)          echo -e "${YELLOW}⚠${NC} ${_msg}" ;;
    esac
}

info() {
    local _msg="$1"
    case "$CHECK_FORMAT" in
        validation) echo -e "${CYAN}${_msg}${NC}" ;;
        loud)       echo -e "${BLUE}ℹ️  ${_msg}${NC}" >&2 ;;
        *)          echo -e "${GREEN}✓${NC} ${_msg}" ;;
    esac
}

success() {
    local _msg="$1"
    case "$CHECK_FORMAT" in
        loud) echo -e "${GREEN}✅ ${_msg}${NC}" >&2 ;;
        *)    echo -e "${GREEN}✓${NC} ${_msg}" ;;
    esac
}

error_exit() {
    case "$CHECK_FORMAT" in
        loud)        echo -e "${RED}❌ Error: $1${NC}" >&2 ;;
        plain-error) printf 'ERROR: %s\n' "$*" >&2 ;;
        *)           echo -e "${RED}ERROR: $1${NC}" >&2 ;;
    esac
    exit 1
}
