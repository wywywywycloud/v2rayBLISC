#!/bin/sh
set -eu
cd "$(dirname "$0")"
tmpdir=$(mktemp -d)
trap 'rm -rf "$tmpdir"' EXIT
sed -n '/^packages() {/,/^}/p' ../v2rayblisc-update > "$tmpdir/packages"
. "$tmpdir/packages"
fail() { echo "$1"; exit 1; }
sleep() { echo "$1" >> "$tmpdir/delays"; }
pm=opkg
hash=$(printf good | sha256sum | cut -d' ' -f1)
echo "v2rayblisc v arch 4 4 $hash" > "$tmpdir/meta"
wget() {
    echo x >> "$tmpdir/calls"
    case "$fault" in
        transient|bad_retry) [ "$(wc -l < "$tmpdir/calls")" -gt 1 ] || { echo partial > "$5"; return 1; } ;;
        persistent) return 1 ;;
        short) printf abc > "$5"; return 0 ;;
    esac
    case "$fault" in
        corrupt|bad_retry) printf 'bad!' > "$5"; return 0 ;;
    esac
    printf good > "$5"
}
fault=transient
packages "$tmpdir" feed
[ "$(wc -l < "$tmpdir/calls")" -eq 2 ]
[ "$(cat "$tmpdir/delays")" = 1 ]
check_failure() {
    fault=$1
    : > "$tmpdir/delays"
    : > "$tmpdir/calls"
    if result=$(packages "$tmpdir" feed 2>/dev/null); then exit 1; fi
    [ "$(echo "$result" | tail -n 1)" = "$2" ]
    [ "$(wc -l < "$tmpdir/calls")" -eq "$3" ]
    [ "$(cat "$tmpdir/delays")" = "$4" ]
}
check_failure persistent network 2 1
check_failure bad_retry signature 2 1
check_failure short signature 1 ""
check_failure corrupt signature 1 ""

# Exercise the account snapshot without running the surrounding service controls.
sed -n '/^install_update() {/,/^}/p' ../v2rayblisc-update |
    sed -n '/^    wget /,/^    check_flash 0/ { /check_flash 0/!p; }' > "$tmpdir/snapshot"
txn=$tmpdir run=$tmpdir address=localhost
wget() { [ "$5" = http://localhost/api/account ] && [ "$reply" != timeout ]; }
jsonfilter() {
    case "$3:$4" in
        -e:@.code) if [ "$reply" = error ]; then echo ERROR; else echo SUCCESS; fi ;;
        -t:@.data.hasAnyAccounts) if [ "$reply" = string ]; then echo string; else echo boolean; fi ;;
        -e:@.data.hasAnyAccounts)
            case "$reply" in
                missing) return 1 ;;
                true) echo true ;;
                *) echo false ;;
            esac ;;
        *) return 1 ;;
    esac
}
for reply in timeout missing error string; do
    result=$( . "$tmpdir/snapshot" ) && exit 1
    [ "$result" = deferred ]
done
reply=false
. "$tmpdir/snapshot"
[ ! -e "$txn/accounts" ]
reply=true
. "$tmpdir/snapshot"
[ -f "$txn/accounts" ]
# A bridge can upgrade across channels, but must fetch its own rollback pair.
sed -n '/^select_feed() {/,/^}/p' ../v2rayblisc-update |
    sed 's|/usr/lib/v2rayblisc|$tmpdir|' > "$tmpdir/feed"
. "$tmpdir/feed"
mount() { [ "$supported" = yes ]; }
umount() { :; }
check_feed() {
    url=base
    select_feed
    [ "$url $archive_url" = "$1 $2/archive" ]
}
check_feed base base
touch "$tmpdir/probe.squashfs"
supported=no
check_feed base base
supported=yes
check_feed base base 2>/dev/null
echo data > "$run/probe/LICENSE"
check_feed base/squashfs base
touch "$tmpdir/programs.squashfs"
check_feed base/squashfs base/squashfs

# Test the metadata gate after signature verification, including both archives.
sed -n '/^    awk -v arch="\$arch" -v base=/,/^    .*"\$dir\/meta" || fail incompatible/p' ../v2rayblisc-update > "$tmpdir/validate"
test -s "$tmpdir/validate"
dir=$tmpdir arch=aarch64_generic
hash=$(printf good | sha256sum | cut -d' ' -f1)
for base in base base/archive/v base/squashfs base/squashfs/archive/v; do
    for version in 2026.12.25-r1 2026.12.25.1-r2 2026.12.25.2-r2; do
        printf 'v2rayblisc %s %s 1 1 %s\nluci-app-v2rayblisc %s all 1 1 %s\n' \
            "$version" "$arch" "$hash" "$version" "$hash" > "$dir/meta"
        case "$base:$version" in
            */squashfs*:2026.12.25.1-r2) expected=accepted ;;
            */squashfs*:*) expected=incompatible ;;
            *:2026.12.25-r1) expected=accepted ;;
            *) expected=incompatible ;;
        esac
        result=$( . "$tmpdir/validate" ) && result=accepted
        [ "$result" = "$expected" ] || exit 1
    done
done
echo "Update preflight checks passed"
