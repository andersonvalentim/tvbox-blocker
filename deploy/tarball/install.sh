#!/bin/sh
# Instalador self-contained. Roda DENTRO do tarball de release, no próprio box,
# como root. Não precisa do repositório, nem de Go, nem de rede.
#
#   tar xzf tvbox-blocker_<versão>_linux_armv7.tar.gz
#   cd tvbox-blocker_<versão>_linux_armv7
#   sudo sh install.sh
set -eu

cd "$(dirname "$0")"

if [ "$(id -u)" -ne 0 ]; then
  echo "rode como root: sudo sh install.sh" >&2
  exit 1
fi

PREFIX="${PREFIX:-/usr/local}"
BIN="${PREFIX}/bin/tvbox-blocker"
CONFDIR=/etc/tvbox-blocker
DATADIR=/var/lib/tvbox-blocker

if [ ! -f tvbox-blocker ]; then
  echo "binário 'tvbox-blocker' não encontrado ao lado deste script" >&2
  exit 1
fi

install -d "$CONFDIR" "$DATADIR" /etc/sysctl.d /etc/systemd/system
install -m 0755 tvbox-blocker "$BIN"
if [ ! -f "$CONFDIR/config.yaml" ]; then
  install -m 0644 config.example.yaml "$CONFDIR/config.yaml"
  echo "config criada em $CONFDIR/config.yaml"
else
  echo "config já existe em $CONFDIR/config.yaml (mantida)"
fi
touch "$DATADIR/allow.txt" "$DATADIR/block.txt" "$DATADIR/block.cidr"

install -m 0644 tvbox-blocker.service /etc/systemd/system/
install -m 0644 tvbox-blocker-update.service /etc/systemd/system/
install -m 0644 tvbox-blocker-update.timer /etc/systemd/system/
install -m 0644 99-tvbox-blocker.conf /etc/sysctl.d/

sysctl -p /etc/sysctl.d/99-tvbox-blocker.conf >/dev/null 2>&1 || true
systemctl daemon-reload
systemctl enable --now tvbox-blocker.service
systemctl enable --now tvbox-blocker-update.timer

ip=$(hostname -I 2>/dev/null | awk '{print $1}')
echo
echo "instalado. próximos passos:"
echo "  1) no DHCP do roteador, DNS primário = ${ip:-IP_DESTE_BOX} (secundário vazio)"
echo "  2) abra http://${ip:-IP_DESTE_BOX}:8080  (login admin/admin — troque a senha)"
echo "  3) teste: dig @127.0.0.1 doubleclick.net   (deve dar NXDOMAIN)"
