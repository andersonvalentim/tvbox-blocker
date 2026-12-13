#!/bin/sh
set -e

# $1 == "remove" | "upgrade" | "purge" (deb) — pare o serviço só na remoção.
if [ "${1:-remove}" = "upgrade" ]; then
  exit 0
fi

if command -v systemctl >/dev/null 2>&1; then
  systemctl disable --now tvbox-blocker-update.timer >/dev/null 2>&1 || true
  systemctl disable --now tvbox-blocker.service >/dev/null 2>&1 || true
fi
if command -v nft >/dev/null 2>&1; then
  nft delete table inet tvboxblocker 2>/dev/null || true
fi

# Religa o stub do systemd-resolved, se foi o postinstall que o desligou.
# Roda aqui (e não no postremove) porque depois o port53.sh já foi apagado.
if [ -f /usr/share/tvbox-blocker/port53.sh ]; then
  . /usr/share/tvbox-blocker/port53.sh
  tvb_restore_port53
fi
