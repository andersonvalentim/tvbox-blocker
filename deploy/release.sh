#!/bin/sh
# Monta os artefatos de release em dist/:
#   - binários por arquitetura
#   - tarballs .tar.gz com instalador self-contained (install.sh)
#   - pacotes .deb (se o nfpm estiver disponível)
#   - SHA256SUMS
#
# Uso:  sh deploy/release.sh [VERSAO]
#   VERSAO default = git describe, ou 0.0.0-dev.
set -eu

cd "$(dirname "$0")/.."
ROOT="$(pwd)"

VERSION="${1:-$(git describe --tags --always --dirty 2>/dev/null || echo 0.0.0-dev)}"
VERSION="${VERSION#v}"
LDFLAGS="-s -w -X main.version=${VERSION}"

rm -rf dist
mkdir -p dist

# arquitetura: "label GOARCH GOARM nfpm_arch"
set -- \
  "armv7 arm 7 arm7" \
  "arm64 arm64 - arm64" \
  "amd64 amd64 - amd64"

NFPM="${NFPM:-nfpm}"
have_nfpm=0
if command -v "$NFPM" >/dev/null 2>&1; then
  have_nfpm=1
else
  echo "aviso: nfpm não encontrado — pulando os .deb (tarballs continuam)" >&2
fi

for row in "$@"; do
  # shellcheck disable=SC2086
  set -- $row
  label="$1"; goarch="$2"; goarm="$3"; nfpm_arch="$4"

  echo "== build linux/$label"
  bin="dist/tvbox-blocker-linux-$label"
  if [ "$goarm" = "-" ]; then
    GOOS=linux GOARCH="$goarch" CGO_ENABLED=0 \
      go build -trimpath -ldflags "$LDFLAGS" -o "$bin" ./cmd/tvbox-blocker
  else
    GOOS=linux GOARCH="$goarch" GOARM="$goarm" CGO_ENABLED=0 \
      go build -trimpath -ldflags "$LDFLAGS" -o "$bin" ./cmd/tvbox-blocker
  fi

  # ---- tarball self-contained ----
  stage="dist/tvbox-blocker_${VERSION}_linux_${label}"
  mkdir -p "$stage"
  install -m 0755 "$bin" "$stage/tvbox-blocker"
  install -m 0644 configs/config.example.yaml "$stage/config.example.yaml"
  install -m 0644 deploy/armbian/tvbox-blocker.service "$stage/"
  install -m 0644 deploy/armbian/tvbox-blocker-update.service "$stage/"
  install -m 0644 deploy/armbian/tvbox-blocker-update.timer "$stage/"
  install -m 0644 deploy/armbian/sysctl.d/99-tvbox-blocker.conf "$stage/"
  install -m 0755 deploy/tarball/install.sh "$stage/install.sh"
  ( cd dist && tar czf "tvbox-blocker_${VERSION}_linux_${label}.tar.gz" "tvbox-blocker_${VERSION}_linux_${label}" )
  rm -rf "$stage"

  # ---- pacote .deb ----
  if [ "$have_nfpm" = "1" ]; then
    echo "== deb $nfpm_arch"
    cfg="$ROOT/.nfpm-tmp.yaml"
    sed -e "s|\${VERSION}|$VERSION|g" \
        -e "s|\${NFPM_ARCH}|$nfpm_arch|g" \
        -e "s|\${BIN}|$bin|g" \
        nfpm.yaml > "$cfg"
    "$NFPM" package -f "$cfg" -p deb -t dist/
    rm -f "$cfg"
  fi
done

# ---- checksums ----
( cd dist
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum *.tar.gz *.deb 2>/dev/null > SHA256SUMS || true
  else
    shasum -a 256 *.tar.gz *.deb 2>/dev/null > SHA256SUMS || true
  fi
)

echo
echo "artefatos em dist/ (versão $VERSION):"
ls -lh dist | grep -E '\.tar\.gz|\.deb|SHA256SUMS' || true
