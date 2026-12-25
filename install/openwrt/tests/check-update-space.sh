#!/bin/sh
# Exercise the actual updater gates without stopping a service or writing to /etc.
set -eu
cd "$(dirname "$0")"
tmpdir=$(mktemp -d)
trap 'rm -rf "$tmpdir"' EXIT
sed -n '/^check_flash() {/,/^prepare() {/ { /^prepare() {/!p; }' ../v2rayblisc-update > "$tmpdir/gates"
. "$tmpdir/gates"
old=$tmpdir/old
next=$tmpdir/next
state=$tmpdir
txn=$tmpdir
run=$tmpdir
mkdir "$old" "$next"
printf 'main v arch 25209578 26161393\nui v all 7482 16122\n' > "$old/meta"
printf 'main v arch 25211684 26164398\nui v all 7485 16122\n' > "$next/meta"
du() {
    case "$2" in
        /etc/v2raya) echo "$db_kb" ;;
        /overlay/upper/usr/bin/v2raya) printf '%s\n' "$service" "$core"
            [ "$4" != /overlay/upper/usr/lib/v2rayblisc/programs.squashfs ] || echo "$image_kb" ;;
        *) exit 1 ;;
    esac
}
free_kb() { echo "$free"; }
memory() { echo "$ram"; }
reclaimable() { echo "$anon"; }
fail() { echo "$1"; exit 1; }
status() { :; }
packages() { echo unexpected-download; exit 1; }
reject() {
    result=$("$@") && exit 1
    [ "$result" = space ]
}

db_kb=1076 service=0 core=0 image_kb=0
free=58656 ram=32412 anon=66000
check_flash 24625
kb=$(download_kb)
check_projected "$kb"
# The post-stop gate must use measured memory alone.
reject stage_next example
anon=15000
reject check_projected "$kb"
ram=29552 anon=30920
reject check_projected "$kb"
ram=60000 anon=0
check_projected "$kb"
free=50000
reject check_flash 24625
free=24000
reject check_projected "$kb"

# Cortex-A53, r10 -> r13. Only the stopped executables can be reused.
printf 'main v arch 25210396 26163466\nui v all 7480 16122\n' > "$old/meta"
printf 'main v arch 25220955 26174610\nui v all 7485 16122\n' > "$next/meta"
free=37724 db_kb=4152 service=11712 core=13788
check_flash 24626
[ -s "$txn/reclaim" ]
free=13098
check_flash 0
[ -s "$txn/reclaim" ]
free=37724
core=0
reject check_flash 24626
core=20000
free=32874
reject check_flash 24626

# Run the real package dispatch against disposable files and a recording opkg.
sed -n '/^verify_pair() {/,/^}/p; /^apply_pair() {/,/^}/p' ../v2rayblisc-update |
    sed -e 's|/usr/bin/v2raya|"$tmpdir"/v2raya|g' \
        -e 's|/overlay/upper/usr/lib/v2rayblisc/programs.squashfs|"$tmpdir"/upper|g' \
        -e 's|/usr/lib/v2rayblisc/programs.squashfs|"$tmpdir"/image|g' \
        -e 's|/usr/libexec/v2rayblisc-image|"$tmpdir"/helper|g' > "$tmpdir/apply"
