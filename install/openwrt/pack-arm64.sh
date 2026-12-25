#!/usr/bin/env bash
# Store the two ELF files in a read-only image so their pages stay reclaimable.
set -euo pipefail
root=${1:?package root}
stage=${2:?staging directory}
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$stage/bin" "$root/usr/lib/v2rayblisc"
for binary in v2raya v2raya_core; do
    LC_ALL=C readelf -h "$root/usr/bin/$binary" | grep -q 'Machine:.*AArch64'
    mv "$root/usr/bin/$binary" "$stage/bin/$binary"
    ln -s ../libexec/v2rayblisc-image "$root/usr/bin/$binary"
done
"${MKSQUASHFS:?path to mksquashfs4}" "$stage/bin" "$root/usr/lib/v2rayblisc/programs.squashfs" \
    -noappend -no-progress -all-root -no-xattrs -comp xz -b 256k -Xpreset 9 -Xe -Xlc 0 -Xlp 2 -Xpb 2 -processors 3
install -Dm755 "$here/v2rayblisc-image" "$root/usr/libexec/v2rayblisc-image"
