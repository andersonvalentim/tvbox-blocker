#!/bin/sh
# Instalador self-contained. Roda DENTRO do tarball de release, no próprio box,
# como root. Não precisa do repositório nem de Go. Serve para instalar e para
# atualizar (a config e os dados existentes são mantidos).
#
#   tar xzf tvbox-blocker_<versão>_linux_<arch>.tar.gz
#   cd tvbox-blocker_<versão>_linux_<arch>
#   sudo sh install.sh
#
# O que ele faz, nesta ordem:
#   1. instala o nftables pelo apt, se faltar (usa a internet)
#   2. libera a porta 53 se o stub do systemd-resolved a ocupa (ver port53.sh)
#   3. copia binário, config (só se não existir), units systemd e sysctl
#   4. (re)inicia o serviço e confere se o DNS subiu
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
SHAREDIR="${PREFIX}/share/tvbox-blocker"

for f in tvbox-blocker port53.sh uninstall.sh config.example.yaml tvbox-blocker.service; do
  if [ ! -f "$f" ]; then
    echo "arquivo '$f' não encontrado ao lado deste script (tarball incompleto?)" >&2
    exit 1
  fi
done

# shellcheck source=../common/port53.sh
. ./port53.sh

# Testa o binário novo ao lado do atual (o /tmp pode ser noexec) antes de mexer
# em qualquer coisa: arquitetura errada não deve derrubar uma instalação boa.
install -d "$(dirname "$BIN")"
install -m 0755 tvbox-blocker "$BIN.new"
trap 'rm -f "$BIN.new"' EXIT
if ! "$BIN.new" -version >/dev/null 2>&1; then
  echo "este binário não roda nesta máquina ($(uname -m)): use o tarball da arquitetura certa" >&2
  echo "  armv7l -> armv7   aarch64 -> arm64   x86_64 -> amd64" >&2
  exit 1
fi

echo "== 1/4 dependências"
if command -v nft >/dev/null 2>&1; then
  echo "nftables: ok"
elif command -v apt-get >/dev/null 2>&1; then
  echo "instalando nftables (apt-get update + install)..."
  if ! { apt-get update -qq && DEBIAN_FRONTEND=noninteractive apt-get install -y -qq nftables; }; then
    echo "aviso: não consegui instalar o nftables. O DNS funciona sem ele; só o" >&2
    echo "       bloqueio de CIDR no firewall do box fica desligado." >&2
  fi
else
  echo "aviso: instale o nftables pelo gerenciador de pacotes da sua distro" >&2
fi

echo "== 2/4 porta 53"
tvb_free_port53
echo "porta 53: livre para o tvbox-blocker"

echo "== 3/4 arquivos"
install -d "$CONFDIR" "$DATADIR" /etc/sysctl.d /etc/systemd/system
mv -f "$BIN.new" "$BIN"
if [ ! -f "$CONFDIR/config.yaml" ]; then
  install -m 0644 config.example.yaml "$CONFDIR/config.yaml"
  echo "config criada em $CONFDIR/config.yaml"
else
  echo "config mantida em $CONFDIR/config.yaml"
fi
touch "$DATADIR/allow.txt" "$DATADIR/block.txt" "$DATADIR/block.cidr"

install -m 0644 tvbox-blocker.service /etc/systemd/system/
install -m 0644 tvbox-blocker-update.service /etc/systemd/system/
install -m 0644 tvbox-blocker-update.timer /etc/systemd/system/
install -m 0644 99-tvbox-blocker.conf /etc/sysctl.d/
# Guarda o desinstalador no box: sudo sh /usr/local/share/tvbox-blocker/uninstall.sh
install -d "$SHAREDIR"
install -m 0644 port53.sh "$SHAREDIR/"
install -m 0755 uninstall.sh "$SHAREDIR/"
sysctl -p /etc/sysctl.d/99-tvbox-blocker.conf >/dev/null 2>&1 || true

echo "== 4/4 serviço"
systemctl daemon-reload
systemctl enable tvbox-blocker.service tvbox-blocker-update.timer >/dev/null 2>&1
# restart (e não "enable --now"): numa atualização o processo antigo precisa sair.
systemctl restart tvbox-blocker.service
systemctl start tvbox-blocker-update.timer

# As listas são baixadas antes de o DNS abrir; pode levar até ~1 min.
printf "esperando o DNS subir (baixando as listas)"
up=0
i=0
while [ "$i" -lt 90 ]; do
  if ss -Hlnup 'sport = :53' 2>/dev/null | grep -q '"tvbox-blocker"'; then
    up=1
    break
  fi
  # Se o processo morreu, o systemd o põe em "auto-restart" (não active): desiste.
  if ! systemctl is-active --quiet tvbox-blocker.service; then
    break
  fi
  printf "."
  sleep 1
  i=$((i + 1))
done
echo

if [ "$up" -ne 1 ]; then
  echo "ERRO: o tvbox-blocker não abriu a porta 53. Últimas linhas do log:" >&2
  journalctl -u tvbox-blocker -n 20 --no-pager >&2 || true
  exit 1
fi

ip=$(hostname -I 2>/dev/null | awk '{print $1}')
ip=${ip:-IP_DESTE_BOX}
echo
echo "tvbox-blocker $("$BIN" -version | awk '{print $2}') rodando."
echo "  painel:  http://$ip:8080   (login admin / admin: troque a senha na tela 'conta')"
echo "  testar:  dig @$ip doubleclick.net   (deve dar NXDOMAIN)"
echo "  depois:  no DHCP do roteador, DNS primário = $ip e secundário vazio"
echo "  remover: sudo sh $SHAREDIR/uninstall.sh"
echo "  o próprio box resolve nomes por: $(awk '/^nameserver/{print $2}' /etc/resolv.conf 2>/dev/null | head -3 | tr '\n' ' ')"