. "$tmpdir/apply"
pm=opkg arch=arch
opkg() { echo "$*" > "$tmpdir/args"; }
sync() { :; }
for dir in "$old" "$next"; do
    (cd "$dir" && echo signed > luci-app.ipk && echo signed > v2rayblisc_v_arch.ipk && sha256sum ./*.*pk > sums)
done
touch "$tmpdir/v2raya" "$tmpdir/v2raya_core"
apply_pair "$next" test
grep -q -- '--noaction --force-space' "$tmpdir/args"
[ -e "$tmpdir/v2raya" ]
[ -e "$tmpdir/v2raya_core" ]
echo damaged > "$old/v2rayblisc_v_arch.ipk"
if (apply_pair "$next" install) > "$tmpdir/log" 2>&1; then exit 1; fi
grep -qx signature "$tmpdir/log"
[ ! -e "$txn/ready" ]
[ -e "$tmpdir/v2raya" ]
[ -e "$tmpdir/v2raya_core" ]
echo signed > "$old/v2rayblisc_v_arch.ipk"
# A valid first digest alone must not qualify a partial rollback archive.
cp "$old/sums" "$tmpdir/both"
head -n 1 "$tmpdir/both" > "$old/sums"
free=30000
if (apply_pair "$next" install) > "$tmpdir/log"; then exit 1; fi
grep -qx signature "$tmpdir/log"
[ ! -e "$txn/ready" ]
[ -e "$tmpdir/v2raya" ]
[ -e "$tmpdir/v2raya_core" ]
cp "$tmpdir/both" "$old/sums"

# Space can disappear while copying the snapshot. Reject before unlinking.
mkdir "$txn/data"
free=4172 core=13788
reject apply_pair "$next" install
[ ! -e "$txn/ready" ]
[ -e "$tmpdir/v2raya" ]
[ -e "$tmpdir/v2raya_core" ]
free=29672
if (apply_pair "$next" install) > "$tmpdir/log"; then exit 1; fi
grep -qx space "$tmpdir/log"
[ -e "$txn/ready" ]
grep -q -- '--noaction' "$tmpdir/args"
[ ! -e "$tmpdir/v2raya" ]
[ ! -e "$tmpdir/v2raya_core" ]
apply_pair "$old" restore
grep -q -- '--force-reinstall' "$tmpdir/args"
if grep -q -- '--force-space' "$tmpdir/args"; then exit 1; fi
free=29673
apply_pair "$next" install
if grep -q -- '--force-space' "$tmpdir/args"; then exit 1; fi
# Exercise the APK dispatch with matching filenames.
for dir in "$old" "$next"; do
    (cd "$dir" && mv luci-app.ipk luci-app.apk && mv v2rayblisc_v_arch.ipk v2rayblisc-v.apk && sha256sum ./*.apk > sums)
done
pm=apk
apk() { echo "$*" > "$tmpdir/args"; }
apply_pair "$next" test
grep -q -- '--simulate' "$tmpdir/args"
apply_pair "$old" restore
grep -q -- '--force-reinstall' "$tmpdir/args"
free=60000
check_flash 0
[ ! -e "$txn/reclaim" ]
touch "$tmpdir/v2raya" "$tmpdir/v2raya_core"
apply_pair "$next" install
[ -e "$tmpdir/v2raya" ]
[ -e "$tmpdir/v2raya_core" ]
# Only a writable image can be reclaimed. Never touch it during a dry run.
free=16800 service=0 core=0 image_kb=0
reject check_flash 0
image_kb=17500
check_flash 0
[ -s "$txn/reclaim" ]
touch "$tmpdir/image" "$tmpdir/upper"
apply_pair "$next" test
[ -e "$tmpdir/image" ]
printf '#!/bin/sh\nexit 1\n' > "$tmpdir/helper"
chmod +x "$tmpdir/helper"
if (apply_pair "$old" restore); then exit 1; fi
[ -e "$tmpdir/image" ]
printf '#!/bin/sh\ntest "$1" = unmount\n' > "$tmpdir/helper"
apply_pair "$old" restore
[ ! -e "$tmpdir/image" ]
rm -f "$tmpdir/upper"
touch "$tmpdir/image"
apply_pair "$old" restore
[ -e "$tmpdir/image" ]
touch "$tmpdir/v2raya" "$tmpdir/v2raya_core"
echo damaged > "$old/v2rayblisc-v.apk"
if (apply_pair "$old" restore); then exit 1; fi
[ -e "$tmpdir/v2raya" ]
[ -e "$tmpdir/v2raya_core" ]
echo "Resource checks passed"
