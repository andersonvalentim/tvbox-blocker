#!/usr/bin/env bash
# Roda em chroot ARMv7 no fim do build (Armbian). Overlay em /tmp/overlay.
# https://docs.armbian.com/build-framework/user-configurations/
set -euo pipefail

export DEBIAN_FRONTEND=noninteractive

apt-get update
apt-get install -y --no-install-recommends nftables ca-certificates curl
apt-get purge -y --auto-remove \
  bluetooth bluez wpasupplicant network-manager avahi-daemon \
  cups cups-daemon pulseaudio pipewire 2>/dev/null || true
apt-get clean
rm -rf /var/lib/apt/lists/*

install -d /usr/local/bin /etc/tvbox-blocker /var/lib/tvbox-blocker \
  /etc/systemd/network /etc/sysctl.d /etc/systemd/journald.conf.d \
  /etc/update-motd.d

if [ ! -x /tmp/overlay/tvbox-blocker ]; then
  echo "missing /tmp/overlay/tvbox-blocker (run deploy/armbian-image/prepare.sh)" >&2
  exit 1
fi
install -m 0755 /tmp/overlay/tvbox-blocker /usr/local/bin/tvbox-blocker
install -m 0644 /tmp/overlay/config.yaml /etc/tvbox-blocker/config.yaml
install -m 0644 /tmp/overlay/tvbox-blocker.service /etc/systemd/system/tvbox-blocker.service
install -m 0644 /tmp/overlay/10-ethernet.network /etc/systemd/network/10-ethernet.network
install -m 0644 /tmp/overlay/99-tvbox-blocker.conf /etc/sysctl.d/99-tvbox-blocker.conf
install -m 0644 /tmp/overlay/journald-volatile.conf /etc/systemd/journald.conf.d/volatile.conf
install -m 0755 /tmp/overlay/99-tvbox-blocker /etc/update-motd.d/99-tvbox-blocker
touch /var/lib/tvbox-blocker/allow.txt
touch /var/lib/tvbox-blocker/block.txt
touch /var/lib/tvbox-blocker/block.cidr

echo "tvbox-blocker" >/etc/hostname
if grep -q '^127.0.1.1' /etc/hosts; then
  sed -i 's/^127.0.1.1.*/127.0.1.1\ttvbox-blocker/' /etc/hosts
else
  echo '127.0.1.1	tvbox-blocker' >>/etc/hosts
fi

systemctl enable tvbox-blocker.service
systemctl enable nftables.service 2>/dev/null || true
systemctl enable systemd-networkd.service
systemctl enable systemd-timesyncd.service

for svc in bluetooth wpa_supplicant NetworkManager avahi-daemon cups cups-browsed \
  ModemManager wpa_supplicant@wlan0; do
  systemctl disable "$svc" 2>/dev/null || true
  systemctl mask "$svc" 2>/dev/null || true
done

if [ -f /boot/armbianEnv.txt ]; then
  grep -q '^overlay_prefix=' /boot/armbianEnv.txt || echo 'overlay_prefix=rk322x' >>/boot/armbianEnv.txt
  if grep -q '^fdtfile=' /boot/armbianEnv.txt; then
    sed -i 's|^fdtfile=.*|fdtfile=rk322x-box.dtb|' /boot/armbianEnv.txt
  else
    echo 'fdtfile=rk322x-box.dtb' >>/boot/armbianEnv.txt
  fi
  if grep -q '^extraargs=' /boot/armbianEnv.txt; then
    grep -q 'video=HDMI-A-1' /boot/armbianEnv.txt || \
      sed -i 's|^extraargs=.*|& video=HDMI-A-1:1920x1080@60|' /boot/armbianEnv.txt
  else
    echo 'extraargs=coherent_pool=2M video=HDMI-A-1:1920x1080@60' >>/boot/armbianEnv.txt
  fi
  grep -q 'led-conf-default' /boot/armbianEnv.txt || \
    echo 'overlays=cpu-hs emmc led-conf-default' >>/boot/armbianEnv.txt
fi
