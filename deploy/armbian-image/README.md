# Imagem Armbian só para o TVBox Blocker

Parte do **mapa de hardware** do [Educabox MXQ PRO 4K 5G](https://github.com/educabox/educabox/blob/main/boxes/mxqpro4k5g.md) (RK3228A, DTB `rk322x-box.dtb`, Multitool, eMMC). A distro **não** é a XFCE Educabox — é Armbian **Minimal CLI**, com o daemon já dentro.

Base oficial: [rk322x-box Minimal Trixie](https://armbian.com/boards/rk322x-box) (~314 MB). Overlay: [user configurations](https://docs.armbian.com/build-framework/user-configurations/).

## O que a imagem inclui / corta

Inclui: systemd-networkd, timesyncd, nftables, curl, `tvbox-blocker` ARMv7, IP estático no Ethernet, journal em RAM (32 MB).

Corta: desktop, NetworkManager, Bluetooth, wpa_supplicant, Avahi, cups, pipewire. Wi‑Fi desta placa Educabox (ESP8089) fica de fora — usa o cabo.

HDMI só para consola 1080p (evita ecrã preto em placas R29). O produto é SSH + `http://IP:8080`.

## Build (PC x86_64, ~20 GB livres)

1. Ajusta o IP da LAN em [`overlay/10-ethernet.network`](overlay/10-ethernet.network) (`192.168.1.53` / gateway `192.168.1.1`).

2. Framework Armbian + userpatches:

```sh
git clone --depth=1 https://github.com/armbian/build ~/armbian-build
ARMBIAN_BUILD=$HOME/armbian-build sh deploy/armbian-image/prepare.sh
cd ~/armbian-build
./compile.sh tvbox-blocker
```

`prepare.sh` gera `dist/tvbox-blocker-linux-armv7` se faltar e copia `userpatches/`.

3. Imagem em `~/armbian-build/output/images/` (`*rk322x-box*.img.xz`).

O primeiro `compile.sh` demora (kernel). Mudanças só no overlay: `CLEAN_LEVEL=oldcache ./compile.sh tvbox-blocker` evita recompilar o kernel.

## Gravar no MXQ (fluxo Educabox)

1. Multitool no SD → **Backup flash** do Android.
2. Testa a imagem **no SD** (`fdtfile=rk322x-box.dtb` já vai no overlay).
3. Se bootar: Multitool → erase eMMC → burn da tua `.img`.
4. Sem SD, o box sobe do eMMC. u-boot continua a preferir SD — guarda um cartão de recuperação.

Login: `root`, senha pedida no primeiro boot. MOTD mostra o URL da admin.

## Depois do boot

```sh
ip -br addr
systemctl status tvbox-blocker --no-pager
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/   # 200 = painel no ar
dig @127.0.0.1 example.com
```

No router: DNS primário = `192.168.1.53` (ou o IP que puseste), **sem** DNS secundário.
