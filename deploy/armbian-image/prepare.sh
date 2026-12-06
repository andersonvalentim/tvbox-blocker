#!/bin/sh
# Copia userpatches + binário ARMv7 para um clone de armbian/build.
#   ARMBIAN_BUILD=/caminho/armbian-build sh deploy/armbian-image/prepare.sh
set -eu
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
HERE="$ROOT/deploy/armbian-image"
BUILD="${ARMBIAN_BUILD:-$HOME/armbian-build}"

if [ ! -f "$BUILD/compile.sh" ]; then
  echo "Clone o framework Armbian e aponta ARMBIAN_BUILD:" >&2
  echo "  git clone --depth=1 https://github.com/armbian/build \"\$HOME/armbian-build\"" >&2
  echo "  ARMBIAN_BUILD=\$HOME/armbian-build $0" >&2
  exit 1
fi

BIN="$ROOT/dist/tvbox-blocker-linux-armv7"
if [ ! -x "$BIN" ]; then
  echo "a gerar binário ARMv7…"
  sh "$ROOT/deploy/crosscompile.sh"
fi
if [ ! -x "$BIN" ]; then
  echo "falhou dist/tvbox-blocker-linux-armv7" >&2
  exit 1
fi

mkdir -p "$BUILD/userpatches/overlay"
install -m 0644 "$HERE/config-tvbox-blocker.conf" "$BUILD/userpatches/config-tvbox-blocker.conf"
install -m 0755 "$HERE/customize-image.sh" "$BUILD/userpatches/customize-image.sh"
install -m 0755 "$BIN" "$BUILD/userpatches/overlay/tvbox-blocker"
install -m 0644 "$ROOT/configs/config.example.yaml" "$BUILD/userpatches/overlay/config.yaml"
install -m 0644 "$ROOT/deploy/armbian/tvbox-blocker.service" "$BUILD/userpatches/overlay/tvbox-blocker.service"
install -m 0644 "$ROOT/deploy/armbian/sysctl.d/99-tvbox-blocker.conf" "$BUILD/userpatches/overlay/99-tvbox-blocker.conf"
install -m 0644 "$HERE/overlay/10-ethernet.network" "$BUILD/userpatches/overlay/10-ethernet.network"
install -m 0644 "$HERE/overlay/journald-volatile.conf" "$BUILD/userpatches/overlay/journald-volatile.conf"
install -m 0755 "$HERE/overlay/99-tvbox-blocker" "$BUILD/userpatches/overlay/99-tvbox-blocker"

echo "Pronto em $BUILD/userpatches"
echo "Edita o IP em $BUILD/userpatches/overlay/10-ethernet.network"
echo "Depois:"
echo "  cd \"$BUILD\" && ./compile.sh tvbox-blocker"
