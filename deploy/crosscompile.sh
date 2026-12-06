#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p dist
LDFLAGS="-s -w"

echo "building linux/armv7 (RK3228A)"
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -trimpath -ldflags "$LDFLAGS" -o dist/tvbox-blocker-linux-armv7 ./cmd/tvbox-blocker

echo "building linux/arm64"
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 \
  go build -trimpath -ldflags "$LDFLAGS" -o dist/tvbox-blocker-linux-arm64 ./cmd/tvbox-blocker

echo "building linux/amd64 (tests / other hosts)"
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags "$LDFLAGS" -o dist/tvbox-blocker-linux-amd64 ./cmd/tvbox-blocker

ls -lh dist
