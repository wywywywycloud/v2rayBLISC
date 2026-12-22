#!/bin/sh
set -eu
cd "$(dirname "$0")"
tmpdir=$(mktemp -d)
trap 'rm -rf "$tmpdir"' EXIT
sed -n '/^packages() {/,/^}/p' ../v2rayblisc-update > "$tmpdir/packages"
. "$tmpdir/packages"
fail() { echo "$1"; exit 1; }
sleep() { :; }
pm=opkg
hash=$(printf good | sha256sum | cut -d' ' -f1)
echo "v2rayblisc v arch 4 4 $hash" > "$tmpdir/meta"
wget() {
    echo x >> "$tmpdir/calls"
    case "$fault" in
        transient) [ "$(wc -l < "$tmpdir/calls")" -gt 1 ] || { echo partial > "$5"; return 1; } ;;
        persistent) return 1 ;;
        corrupt) printf 'bad!' > "$5"; return 0 ;;
    esac
    printf good > "$5"
}
fault=transient
packages "$tmpdir" feed
[ "$(wc -l < "$tmpdir/calls")" -eq 2 ]
for fault in persistent corrupt; do
    : > "$tmpdir/calls"
    if packages_result=$(packages "$tmpdir" feed 2>/dev/null); then exit 1; fi
    result=$(echo "$packages_result" | tail -n 1)
    case "$fault" in
        persistent) [ "$result" = network ] && [ "$(wc -l < "$tmpdir/calls")" -eq 2 ] || exit 1 ;;
        corrupt) [ "$result" = signature ] && [ "$(wc -l < "$tmpdir/calls")" -eq 1 ] || exit 1 ;;
    esac
done

# Exercise the account snapshot without running the surrounding service controls.
sed -n '/^install_update() {/,/^}/p' ../v2rayblisc-update |
    sed -n '/^    wget /,/^    check_flash 0/ { /check_flash 0/!p; }' > "$tmpdir/snapshot"
txn=$tmpdir run=$tmpdir address=localhost
wget() { [ "$5" = http://localhost/api/account ] && [ "$reply" != timeout ]; }
jsonfilter() { [ "$4" = '@.data.hasAnyAccounts' ] && echo "$reply"; }
for reply in timeout missing; do
    result=$( . "$tmpdir/snapshot" ) && exit 1
    [ "$result" = deferred ]
done
reply=false
. "$tmpdir/snapshot"
[ ! -e "$txn/accounts" ]
reply=true
. "$tmpdir/snapshot"
[ -f "$txn/accounts" ]
echo "Update preflight checks passed"
