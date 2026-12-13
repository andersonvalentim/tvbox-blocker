#!/bin/sh
# Compila o binário de uma arquitetura e monta o tarball self-contained.
# Usado pelo deploy/release.sh (todas as arquiteturas) e pelo deploy/deploy.sh
# (só a do box).
#
# Uso:  sh deploy/tarball/build.sh <armv7|arm64|amd64> <versão> <pasta-de-saída>
#
# Gera na pasta de saída:
#   tvbox-blocker-linux-<arch>                    binário
#   tvbox-blocker_<versão>_linux_<arch>.tar.gz    binário + instalador + units
set -eu

if [ $# -ne 3 ]; then
  echo "uso: sh deploy/tarball/build.sh <armv7|arm64|amd64> <versão> <pasta-de-saída>" >&2
  exit 2
fi
label=$1
version=$2
mkdir -p "$3"
out=$(cd "$3" && pwd)

cd "$(dirname "$0")/../.."

case "$label" in
  armv7) goarch=arm goarm=7 ;;
  arm64) goarch=arm64 goarm= ;;
  amd64) goarch=amd64 goarm= ;;
  *)
    echo "arquitetura desconhecida: $label (use armv7, arm64 ou amd64)" >&2
    exit 2
    ;;
esac

bin="$out/tvbox-blocker-linux-$label"
echo "== build linux/$label ($version)"
GOOS=linux GOARCH="$goarch" GOARM="$goarm" CGO_ENABLED=0 \
  go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$bin" ./cmd/tvbox-blocker

name="tvbox-blocker_${version}_linux_${label}"
stage="$out/$name"
rm -rf "$stage"
mkdir -p "$stage"
install -m 0755 "$bin" "$stage/tvbox-blocker"
install -m 0644 configs/config.example.yaml "$stage/config.example.yaml"
install -m 0644 deploy/armbian/tvbox-blocker.service "$stage/"
install -m 0644 deploy/armbian/tvbox-blocker-update.service "$stage/"
install -m 0644 deploy/armbian/tvbox-blocker-update.timer "$stage/"
install -m 0644 deploy/armbian/sysctl.d/99-tvbox-blocker.conf "$stage/"
install -m 0644 deploy/common/port53.sh "$stage/port53.sh"
install -m 0755 deploy/tarball/install.sh "$stage/install.sh"
install -m 0755 deploy/tarball/uninstall.sh "$stage/uninstall.sh"
# Dono root e sem metadados do macOS (o tar do box avisaria de cada xattr).
if tar --version 2>/dev/null | grep -q bsdtar; then
  set -- --no-xattrs --no-mac-metadata --uid 0 --gid 0 --uname root --gname root
else
  set -- --owner=0 --group=0 --numeric-owner
fi
(cd "$out" && COPYFILE_DISABLE=1 tar "$@" -czf "$name.tar.gz" "$name")
rm -rf "$stage"
echo "   $out/$name.tar.gz"
