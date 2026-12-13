#!/bin/sh
# Compila o código DESTE repositório e instala (ou atualiza) num box pela rede.
# Para quem mexe no código; quem só quer usar pode rodar o deploy/get.sh no box.
#
# Uso:  sh deploy/deploy.sh usuario@IP_DO_BOX      (ou: make deploy HOST=usuario@IP_DO_BOX)
#
# Precisa: Go no computador; SSH no box com um usuário que tenha sudo (ou root).
# Pede a senha do SSH uma vez (a conexão é reaproveitada) e a do sudo no box.
set -eu

target=${1:-}
if [ -z "$target" ]; then
  echo "uso: sh deploy/deploy.sh usuario@IP_DO_BOX   (ex.: sh deploy/deploy.sh root@192.168.1.53)" >&2
  exit 2
fi

cd "$(dirname "$0")/.."
if ! command -v go >/dev/null 2>&1; then
  echo "Go não encontrado. Instale o Go (https://go.dev/dl) ou use o deploy/get.sh no box." >&2
  exit 1
fi

tmp=$(mktemp -d)
ctl="$tmp/ssh"
rsh() { ssh -o ControlMaster=auto -o ControlPath="$ctl" -o ControlPersist=300 "$@"; }
cleanup() {
  ssh -o ControlPath="$ctl" -O exit "$target" >/dev/null 2>&1 || true
  rm -rf "$tmp"
}
trap cleanup EXIT

echo "== conectando em $target"
arch=$(rsh "$target" uname -m)
case "$arch" in
  armv7l) label=armv7 ;;
  aarch64 | arm64) label=arm64 ;;
  x86_64 | amd64) label=amd64 ;;
  *)
    echo "arquitetura do box não suportada: $arch" >&2
    exit 1
    ;;
esac
echo "box: $arch -> binário $label"

version=$(git describe --tags --always --dirty 2>/dev/null || echo dev)
version=${version#v}
sh deploy/tarball/build.sh "$label" "$version" "$tmp"
name="tvbox-blocker_${version}_linux_${label}"

echo "== enviando $name.tar.gz"
scp -q -o ControlPath="$ctl" "$tmp/$name.tar.gz" "$target:/tmp/"

echo "== instalando no box (o sudo pode pedir a senha do usuário do box)"
# shellcheck disable=SC2029  # $name é expandido aqui de propósito.
rsh -t "$target" "set -e; cd /tmp; rm -rf '$name'; tar -xzf '$name.tar.gz';
  if [ \"\$(id -u)\" = 0 ]; then sh '$name/install.sh'; else sudo sh '$name/install.sh'; fi;
  rm -rf '$name' '$name.tar.gz'"

ip=$(rsh "$target" "hostname -I | awk '{print \$1}'")
echo
echo "== testando do computador (DNS em $ip)"
if command -v dig >/dev/null 2>&1; then
  blocked=$(dig @"$ip" doubleclick.net +time=3 +tries=1 | awk '/status:/{print $6}' | tr -d ',')
  normal=$(dig @"$ip" example.com +short +time=3 +tries=1 | head -1)
  echo "doubleclick.net -> ${blocked:-sem resposta}   (esperado: NXDOMAIN)"
  echo "example.com     -> ${normal:-sem resposta}   (esperado: um IP)"
else
  echo "(sem 'dig' neste computador: teste com  nslookup doubleclick.net $ip)"
fi
echo
echo "pronto. painel: http://$ip:8080"
