#!/bin/sh
# Run in an isolated Linux mount namespace with loop and SquashFS enabled.
set -eu
cd "$(dirname "$0")"
tmp=$(mktemp -d /tmp/blisc-image.XXXXXX)
image=$tmp/programs.squashfs
dir=$tmp/run/v2rayblisc-image
helper=$tmp/v2rayblisc-image
trap 'if grep -qs " $dir " /proc/mounts; then umount "$dir"; fi; rm -rf "$tmp"' EXIT
mkdir "$tmp/run" "$tmp/bin"
ln -s "$tmp/run" "$tmp/alias"
sed -e "s|^image=.*|image=$image|" -e "s|/var/run|$tmp/alias|g" \
    -e "s|/etc/v2rayblisc-update/transaction|$tmp|" ../v2rayblisc-image > "$helper"
chmod 755 "$helper"
ln -s "$helper" "$tmp/v2raya"
ln -s "$helper" "$tmp/v2raya_core"
sed "s|/usr/libexec/v2rayblisc-image|$helper|g" ../v2raya.init > "$tmp/init"
. "$tmp/init"

build_image() {
    printf '%s\n' '#!/bin/sh' 'exec "${0%/*}/v2raya_core" "$@"' > "$tmp/bin/v2raya"
    printf '%s\n' '#!/bin/sh' "echo $1 \"\$#\" \"\$1\"" > "$tmp/bin/v2raya_core"
    chmod 755 "$tmp/bin/"*
    "${MKSQUASHFS:-mksquashfs}" "$tmp/bin" "$image.new" -noappend -comp xz -b 256k -processors 2 >/dev/null
    mv "$image.new" "$image"
}

build_image old
service_stopped
[ "$("$tmp/v2raya" 'test arg')" = 'old 1 test arg' ]
[ "$("$tmp/v2raya_core" version)" = 'old 1 version' ]
service_stopped
if grep -qs " $dir " /proc/mounts; then exit 1; fi
seq 1 32 | xargs -P 8 -n 1 "$tmp/v2raya" --version > "$tmp/calls"
[ "$(grep -c '^old 2 --version$' "$tmp/calls")" = 32 ]
[ "$(grep -c " $dir squashfs ro," /proc/mounts)" = 1 ]

build_image new
touch "$tmp/pending"
if "$tmp/v2raya" --version; then exit 1; fi
"$helper" unmount
if "$tmp/v2raya_core" version; then exit 1; fi
if grep -qs " $dir " /proc/mounts; then exit 1; fi
mkdir "$tmp/run/v2rayblisc-update"
touch "$tmp/run/v2rayblisc-update/start"
[ "$("$tmp/v2raya" --version)" = 'new 1 --version' ]
rm -f "$tmp/pending" "$tmp/run/v2rayblisc-update/start"
service_stopped
echo broken > "$image"
if "$tmp/v2raya" --version 2>/dev/null; then exit 1; fi
service_stopped
build_image old
[ "$("$tmp/v2raya" --version)" = 'old 1 --version' ]
echo "CLI, concurrent mount, upgrade, bad image and rollback passed"
