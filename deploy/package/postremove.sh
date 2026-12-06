#!/bin/sh
set -e

if command -v systemctl >/dev/null 2>&1; then
  systemctl daemon-reload >/dev/null 2>&1 || true
fi

# Em purge, remove config e dados; em remove comum, preserva-os.
if [ "${1:-remove}" = "purge" ]; then
  rm -rf /etc/tvbox-blocker /var/lib/tvbox-blocker
fi
