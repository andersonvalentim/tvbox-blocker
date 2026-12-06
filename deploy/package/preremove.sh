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
