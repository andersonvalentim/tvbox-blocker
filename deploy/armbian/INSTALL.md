# Armbian CLI no MXQ Pro 5G — placas Rockchip RK322x

> [!WARNING]
> Este guia vale **só para placas Rockchip RK322x** (RK3228A/B, RK3229). Confirme
> a sua placa em [HARDWARE.md](HARDWARE.md) antes de seguir: caixas "MXQ Pro"
> iguais por fora trazem SoCs diferentes. Para outras placas, procure a imagem
> certa no [Armbian](https://www.armbian.com/download/) e no
> [fórum do Armbian](https://forum.armbian.com/).

Objetivo: Linux Debian/Armbian **sem desktop**, Ethernet com IP estático, pronto para o daemon. Teste **sempre** o boot pelo cartão SD antes de apagar o eMMC.

Fontes: [Armbian CSC RK322x](https://forum.armbian.com/topic/34923-csc-armbian-for-rk322x-tv-box-boards/), [Educabox MXQ PRO 4K 5G](https://github.com/educabox/educabox/blob/main/boxes/mxqpro4k5g-cinza.md).

## Material

- microSD ≥ 8 GB (classe 10)
- cabo Ethernet no roteador (não use Wi-Fi para o DNS da casa)
- imagem **oficial** Armbian RK322x CLI (Bookworm ou Trixie), não XFCE, baixada de [armbian.com/boards/rk322x-box](https://www.armbian.com/boards/rk322x-box) (confira o checksum publicado junto)
- [Multitool RK322x](https://forum.armbian.com/topic/34923-csc-armbian-for-rk322x-tv-box-boards/) para backup/erase do eMMC
- gravador: balenaEtcher, `dd` ou Raspberry Pi Imager

## 1. Backup do Android (obrigatório)

1. Grave o Multitool no SD.
2. SD no box, ligue a energia.
3. **Backup flash** — guarda o Android de fábrica.
4. Só depois: **Erase flash** se for instalar no eMMC. Sem erase, o Android no eMMC compete com o SD.

## 2. Teste de boot pelo SD

1. Grave a imagem Armbian CLI no SD.
2. Na partição de boot, `armbianEnv.txt` típico para este box:

```
verbosity=1
extraargs=coherent_pool=2M
overlay_prefix=rk322x
fdtfile=rk322x-box.dtb
overlays=cpu-hs emmc led-conf-default
```

3. SD no box, cabo de rede, ligue. Primeiro boot leva alguns minutos (resize do filesystem).
4. Login: `root` / senha pedida no primeiro boot.
5. `sudo rk322x-config` — LEDs, Wi-Fi, eMMC.
6. `sudo armbian-config` — locale, timezone.

HDMI preto em algumas placas R29: em `extraargs` acrescente `video=HDMI-A-1:1920x1080@60`.

## 3. Instalar no eMMC (depois que o SD funcionar)

Em `armbian-config` → System → Install → **Boot from eMMC - system on eMMC**.

O u-boot no eMMC continua a preferir SD/USB. Guarde um SD de recuperação.

## 4. IP estático no Ethernet

Substitua pelo endereço livre da sua LAN. Wi-Fi desligado.

O mais simples é **reservar o IP no DHCP do roteador** pelo MAC do box, sem mexer
no box (ver o [guia](../../docs/REPLICAR.md#5-passo-3--rede-cabo-e-ip-fixo)). Para
fixar no próprio box, veja primeiro quem gerencia a rede: `ls /etc/netplan/` e
`systemctl is-active NetworkManager`. Se for o NetworkManager, use `nmcli` (exemplo
no guia); o Netplan abaixo é para imagens com **systemd-networkd**. Misturar os
dois pode deixar o box sem rede.

Exemplo Netplan (`/etc/netplan/10-ethernet.yaml`):

```yaml
network:
  version: 2
  renderer: networkd
  ethernets:
    eth0:
      dhcp4: false
      addresses:
        - 192.168.1.53/24
      routes:
        - to: default
          via: 192.168.1.1
      nameservers:
        addresses: [1.1.1.1, 9.9.9.9]
```

`eth0` pode se chamar `end0`. Confirme com `ip -br link`. Depois:

```sh
sudo netplan apply
ip -br addr
ping -c 2 1.1.1.1
```

Desabilite o Wi-Fi (`nmcli radio wifi off` ou não configure a interface `wlan0`).

## 5. Pacotes mínimos

```sh
sudo apt update
sudo apt install -y ca-certificates curl
```

O instalador do TVBox Blocker instala o `nftables` sozinho e libera a porta 53 do
`systemd-resolved`. Não instale ambiente gráfico. Orçamento: o daemon deve ficar **abaixo de 128 MB** RSS; o desktop XFCE sozinho já passa disso.

## 6. Conferência

```sh
uname -m          # armv7l neste SoC; aarch64 só se a unidade for outra
grep -E "model name|Hardware|CPU architecture" /proc/cpuinfo
free -h
ip -br addr show
ss -lunp | grep -E ':53|:8080' || true
```

`uname -m` deve dar `armv7l` neste SoC (o instalador escolhe o binário sozinho).
Se a porta 53 aparecer ocupada pelo `systemd-resolved`, tudo bem: o instalador resolve.

Para uma imagem já com o daemon, sem XFCE e sem Wi‑Fi, use [../armbian-image/README.md](../armbian-image/README.md) em vez desta instalação genérica.

Próximo passo: [instalar o TVBox Blocker](../../docs/REPLICAR.md#6-passo-4--instale-o-tvbox-blocker) (uma linha).
