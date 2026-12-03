#!/bin/sh
set -eu
cd "$(dirname "$0")"
stage=dist/.wallpapers
mkdir -p "$stage"
CGO_ENABLED=0 GOOS=linux GOARCH=mipsle GOMIPS=softfloat go build -trimpath -ldflags="-s -w -buildid=" -o "$stage/q2-wallpapers" .
python3 tools/q2_elf.py "$stage/q2-wallpapers"
chmod 755 "$stage/q2-wallpapers"
cp card/q2app "$stage/"
cp "${Q2_CA_FILE:-/etc/ssl/certs/ca-certificates.crt}" "$stage/cacert.pem"
python3 tools/icons.py "$stage"
python3 tools/generate_glyphs.py "$stage/ui-glyphs.bin"
# Include attribution for the generated bitmap glyphs (not the original fonts).
cp tools/GUST-FONT-LICENSE.txt "$stage/NOTICE-heros.txt"
cp tools/LIBERATION-LICENSE.txt "$stage/NOTICE-liberation.txt"
cp /usr/share/doc/fonts-noto-core/copyright "$stage/NOTICE-noto-core.txt"
cp /usr/share/doc/fonts-noto-cjk/copyright "$stage/NOTICE-noto-cjk.txt"
(cd dist && rm -f wallpapers.zip && zip -qr wallpapers.zip .wallpapers)
