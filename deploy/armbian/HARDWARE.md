# Identificar o hardware

> [!WARNING]
> **Confira a sua placa antes de gravar qualquer imagem.** "MXQ Pro 4K 5G" é um
> nome de caixa: unidades com a mesma caixa trazem placas e SoCs diferentes
> (Rockchip, Allwinner, Amlogic), e cada um exige a **imagem Armbian da sua
> placa**. Imagem errada pode não dar boot; gravada no eMMC sem backup, pode
> apagar o Android de fábrica.

> [!CAUTION]
> **Baixe só imagens oficiais do Armbian**, de [armbian.com](https://www.armbian.com/download/)
> (ou do [GitHub oficial do projeto](https://github.com/armbian)). A imagem de
> sistema roda como root no box e fica dentro da sua rede; um build de terceiros
> pode trazer qualquer coisa, e ninguém o audita. O
> [fórum do Armbian](https://forum.armbian.com/) é para tirar dúvidas e conferir
> compatibilidade, não para baixar imagens de links avulsos.
>
> A placa Allwinner H313 abaixo é a **única exceção** deste projeto: não havia
> imagem oficial para ela quando foi testada, e o autor teve que usar um build de terceiro, por
> falta de opção.

O TVBox Blocker em si roda em qualquer Linux com systemd (armv7, arm64 ou
x86-64). O que muda de placa para placa é **como pôr o Linux nela**.

## Como identificar

1. **Abra o box** e anote o código impresso na placa (`R329Q_V8.1`,
   `IK316Q-EMCP_V4.1`…) e o do chip principal, sob o dissipador.
2. **No Android de fábrica** (Termux ou `adb shell`):

   ```sh
   cat /proc/cpuinfo           # "CPU architecture: 7" = 32 bits; "8" = 64 bits
   getprop ro.board.platform
   getprop ro.hardware
   getprop ro.product.board
   free -h                     # RAM real
   df -h                       # eMMC
   ```

3. **Já no Linux:** `cat /proc/device-tree/model`, `uname -m`, `dmesg | head`.

Não confie na tela "Sobre" do Android nem no anúncio: estas caixas costumam
exibir versão de Android, RAM e armazenamento falsos.

| Sinal | Família |
|-------|---------|
| `rk322x`, `rk3228`, `rk3229`, `rk30board` | Rockchip RK322x |
| `sun50iw9`, `H313`, `H616` | Allwinner H313/H616 |
| `amlogic`, `meson`, `gxl`, `s905` | Amlogic |

## Placas testadas

### Rockchip RK3228A

Alvo original do projeto.

| Item | Valor típico |
|------|--------------|
| Placas | `R329Q_V8.1` (Educabox), `R29_5G_LP3 V3.0` |
| SoC | Rockchip RK3228A, 4× Cortex-A7 32 bits (~1 GHz) → binário **armv7** |
| RAM / eMMC | 1–2 GB / 8–16 GB |
| Ethernet | 10/100 Mbps |
| Linux | ✅ Armbian RK322x CLI, **oficial** em [armbian.com/boards/rk322x-box](https://www.armbian.com/boards/rk322x-box) (mantida pela comunidade), DTB `rk322x-box.dtb` |
| Backup do Android | Multitool RK322x |

- Guia: [INSTALL.md](INSTALL.md) · Imagem com o daemon embutido: [../armbian-image/README.md](../armbian-image/README.md)
- Fórum: [CSC Armbian for RK322x TV box boards](https://forum.armbian.com/topic/34923-csc-armbian-for-rk322x-tv-box-boards/)
- Mapa de hardware: [Educabox MXQ PRO 4K 5G](https://github.com/educabox/educabox/blob/main/boxes/mxqpro4k5g-cinza.md)

### Allwinner H313 — placa IK316Q-EMCP_V4.1

Vendida como "MXQ Pro 4K 5G" (comprada na Temu), com etiqueta `IK316-H06160`.
**Testada com o TVBox Blocker**: bloqueio funcionando, ~31 MB de RAM.

> [!CAUTION]
> **Esta placa só rodou com uma imagem de terceiro.** Não havia imagem oficial
> do Armbian para ela na data do teste (confira em [armbian.com](https://www.armbian.com/download/)
> se isso mudou); a usada aqui foi feita por um usuário do GitHub, fora do
> projeto Armbian. Ela foi usada **por falta de opção** e está registrada só como
> documentação do teste, **não como recomendação**. Se você seguir este caminho,
> é por sua conta e risco. Se puder, prefira um box com imagem oficial, ou rode o
> TVBox Blocker em outra máquina Linux.

| Item | Valor |
|------|-------|
| Placa | `IK316Q-EMCP_V4.1` |
| SoC | Allwinner H313 (`sun50iw9p1`), 4× Cortex-A53 64 bits → binário **arm64** |
| RAM / eMMC | 1 GB / 8 GB |
| Ethernet | 10/100 Mbps |
| Wi-Fi | iComm SSV6006C (driver `ssv6x5x`), 2,4 e 5 GHz — funciona, mas use o cabo |
| Android de fábrica | Exibe "Android 14", mas é Android 10 (kernel 4.9.170, build `titan_p1`) |
| Linux usado | ⚠️ Build **de terceiro** `mxqpro-h313` (não é do Armbian), Debian 13 Trixie, kernel 6.12 |

Como foi feito:

1. Imagem de terceiro, publicada pelo usuário `sicXnull` no GitHub
   ([sicXnull/armbian-build](https://github.com/sicXnull/armbian-build), página de
   [releases](https://github.com/sicXnull/armbian-build/releases)) e discutida no tópico
   [Armbian for MXQ-Pro 5g 4k H313](https://forum.armbian.com/topic/57447-armbian-for-mxq-pro-5g-4k-h313/)
   do fórum. O projeto Armbian não a publica nem a revisa.
   A página tem mais de uma imagem: confira se o nome do arquivo traz a sua placa
   (a usada aqui foi `Armbian-unofficial_26.02.0-trunk_Mxqpro-h313_trixie_current_6.12.74_cinnamon_desktop.img.xz`).
2. Gravada num microSD e **boot pelo SD**; o Android no eMMC ficou intacto (tirando
   o cartão, o box volta ao Android).
3. Primeiro boot pelo HDMI: cria a senha de root e um usuário. Depois disso, tudo
   por SSH, e a instalação do TVBox Blocker pela linha do
   [guia](../../docs/REPLICAR.md#6-passo-4--instale-o-tvbox-blocker).

Cuidados específicos desta imagem:

- **É um build de terceiro.** Uma análise estática da imagem usada aqui não
  encontrou malware, mas isso não é garantia: o kernel, os drivers e o bootloader
  foram compilados por outra pessoa e não podem ser conferidos contra uma fonte
  oficial. A análise vale só para aquele arquivo; outra versão precisaria ser
  analisada de novo. Use numa rede em que você confia e troque as senhas padrão.
- **Segure o kernel customizado.** É ele que traz os drivers de Wi-Fi e da placa;
  um `apt upgrade` pode trocá-lo por outro:
  ```sh
  sudo apt-mark hold linux-image-current-sunxi64 linux-dtb-current-sunxi64 linux-u-boot-mxqpro-h313-current
  ```
- **A imagem vem com desktop (Cinnamon).** Para poupar RAM, dá para não carregá-lo
  no boot: `sudo systemctl set-default multi-user.target`.
- A imagem configura login automático de root nos consoles locais
  (`/etc/systemd/system/getty@.service.d/override.conf`), o que o Armbian
  normalmente desfaz no primeiro login. Confira se o arquivo ainda existe e, se
  existir, apague-o.

## Decisão

- **RK322x** → imagem oficial; siga o [INSTALL.md](INSTALL.md).
- **Allwinner H313 (IK316Q)** → só há build de terceiro; leia os avisos da seção
  acima antes de decidir.
- **Outra placa** (Amlogic, outro Allwinner, outro Rockchip) → procure a sua em
  [armbian.com](https://www.armbian.com/download/). Para dúvidas de compatibilidade,
  use o fórum (por exemplo [Allwinner CPU boxes](https://forum.armbian.com/forum/194-allwinner-cpu-boxes/)).
  Se houver imagem oficial que dê boot com rede, o TVBox Blocker deve funcionar; se
  não houver, o caminho seguro é rodar o TVBox Blocker em outra máquina Linux da casa.
