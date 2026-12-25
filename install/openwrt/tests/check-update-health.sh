#!/bin/sh
# Exercise health checks without touching the service, database or firewall.
set -eu
cd "$(dirname "$0")"
txn=$(mktemp -d)
trap 'rm -rf "$txn"' EXIT
run=$txn
sed -n '/^main_core() {/,/^}/p; /^api_address() {/,/^start_app() {/ { /^start_app() {/!p; }' ../v2rayblisc-update |
    sed 's|/etc/v2raya/v2raya.db|$txn/db|; s|/proc/|$txn/|' > "$txn/functions"
. "$txn/functions"
echo data > "$txn/db"
uci() { echo 127.0.0.1:2017; }
sleep() { :; }
jsonfilter() {
    case "$4" in
        @.code) echo SUCCESS ;;
        @.data.coreVersionValid) echo true ;;
        @.data.version) echo "${version:-1.0.0-r1}.test" ;;
        *) return 1 ;;
    esac
}
pidof() {
    case "$1" in
        v2raya) [ -n "$panel_pid" ] && echo "$panel_pid" ;;
        v2raya_core) echo "401 402 403 $core_pid" ;;
        *) return 1 ;;
    esac
}
wget() {
    requests=$((requests+1))
    case "$scenario" in
        slow) [ "$requests" -gt 35 ] || return 1 ;;
        unavailable) return 1 ;;
        missing_panel) panel_pid= ;;
        intermittent) [ "$requests" -ne 3 ] || return 1 ;;
        core_restart) [ "$requests" -ne 3 ] || core_pid=22 ;;
        panel_restart) [ "$requests" -ne 3 ] || panel_pid=12 ;;
        core_loop) core_pid=$requests ;;
    esac
}
probe_proxy() {
    probes=$((probes+1))
    case "$scenario" in
        probe_failure) return 1 ;;
        probe_retry) [ "$probes" -eq 2 ] ;;
        wan_late) [ "$probes" -eq 4 ] ;;
        probe_restart) core_pid=23 ;;
    esac
}
check() {
    scenario=$1 panel_pid=11 core_pid=$2 requests=0 probes=0
    result=failed
    if healthy "${version:-1.0.0-r1}" "$3"; then result=ok; fi
    [ "$result/$requests/$probes" = "$4" ] || {
        echo "$1 ($3): expected $4, got $result/$requests/$probes" >&2
        exit 1
    }
}

# Version, temporary probe and a PID that exited while enumerating.
mkdir "$txn/401" "$txn/402"
printf 'v2raya_core\0version\0' > "$txn/401/cmdline"
printf 'v2raya_core\0run\0--config=/tmp/probe/config.json\0' > "$txn/402/cmdline"
for pid in $(seq 1 90); do
    mkdir "$txn/$pid"
    printf 'v2raya_core\0run\0--config=/etc/v2raya/config.json\0' > "$txn/$pid/cmdline"
done
# Each expected value describes the result, API requests and proxy probes.
check stopped '' success ok/3/0
check stopped '' restored ok/3/0
check unexpected_core 21 restored failed/90/0
touch "$txn/core"
check running 21 success ok/3/0
version=2026.12.25.1-r22 check image 21 success ok/3/0
check missing_panel 21 success failed/30/0
check missing_core '' success failed/30/0
check slow 21 success failed/30/0
check slow 21 restored ok/38/0
check unavailable 21 restored failed/90/0
check intermittent 21 success ok/6/0
check core_restart 21 success ok/5/0
check panel_restart 21 restored ok/5/0
check core_loop 21 restored failed/90/0
touch "$txn/probe"
check probe_retry 21 restored ok/3/2
check probe_failure 21 success failed/3/2
check probe_failure 21 restored failed/3/5
check wan_late 21 restored ok/3/4
check probe_restart 21 restored failed/3/1
echo "Update health checks passed"
