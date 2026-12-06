#!/bin/sh
# Verificação local (config.dev.yaml). Uso: sh deploy/verify.sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p data
: "${BIN:=./bin/tvbox-blocker}"
: "${CONF:=configs/config.dev.yaml}"

"$BIN" -config "$CONF" &
pid=$!
trap 'kill $pid 2>/dev/null || true' EXIT
for i in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15; do
  if curl -fsS http://127.0.0.1:8080/api/status >/dev/null 2>&1; then
    break
  fi
  sleep 0.2
done

echo "== status"
curl -fsS http://127.0.0.1:8080/api/status | head -c 400
echo
echo

echo "== add block ads.example.com"
curl -fsS -X POST http://127.0.0.1:8080/api/lists/block \
  -H 'Content-Type: application/json' \
  -d '{"name":"ads.example.com"}'
echo

echo "== dig blocked"
out=$(dig @127.0.0.1 -p 53553 +short +time=3 ads.example.com A || true)
rcode=$(dig @127.0.0.1 -p 53553 +time=3 ads.example.com A | awk '/status:/{print $6}' | tr -d ',')
echo "rcode=$rcode answers=$out"
test "$rcode" = "NXDOMAIN"

echo "== dig allowed"
rcode=$(dig @127.0.0.1 -p 53553 +time=3 example.com A | awk '/status:/{print $6}' | tr -d ',')
echo "example.com rcode=$rcode"
test "$rcode" = "NOERROR"

echo "== rss kB"
ps -o rss= -p "$pid"

echo "== DoH checklist (manual): Private DNS off; no DNS secundário no DHCP; sem DoH no browser."
echo OK
