#!/bin/sh
# Native browser preview for the Q2 Pod 1.9.9 ABI. Q2_SYSROOT is an extracted firmware filesystem.
set -eu
cd "$(dirname "$0")/.."
: "${Q2_SYSROOT:?Set Q2_SYSROOT to the extracted Q2 Pod rootfs}"
: "${MINIZ_SRC:?Use miniz 3.0.2 source}"
: "${Q2_POD_SRC:?Set Q2_POD_SRC to Q2 Pod source for its MIPS executable entry point}"
: "${CURL_INCLUDE:?Use a directory containing curl/curl.h}"
zig=${ZIG:-zig}
build=$(mktemp -d)
trap 'rm -rf "$build"' EXIT
stage="$build/.toolbox"
helper="$build/.toolbox-apply"
mkdir -p "$stage" "$helper" dist "$build/include"
mkdir -p "$build/include/gnu"
# Zig omits the glibc stub declarations for the Q2 NaN ABI. Link against the actual firmware libraries below.
touch "$build/include/gnu/stubs-o32_hard_2008.h"
cp -r "$CURL_INCLUDE/curl" "$build/include/"
printf '#define MINIZ_EXPORT\n' > "$build/include/miniz_export.h"
"$zig" cc -target mipsel-linux-musleabi -mcpu=mips32r2+nan2008 -msoft-float -static -Os -s -ffunction-sections -fdata-sections -Wl,--gc-sections native/browser.c -lm -o "$stage/q2-toolbox"
"$zig" cc -target mipsel-linux-musleabi -mcpu=mips32r2+nan2008 -msoft-float -static -Os -s -ffunction-sections -fdata-sections -Wl,--gc-sections native/apply.c -lm -o "$helper/q2-toolbox-apply"
for src in native/store_worker.c "$MINIZ_SRC/miniz.c" "$MINIZ_SRC/miniz_zip.c" "$MINIZ_SRC/miniz_tinfl.c" "$Q2_POD_SRC/patch/start.c"; do
  obj=$(basename "$src" .c)
  "$zig" cc -target mipsel-linux-gnueabihf.2.28 -mcpu=mips32r2+nan2008+fp64 -Os -ffunction-sections -fdata-sections -fno-stack-protector -DMINIZ_NO_DEFLATE_APIS -DSTBI_WRITE_NO_STDIO -I"$MINIZ_SRC" -I"$build/include" -c "$src" -o "$build/$obj.o"
done
"$zig" ld.lld -m elf32ltsmip -e __start --dynamic-linker /lib/ld-linux-mipsn8.so.1 --image-base=0x400000 --hash-style=sysv -z noexecstack --gc-sections -s --build-id=none --allow-shlib-undefined "$build"/*.o "$Q2_SYSROOT/lib/libc.so.6" "$Q2_SYSROOT/usr/lib/libcurl.so.4" "$Q2_SYSROOT/usr/lib/libcrypto.so.1.1" -o "$stage/store"
readelf -l "$stage/store" | grep -F '[Requesting program interpreter: /lib/ld-linux-mipsn8.so.1]' >/dev/null
for exe in q2-toolbox store; do python3 tools/q2_elf.py --check "$stage/$exe"; done
python3 tools/q2_elf.py --check "$helper/q2-toolbox-apply"
cp catalog-v2.txt "$stage/bundled.txt"
cp "${Q2_CA_FILE:-/etc/ssl/certs/ca-certificates.crt}" "$stage/cacert.pem"
cp NOTICE-customizer.txt "$stage/"
cp "$MINIZ_SRC/LICENSE" "$stage/NOTICE-miniz.txt"
cp "$Q2_POD_SRC/LICENSE" "$stage/COPYING-store.txt"
printf '%s\n' 'name=Toolbox' 'game=1' 'gameview=1' 'row=library' 'wifi=1' > "$stage/q2app"
python3 tools/icons.py "$stage"
cp card/apply-q2app "$helper/q2app"
(cd "$build" && zip -q -r toolbox.zip .toolbox .toolbox-apply)
mv "$build/toolbox.zip" dist/toolbox.zip
