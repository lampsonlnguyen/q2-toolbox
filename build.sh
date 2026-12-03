#!/bin/sh
set -eu
cd "$(dirname "$0")"
stage=dist/.wallpapers
mkdir -p "$stage"
CGO_ENABLED=0 GOOS=linux GOARCH=mipsle GOMIPS=softfloat go build -trimpath -ldflags="-s -w -buildid=" -o "$stage/q2-wallpapers" .
cp card/q2app "$stage/"
cp "${Q2_CA_FILE:-/etc/ssl/certs/ca-certificates.crt}" "$stage/cacert.pem"
python3 tools/icons.py "$stage"
(cd dist && rm -f wallpapers.zip && zip -qr wallpapers.zip .wallpapers)
