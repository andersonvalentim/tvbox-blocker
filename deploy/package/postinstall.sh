#!/bin/sh
set -e

# Diretório de dados e arquivos de lista locais.
install -d /var/lib/tvbox-blocker
for f in allow.txt block.txt block.cidr; do
  [ -e "/var/lib/tvbox-blocker/$f" ] || : >"/var/lib/tvbox-blocker/$f"
done

sysctl -p /etc/sysctl.d/99-tvbox-blocker.conf >/dev/null 2>&1 || true

# Libera a porta 53 se o stub do systemd-resolved a ocupa. Não aborta o dpkg:
# se outro programa usa a 53, o aviso explica o que fazer.
. /usr/share/tvbox-blocker/port53.sh
tvb_free_port53 || true

if command -v systemctl >/dev/null 2>&1; then
  systemctl daemon-reload || true
  systemctl enable tvbox-blocker.service tvbox-blocker-update.timer >/dev/null 2>&1 || true
  # restart (e não "enable --now"): num upgrade o binário antigo precisa sair.
  systemctl restart tvbox-blocker.service || true
  systemctl start tvbox-blocker-update.timer || true
fi

ip=$(hostname -I 2>/dev/null | awk '{print $1}')
echo "tvbox-blocker instalado. Painel: http://${ip:-IP_DESTE_BOX}:8080 (admin/admin — troque a senha)."
echo "As listas levam até ~1 min para baixar. Teste: dig @${ip:-IP_DESTE_BOX} doubleclick.net (NXDOMAIN)."
echo "No DHCP do roteador, aponte o DNS primário para este box (secundário vazio)."
