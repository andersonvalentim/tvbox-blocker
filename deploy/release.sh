#!/bin/sh
# Monta os artefatos de release em dist/:
#   - binários por arquitetura
#   - tarballs .tar.gz com instalador self-contained (install.sh / uninstall.sh)
#   - pacotes .deb (se o nfpm estiver disponível)
#   - SHA256SUMS
#
# Uso:  sh deploy/release.sh [VERSAO]
#   VERSAO default = git describe, ou 0.0.0-dev.
#
# Atenção: apaga e recria a pasta dist/ inteira.
set -eu

cd "$(dirname "$0")/.."
ROOT="$(pwd)"

VERSION="${1:-$(git describe --tags --always --dirty 2>/dev/null || echo 0.0.0-dev)}"
VERSION="${VERSION#v}"

rm -rf dist
mkdir -p dist

NFPM="${NFPM:-nfpm}"
have_nfpm=0
if command -v "$NFPM" >/dev/null 2>&1; then
  have_nfpm=1
else
  echo "aviso: nfpm não encontrado — pulando os .deb (tarballs continuam)" >&2
fi

# arquitetura do tarball -> arquitetura do nfpm (o nfpm mapeia arm7 -> armhf no .deb)
for row in "armv7 arm7" "arm64 arm64" "amd64 amd64"; do
  label=${row% *}
  nfpm_arch=${row#* }

  sh deploy/tarball/build.sh "$label" "$VERSION" dist
  bin="dist/tvbox-blocker-linux-$label"

  if [ "$have_nfpm" = "1" ]; then
    echo "== deb $nfpm_arch"
    cfg="$ROOT/.nfpm-tmp.yaml"
    sed -e "s|\${VERSION}|$VERSION|g" \
      -e "s|\${NFPM_ARCH}|$nfpm_arch|g" \
      -e "s|\${BIN}|$bin|g" \
      nfpm.yaml >"$cfg"
    "$NFPM" package -f "$cfg" -p deb -t dist/
    rm -f "$cfg"
  fi
done

# ---- checksums ----
(
  cd dist
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum *.tar.gz *.deb 2>/dev/null >SHA256SUMS || true
  else
    shasum -a 256 *.tar.gz *.deb 2>/dev/null >SHA256SUMS || true
  fi
)

echo
echo "artefatos em dist/ (versão $VERSION):"
ls -lh dist | grep -E '\.tar\.gz|\.deb|SHA256SUMS' || true
