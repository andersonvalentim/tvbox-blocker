#!/bin/sh
set -e

# Diretório de dados e arquivos de lista locais.
install -d /var/lib/tvbox-blocker
for f in allow.txt block.txt block.cidr; do
  [ -e "/var/lib/tvbox-blocker/$f" ] || : > "/var/lib/tvbox-blocker/$f"
done

sysctl -p /etc/sysctl.d/99-tvbox-blocker.conf >/dev/null 2>&1 || true

if command -v systemctl >/dev/null 2>&1; then
  systemctl daemon-reload || true
  systemctl enable --now tvbox-blocker.service || true
  systemctl enable --now tvbox-blocker-update.timer || true
fi

ip=$(hostname -I 2>/dev/null | awk '{print $1}')
echo "tvbox-blocker instalado. Painel: http://${ip:-IP_DESTE_BOX}:8080 (admin/admin — troque a senha)."
echo "No DHCP do roteador, aponte o DNS primário para este box (secundário vazio)."
