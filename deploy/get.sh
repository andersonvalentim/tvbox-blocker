#!/bin/sh
# Instala ou atualiza o tvbox-blocker no próprio box, a partir da Release do
# GitHub. Detecta a arquitetura, baixa o tarball, confere o SHA256 e roda o
# install.sh que vem dentro dele.
#
#   curl -fsSL https://raw.githubusercontent.com/andersonvalentim/tvbox-blocker/main/deploy/get.sh | sudo sh
#
# Versão específica (sem o "v"):
#   curl -fsSL .../deploy/get.sh | sudo TVB_VERSION=1.0.1 sh
#
# Prefere ler antes de rodar? Baixe, leia e rode:
#   curl -fsSLO https://raw.githubusercontent.com/andersonvalentim/tvbox-blocker/main/deploy/get.sh
#   less get.sh && sudo sh get.sh
set -eu

REPO=andersonvalentim/tvbox-blocker

if [ "$(id -u)" -ne 0 ]; then
  echo "rode como root (sudo sh)" >&2
  exit 1
fi
for cmd in curl tar sha256sum; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "falta o comando '$cmd' (no Debian/Armbian: apt-get install -y curl)" >&2
    exit 1
  fi
done

case "$(uname -m)" in
  armv7l) arch=armv7 ;;
  aarch64 | arm64) arch=arm64 ;;
  x86_64 | amd64) arch=amd64 ;;
  *)
    echo "arquitetura sem pacote pronto: $(uname -m) (há armv7l, aarch64 e x86_64)" >&2
    exit 1
    ;;
esac

ver="${TVB_VERSION:-}"
if [ -z "$ver" ]; then
  # /releases/latest redireciona para /releases/tag/vX.Y.Z (sem a API e seu limite).
  url=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "https://github.com/$REPO/releases/latest")
  ver=${url##*/}
fi
ver=${ver#v}
case "$ver" in
  [0-9]*) ;;
  *)
    echo "não consegui descobrir a última versão (resposta: '$ver')" >&2
    exit 1
    ;;
esac

name="tvbox-blocker_${ver}_linux_${arch}"
base="https://github.com/$REPO/releases/download/v$ver"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "== baixando $name.tar.gz (v$ver, $arch)"
curl -fsSL -o "$tmp/$name.tar.gz" "$base/$name.tar.gz"
curl -fsSL -o "$tmp/SHA256SUMS" "$base/SHA256SUMS"

echo "== conferindo o SHA256"
(cd "$tmp" && grep " $name.tar.gz\$" SHA256SUMS | sha256sum -c -)

tar -xzf "$tmp/$name.tar.gz" -C "$tmp"
sh "$tmp/$name/install.sh"
