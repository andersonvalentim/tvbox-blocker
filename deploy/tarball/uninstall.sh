#!/bin/sh
# Remove o tvbox-blocker instalado pelo install.sh do tarball (ou pelo get.sh).
# O instalador deixa uma cópia deste script no box:
#
#   sudo sh /usr/local/share/tvbox-blocker/uninstall.sh           mantém config e dados
#   sudo sh /usr/local/share/tvbox-blocker/uninstall.sh --purge   apaga config e dados também
#
# Também religa o stub do systemd-resolved, se foi o instalador que o desligou.
# O pacote nftables fica instalado; a tabela do tvbox-blocker é apagada.
set -eu

cd "$(dirname "$0")"

if [ "$(id -u)" -ne 0 ]; then
  echo "rode como root: sudo sh uninstall.sh" >&2
  exit 1
fi

# shellcheck source=../common/port53.sh
. ./port53.sh

PREFIX="${PREFIX:-/usr/local}"

systemctl disable --now tvbox-blocker-update.timer >/dev/null 2>&1 || true
systemctl disable --now tvbox-blocker.service >/dev/null 2>&1 || true
if command -v nft >/dev/null 2>&1; then
  nft delete table inet tvboxblocker 2>/dev/null || true
fi

rm -f "${PREFIX}/bin/tvbox-blocker" \
  /etc/systemd/system/tvbox-blocker.service \
  /etc/systemd/system/tvbox-blocker-update.service \
  /etc/systemd/system/tvbox-blocker-update.timer \
  /etc/sysctl.d/99-tvbox-blocker.conf
systemctl daemon-reload

tvb_restore_port53
rm -f "${PREFIX}/share/tvbox-blocker/port53.sh" "${PREFIX}/share/tvbox-blocker/uninstall.sh"
rmdir "${PREFIX}/share/tvbox-blocker" 2>/dev/null || true

if [ "${1:-}" = "--purge" ]; then
  rm -rf /etc/tvbox-blocker /var/lib/tvbox-blocker
  echo "tvbox-blocker removido, com config e dados."
else
  echo "tvbox-blocker removido. Config e dados mantidos em /etc/tvbox-blocker e /var/lib/tvbox-blocker"
  echo "(use --purge para apagar também)."
fi
echo "Lembrete: se o roteador entrega este box como DNS, volte o DHCP para o DNS anterior."
