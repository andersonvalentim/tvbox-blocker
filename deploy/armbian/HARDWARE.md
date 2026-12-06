# Fase 0 — Identificar o hardware

O MXQ Pro 5G **não é um modelo único**. A maioria das unidades é Rockchip RK3228A; algumas clones anunciam Amlogic S905. O caminho Armbian RK322x só vale para Rockchip. Confirme o SoC **antes** de apagar o Android.

## O que esperar (unidade típica)

| Item | Valor típico |
|------|----------------|
| SoC | Rockchip RK3228A (Cortex-A7 32-bit, ~1 GHz) |
| RAM | 1 GB ou 2 GB DDR3/LPDDR3 |
| eMMC | 8 GB ou 16 GB |
| Ethernet | 10/100 Mbps (RJ-45) |
| Wi-Fi | 2.4 GHz + 5 GHz (o “5G” do nome) |
| Android de fábrica | 7.1 / 10 / 11 |

O box **não** deve ser o gateway da casa. Um NIC 100 Mbps e um A7 saturam a LAN se todo o tráfego passar por ele. Papel: servidor DNS com IP estático no cabo Ethernet.

## Como confirmar (Android ainda instalado)

Instale um terminal (Termux ou o app Serial) e rode:

```sh
cat /proc/cpuinfo
cat /proc/meminfo | head
ip link
ls /sys/class/net
getprop ro.product.board
getprop ro.board.platform
getprop ro.hardware
```

Sinais de **RK3228A / RK322x**:

- `Hardware` / `platform` contém `rk322x`, `rk3228`, `rk3229` ou `rk30board`
- CPU: quatro núcleos ARMv7 (`CPU architecture: 7`) em ~1008 MHz
- DTB comum: `rk322x-box.dtb`

Sinais de **Amlogic** (caminho Armbian **diferente**, não usar imagem RK322x):

- `amlogic`, `meson`, `gxl`, `s905`

Anote também:

```sh
free -h          # RAM real (anúncios de 4 GB nestes boxes costumam ser falsos)
df -h            # eMMC
```

## Placas documentadas

- Educabox: MXQ PRO 4K 5G, placa `R329Q_V8.1`, DTB `rk322x-box.dtb`
- Variante `R29_5G_LP3 V3.0`: Armbian community 26.11 (Debian Trixie), kernel 6.18
- Fórum Armbian CSC: “Armbian for RK322x TV box boards” (RK3228A / RK3228B / RK3229)

## Decisão

- **RK322x** → siga [INSTALL.md](INSTALL.md)
- **Amlogic ou desconhecido** → não grave a imagem RK322x; o plano B é AdGuard Home em outro host, não este box
