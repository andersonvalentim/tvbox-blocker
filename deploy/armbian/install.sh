#!/bin/sh
set -eu
# Rode no box, como root, a partir do tarball extraído.
cd "$(dirname "$0")/../.."
PREFIX="${PREFIX:-/usr/local}"
BIN="${PREFIX}/bin/tvbox-blocker"
CONFDIR=/etc/tvbox-blocker
DATADIR=/var/lib/tvbox-blocker

arch=$(uname -m)
case "$arch" in
  armv7l|armv6l) src=dist/tvbox-blocker-linux-armv7 ;;
  aarch64)       src=dist/tvbox-blocker-linux-arm64 ;;
  x86_64)        src=dist/tvbox-blocker-linux-amd64 ;;
  *) echo "unsupported arch: $arch" >&2; exit 1 ;;
esac

if [ ! -f "$src" ]; then
  echo "missing $src — run deploy/crosscompile.sh on the build machine first" >&2
  exit 1
fi

install -d "$CONFDIR" "$DATADIR" /etc/sysctl.d /etc/systemd/system
install -m 0755 "$src" "$BIN"
if [ ! -f "$CONFDIR/config.yaml" ]; then
  install -m 0644 configs/config.example.yaml "$CONFDIR/config.yaml"
fi
touch "$DATADIR/allow.txt" "$DATADIR/block.txt" "$DATADIR/block.cidr"
install -m 0644 deploy/armbian/tvbox-blocker.service /etc/systemd/system/
install -m 0644 deploy/armbian/tvbox-blocker-update.service /etc/systemd/system/
install -m 0644 deploy/armbian/tvbox-blocker-update.timer /etc/systemd/system/
install -m 0644 deploy/armbian/sysctl.d/99-tvbox-blocker.conf /etc/sysctl.d/
sysctl -p /etc/sysctl.d/99-tvbox-blocker.conf >/dev/null || true
systemctl daemon-reload
systemctl enable --now tvbox-blocker.service
systemctl enable --now tvbox-blocker-update.timer
echo "installed. point DHCP DNS at this box, then: dig @127.0.0.1 doubleclick.net"
