#!/bin/sh
set -eu
cd "$(dirname "$0")"
stage=dist/.toolbox
mkdir -p "$stage"
CGO_ENABLED=0 GOOS=linux GOARCH=mipsle GOMIPS=softfloat go build -trimpath -ldflags="-s -w -buildid=" -o "$stage/q2-toolbox" .
python3 tools/q2_elf.py "$stage/q2-toolbox"
chmod 755 "$stage/q2-toolbox"
cp card/q2app "$stage/"
cp NOTICE-customizer.txt "$stage/"
cp "${Q2_CA_FILE:-/etc/ssl/certs/ca-certificates.crt}" "$stage/cacert.pem"
python3 tools/icons.py "$stage"
python3 tools/generate_glyphs.py "$stage/ui-glyphs.bin"
# Include attribution for the generated bitmap glyphs (not the original fonts).
cp tools/GUST-FONT-LICENSE.txt "$stage/NOTICE-heros.txt"
cp tools/LIBERATION-LICENSE.txt "$stage/NOTICE-liberation.txt"
cp /usr/share/doc/fonts-noto-core/copyright "$stage/NOTICE-noto-core.txt"
cp /usr/share/doc/fonts-noto-cjk/copyright "$stage/NOTICE-noto-cjk.txt"
(cd dist && rm -f toolbox.zip && zip -qr toolbox.zip .toolbox)

helper=dist/.toolbox-apply
mkdir -p "$helper"
cp card/apply-q2app "$helper/q2app"
zig cc -target mipsel-linux-musleabi -mcpu=mips32r2+nan2008 -msoft-float -static -Os -s \
  native/apply.c -lm -o "$helper/q2-toolbox-apply"
python3 tools/q2_elf.py --check "$helper/q2-toolbox-apply"
chmod 755 "$helper/q2-toolbox-apply"
(cd dist && rm -f toolbox-apply.zip && zip -qr toolbox-apply.zip .toolbox-apply)
