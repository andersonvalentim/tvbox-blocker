# Guia de replicação — TVBox Blocker

Passo a passo para transformar um TV box barato num **servidor DNS da LAN** que
bloqueia anúncios e rastreadores por domínio e por IP/CIDR. A instalação do
programa é **uma linha**; o trabalho de verdade é pôr Linux no box.

> [!WARNING]
> **Antes de tudo: descubra qual placa você tem.**
>
> "MXQ Pro", "4K" e "5G" são nomes de **caixa**, não de placa. Caixas com o mesmo
> nome e a mesma foto saem de fábrica com chips (SoC) diferentes — Rockchip,
> Allwinner ou Amlogic — e cada um precisa de uma **imagem Armbian própria**.
> Uma imagem feita para outra placa pode não dar boot, ficar sem rede ou, gravada
> no eMMC sem backup, deixar o box sem o Android de fábrica.
>
> 1. **Identifique a placa e o SoC** do seu aparelho ([passo 1](#3-passo-1--descubra-a-placa-e-o-soc)).
> 2. **Baixe a imagem da sua placa só do site oficial**, [armbian.com](https://www.armbian.com/download/).
> 3. **Leia a [documentação do Armbian](https://docs.armbian.com/)** sobre como
>    gravar a imagem e o primeiro boot. Dúvidas e compatibilidade: [fórum do Armbian](https://forum.armbian.com/).
>
> O TVBox Blocker roda em qualquer Linux com systemd (ARMv7, ARM64 ou x86-64). As
> placas citadas aqui são as que **já foram testadas**; outras devem funcionar se
> o Armbian oficial funcionar nelas.

> [!CAUTION]
> **Use só imagens oficiais do Armbian** ([armbian.com](https://www.armbian.com/download/)
> ou o [GitHub oficial do projeto](https://github.com/armbian)). A imagem de sistema
> roda como root no box, dentro da sua rede: um build de terceiros pode trazer
> qualquer coisa, e ninguém o audita. Não baixe imagens de links avulsos, mesmo
> que apareçam no fórum.
>
> **Exceção deste projeto:** para a placa Allwinner H313 (`IK316Q`) não havia
> imagem oficial quando testei, e eu tive que usar um build de terceiro, por falta de opção. Ele
> fica documentado só como registro do teste, com os cuidados que tomei
> ([HARDWARE.md](../deploy/armbian/HARDWARE.md#allwinner-h313--placa-ik316q-emcp_v41)).
> Não é uma recomendação: se você seguir esse caminho, é por sua conta e risco.
> Se a sua placa não tem imagem oficial, o caminho seguro é rodar o TVBox Blocker
> em outra máquina Linux da casa, ou usar um box que tenha.

---

## 1. O que você vai ter no fim

Um box ligado **por cabo** ao roteador, com IP fixo, respondendo DNS na porta 53.
O roteador entrega esse IP como DNS para a casa inteira. Quando um aparelho
pergunta por um domínio de anúncio ou rastreio, o box responde "não existe"
(NXDOMAIN); o resto resolve normalmente. Um painel em `http://IP_DO_BOX:8080`
mostra o que foi bloqueado e deixa gerir listas e feeds.

```
                      consulta DNS                encaminha o que não é bloqueado
  [ TV, celular ]  ───────────────▶  [ TV Box ]  ──────────────────▶  [ 1.1.1.1 / 9.9.9.9 ]
     da LAN         ◀───────────────  :53 DNS     ◀──────────────────
                   resposta real ou   :8080 web
                   NXDOMAIN (bloqueio)

  tráfego HTTP/HTTPS normal segue direto:  [ TV ] ──▶ [ roteador ] ──▶ internet
```

**O que ele NÃO é:** o gateway da casa. O tráfego de internet continua indo
direto pelo roteador; o box só responde DNS. Também não faz DPI, VPN, NAT nem
resolução recursiva própria.

---

## 2. O que você precisa

| Item | Observação |
|------|------------|
| TV box | Com uma imagem Armbian **oficial** para a **sua** placa (ver os avisos acima). |
| Cartão microSD ≥ 8 GB | Classe 10. Para dar boot pelo cartão antes de mexer no eMMC. |
| Cabo de rede | O DNS da casa não deve depender de Wi-Fi. |
| Fonte do próprio box | Não alimente pela USB do PC. |
| Um computador | Para gravar o cartão e acessar o box por SSH. |
| Acesso ao roteador | Para fixar o IP do box e mudar o DNS do DHCP. |

---

## 3. Passo 1 — Descubra a placa e o SoC

Não confie na caixa nem na tela "Sobre" do Android: esses aparelhos costumam
mentir a versão do Android, a RAM e o armazenamento. Use pelo menos duas destas
fontes:

1. **A placa em si.** Abra o box (geralmente 4 parafusos sob os pés de borracha)
   e anote o código impresso na placa, como `R329Q_V8.1` ou `IK316Q-EMCP_V4.1`.
   O código do chip grande, sob o dissipador, diz o SoC.
2. **O Android de fábrica**, num app de terminal (Termux) ou via `adb shell`:
   ```sh
   getprop ro.board.platform   # ex.: rk322x (Rockchip)
   getprop ro.hardware
   cat /proc/cpuinfo           # "CPU architecture: 7" = 32 bits; "8" = 64 bits
   free -h                     # RAM real
   ```
3. **Depois que o Linux subir**: `cat /proc/device-tree/model` e `uname -m`.

Com o SoC em mãos, veja se ele já foi testado:

| Caixa anunciada | Placa (impresso) | SoC | Arquitetura | Linux usado | Detalhes |
|-----------------|------------------|-----|-------------|-------------|----------|
| MXQ Pro 4K 5G | `R329Q_V8.1`, `R29_5G_LP3 V3.0` | Rockchip RK3228A | armv7 (32 bits) | Armbian RK322x — ✅ oficial ([armbian.com](https://www.armbian.com/boards/rk322x-box)) | [HARDWARE.md](../deploy/armbian/HARDWARE.md#rockchip-rk3228a) · [INSTALL.md](../deploy/armbian/INSTALL.md) |
| MXQ Pro 4K 5G | `IK316Q-EMCP_V4.1` | Allwinner H313 | arm64 | `mxqpro-h313` — ⚠️ build de terceiro, sem opção oficial | [HARDWARE.md](../deploy/armbian/HARDWARE.md#allwinner-h313--placa-ik316q-emcp_v41) |
| Clones Amlogic (S905…) | várias | Amlogic | arm64 / armv7 | não testado aqui | procure a sua placa em [armbian.com](https://www.armbian.com/download/) |

Se o seu SoC não está na tabela, procure a placa em
[armbian.com](https://www.armbian.com/download/). Para dúvidas de compatibilidade,
use a seção da família do chip no fórum (por exemplo
[Allwinner CPU boxes](https://forum.armbian.com/forum/194-allwinner-cpu-boxes/))
**antes** de gravar qualquer coisa.

---

## 4. Passo 2 — Ponha o Linux (Armbian) no box

O fluxo é o mesmo para qualquer placa; os detalhes (qual imagem, qual DTB,
ferramenta de backup) vêm do tópico da sua placa e dos guias da tabela acima.

1. **Faça backup do Android** de fábrica, se a sua placa tiver ferramenta para
   isso (no RK322x é o Multitool). Sem backup, não há como voltar atrás.
2. **Grave a imagem Armbian oficial da sua placa num microSD** (balenaEtcher,
   Raspberry Pi Imager ou `dd`). Confira o checksum publicado junto da imagem.
3. **Dê boot pelo SD** com o cabo de rede ligado. O primeiro boot demora alguns
   minutos e pede para criar a senha de root e um usuário.
4. **Só passe para o eMMC** (opcional) depois que tudo funcionar pelo SD.
5. No box, atualize o índice de pacotes e confira a arquitetura:
   ```sh
   sudo apt update
   uname -m    # armv7l, aarch64 ou x86_64
   ```

Prefira imagens **minimal/CLI**, sem desktop: o daemon usa ~30 MB de RAM, mas
um desktop sozinho consome centenas. Se a única imagem da sua placa tem desktop,
dá para não carregá-lo no boot com `sudo systemctl set-default multi-user.target`
(volta com `graphical.target`).

---

## 5. Passo 3 — Rede: cabo e IP fixo

O DNS da casa vai apontar para o box, então o IP dele **não pode mudar**.

**Jeito mais simples (recomendado): reserva de DHCP no roteador.** Nada muda no
box. Descubra o MAC da porta de rede e reserve um IP para ele no roteador
("DHCP estático", "reserva de endereço" ou "IP fixo"):

```sh
ip -br link    # a porta de cabo se chama eth0 ou end0; o MAC é o "xx:xx:xx:xx:xx:xx"
```

Reinicie o box uma vez e confira que o MAC continua o mesmo: em algumas imagens
de TV box ele é gerado e pode mudar.

**Alternativa: IP estático no próprio box.** Imagens com NetworkManager (a
maioria das recentes):

```sh
nmcli -t -f NAME,DEVICE con show            # nome da conexão do cabo
sudo nmcli con mod "NOME_DA_CONEXAO" ipv4.method manual \
  ipv4.addresses 192.168.1.53/24 ipv4.gateway 192.168.1.1 ipv4.dns "1.1.1.1 9.9.9.9"
sudo nmcli con up "NOME_DA_CONEXAO"         # via SSH, a sessão cai: reconecte no IP novo
```

Imagens sem NetworkManager (systemd-networkd/Netplan): veja o exemplo em
[INSTALL.md](../deploy/armbian/INSTALL.md#4-ip-estático-no-ethernet).

Com o cabo funcionando, desligue o Wi-Fi: `sudo nmcli radio wifi off`.

---

## 6. Passo 4 — Instale o TVBox Blocker

No box, numa linha (precisa de internet):

```sh
curl -fsSL https://raw.githubusercontent.com/andersonvalentim/tvbox-blocker/main/deploy/get.sh | sudo sh
```

O script detecta a arquitetura, baixa a última
[Release](https://github.com/andersonvalentim/tvbox-blocker/releases), confere o
SHA256 e roda o instalador, que:

1. instala o `nftables`, se faltar;
2. **libera a porta 53**: no Armbian/Debian recente o `systemd-resolved` a ocupa
   (o "stub" em `127.0.0.53`). O instalador desliga só esse stub, como fazem o
   Pi-hole e o AdGuard Home, e o box passa a resolver nomes por 1.1.1.1/9.9.9.9;
3. copia o programa, a config (sem sobrescrever a sua), as units systemd e um
   desinstalador;
4. (re)inicia o serviço e espera o DNS subir. A primeira vez leva até ~1 minuto,
   porque baixa as listas antes de abrir a porta 53.

No fim ele mostra o endereço do painel e como testar. Para atualizar depois,
rode a mesma linha de novo.

<details>
<summary>Prefere ler o script antes de rodar?</summary>

```sh
curl -fsSLO https://raw.githubusercontent.com/andersonvalentim/tvbox-blocker/main/deploy/get.sh
less get.sh
sudo sh get.sh                  # ou: sudo TVB_VERSION=1.0.1 sh get.sh  (versão fixa)
```
</details>

<details>
<summary>Outras formas de instalar</summary>

**Do seu computador, com o código deste repositório** (para quem mexe no código;
precisa de Go ≥ 1.27). Compila para a arquitetura do box, envia por SSH e
instala, pedindo a senha do SSH uma vez e a do `sudo` no box:

```sh
git clone https://github.com/andersonvalentim/tvbox-blocker
cd tvbox-blocker
make deploy HOST=usuario@IP_DO_BOX
```

**Pacote `.deb`** (Debian/Armbian; o apt cuida de upgrades e remoção). Pegue o
arquivo da sua arquitetura na página de
[Releases](https://github.com/andersonvalentim/tvbox-blocker/releases)
(`armhf` = armv7l, `arm64` = aarch64, `amd64` = x86_64):

```sh
ver=1.0.1; arch=arm64
curl -fLO https://github.com/andersonvalentim/tvbox-blocker/releases/download/v${ver}/tvbox-blocker_${ver}_${arch}.deb
sudo apt install -y ./tvbox-blocker_${ver}_${arch}.deb
```

**Tarball manual** (sem apt): baixe `tvbox-blocker_<versão>_linux_<arch>.tar.gz`
e o `SHA256SUMS` da Release, confira com `sha256sum -c SHA256SUMS --ignore-missing`,
extraia e rode `sudo sh install.sh` de dentro da pasta.
</details>

---

## 7. Passo 5 — Teste antes de mexer no roteador

Do seu computador (troque pelo IP do box):

```sh
dig @192.168.1.53 doubleclick.net    # status: NXDOMAIN  -> bloqueado
dig @192.168.1.53 example.com +short # um IP             -> resolve normal
```

No Windows: `nslookup doubleclick.net 192.168.1.53`.

Depois configure o DNS **manualmente em um aparelho só** (celular ou notebook)
apontando para o box e use normalmente por um dia. Se algo quebrar, libere o
domínio no painel (seção 9) antes de levar para a casa inteira.

---

## 8. Passo 6 — Aponte o roteador para o box

No painel do roteador, nas configurações de **DHCP/LAN**:

- **DNS primário** = o IP fixo do box.
- **DNS secundário** = **vazio**. Um segundo DNS (8.8.8.8, o do provedor etc.)
  faz os aparelhos furarem o bloqueio.
- **Não** defina o box como gateway.

Os aparelhos só pegam o DNS novo ao **renovar o DHCP**: reconecte-os à rede ou
reinicie-os.

> [!CAUTION]
> Se o box cair, a casa para de resolver nomes: sem DNS secundário, não há
> fallback. **Isso é proposital** (um fallback vazaria anúncios). Para voltar ao
> normal, basta trocar o DNS do DHCP do roteador de volta.

---

## 9. Painel (troque a senha!)

Abra `http://IP_DO_BOX:8080`. Login padrão: **admin / admin**.

> [!IMPORTANT]
> Troque a senha logo no primeiro acesso, na tela **conta**. O painel usa HTTP
> puro na LAN: qualquer um na rede que souber o IP chega à tela de login.

- **Dashboard:** consultas, % bloqueado, domínios na lista, clientes vistos.
- **Bloqueados:** últimas recusas (só em memória). **liberar** cria uma regra de
  allow na hora.
- **Regras:** bloqueio ou allow de domínio ou CIDR. A allowlist sempre vence.
  Faixas privadas, loopback e rota default são recusadas por segurança.
- **Feeds:** listas de ameaça externas (formato `hosts`, `domains` ou `cidr`).

---

## 10. Aparelhos que furam o bloqueio (DNS privado / DoH)

Aparelhos com DNS-over-HTTPS resolvem nomes por conta própria e ignoram o box:

- **Android:** Configurações → Rede → **DNS privado** → **Desativado** ou **Automático**.
- **Chrome / Firefox / Edge:** desligue "DNS seguro" / "DNS over HTTPS".
- **iOS/macOS:** sem perfil de DNS criptografado instalado.
- **IPv6:** se o roteador anuncia outro DNS por IPv6, os aparelhos o usam.
  Anuncie só o box ou desligue o DNS IPv6 no roteador.
- Se o roteador permitir, **redirecione a porta 53 da LAN para o box**.

---

## 11. Configuração (opcional)

Arquivo `/etc/tvbox-blocker/config.yaml`. O que mais se ajusta:

```yaml
upstreams: ["1.1.1.1:53", "9.9.9.9:53"]   # para onde vai o que não é bloqueado
sink_mode: nxdomain                        # nxdomain | zero (responde 0.0.0.0)
lists:
  refresh: 24h                             # intervalo de atualização das feeds
  shrink_guard_pct: 50                     # recusa uma feed que encolheu demais (quebrada)
  domain_feeds:
    - { name: stevenblack, url: "https://raw.githubusercontent.com/StevenBlack/hosts/master/hosts", format: hosts }
firewall: { enabled: true }                # nftables local (só o tráfego do próprio box)
log: { record: blocked }                   # blocked = só recusas | all = tudo
```

- Se alguma smart TV se comportar mal com NXDOMAIN, troque `sink_mode` para `zero`.
- Depois de editar: `sudo systemctl reload tvbox-blocker` (rebaixa as listas sem
  reiniciar). Mudanças em `listen` ou `upstreams` pedem `sudo systemctl restart tvbox-blocker`.

Feeds e regras também podem ser geridas pelo painel, sem editar o YAML.

---

## 12. Dia a dia

| Tarefa | Como |
|--------|------|
| Ver o que está sendo bloqueado | Painel → Dashboard / Bloqueados |
| Liberar um domínio que quebrou algo | Painel → Bloqueados → **liberar** |
| Forçar atualização das listas | Painel → **atualizar feeds agora**, ou `sudo systemctl reload tvbox-blocker` |
| Ver os logs | `journalctl -u tvbox-blocker -f` |
| Ver o uso de RAM | `ps -o rss= -C tvbox-blocker` (kB; o teto é 128 MB) |
| Atualizar o programa | Rode de novo a linha do passo 4 (ou `make deploy`) |

As listas também se atualizam sozinhas todo dia (timer systemd).

---

## 13. Atualizar e desinstalar

**Atualizar:** rode de novo a linha de instalação (ou instale o `.deb` mais
novo). A config e os dados em `/var/lib/tvbox-blocker/` são mantidos.

**Desinstalar** (instalado por `get.sh`, `make deploy` ou tarball):

```sh
sudo sh /usr/local/share/tvbox-blocker/uninstall.sh           # mantém config e dados
sudo sh /usr/local/share/tvbox-blocker/uninstall.sh --purge   # apaga tudo
```

O desinstalador também religa o stub do `systemd-resolved`. Pelo `.deb`:
`sudo apt remove tvbox-blocker` (ou `purge`). Em qualquer caso, **volte o DNS do
DHCP do roteador** para o anterior.

---

## 14. Problemas comuns

| Sintoma | O que fazer |
|---------|-------------|
| Instalador: "outro programa já usa a porta 53" | Há outro servidor DNS no box (dnsmasq, Pi-hole, AdGuard Home). Pare-o e rode de novo. |
| Instalador: "este binário não roda nesta máquina" | Arquitetura errada. Confira `uname -m` (`armv7l` → armv7, `aarch64` → arm64). |
| Nada é bloqueado | As listas não baixaram (veja `journalctl -u tvbox-blocker \| grep feed`); o aparelho usa DNS privado (seção 10); ou o roteador ainda entrega um DNS secundário. |
| Aparelhos não pegaram o DNS novo | O DHCP não renovou: reconecte ou reinicie o aparelho. |
| Smart TV com erro de rede | `sink_mode: zero` na config, depois `sudo systemctl reload tvbox-blocker`. |
| Serviço reiniciando em loop | `journalctl -u tvbox-blocker -n 50`. Se for memória, ele bateu no `MemoryMax=128M`. |
| Wi-Fi ou boot quebrou depois de `apt upgrade` (build de terceiro) | O kernel desses builds é customizado; o upgrade pode trocá-lo. Ver o `apt-mark hold` em [HARDWARE.md](../deploy/armbian/HARDWARE.md#allwinner-h313--placa-ik316q-emcp_v41). |
| HDMI preto (RK322x) | `video=HDMI-A-1:1920x1080@60` em `extraargs` do `armbianEnv.txt`. |

---

## 15. Voltar ao Android

Se você fez o backup no passo 2, restaure-o com a mesma ferramenta (no RK322x,
Multitool → **Restore flash**). Se só deu boot pelo SD e não tocou no eMMC, basta
tirar o cartão: o Android de fábrica continua lá.

---

### Referências

- Visão geral e API: [README.md](../README.md)
- Placas testadas e como identificar o SoC: [HARDWARE.md](../deploy/armbian/HARDWARE.md)
- Armbian no RK322x, passo a passo: [INSTALL.md](../deploy/armbian/INSTALL.md)
- Imagem Armbian com o daemon embutido (RK3228A): [armbian-image/README.md](../deploy/armbian-image/README.md)
- Análise de segurança e desempenho: [ANALISE.md](../ANALISE.md)
- Armbian: [downloads](https://www.armbian.com/download/) · [documentação](https://docs.armbian.com/) · [fórum](https://forum.armbian.com/)
