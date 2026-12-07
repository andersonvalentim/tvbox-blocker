# Guia de replicação — TVBox Blocker

Passo a passo para transformar um TV box barato (MXQ Pro 5G / RK3228A) num
**servidor DNS da LAN** que bloqueia anúncios e trackers por domínio e por
IP/CIDR. Simples de seguir, mas sem esconder o que acontece por baixo.

> Este guia é o fio condutor. Os detalhes de hardware e de instalação do Linux
> estão em [HARDWARE.md](../deploy/armbian/HARDWARE.md),
> [INSTALL.md](../deploy/armbian/INSTALL.md) e
> [armbian-image/README.md](../deploy/armbian-image/README.md); aponto para eles
> na hora certa em vez de repetir tudo.

---

## 1. O que você vai ter no fim

Um aparelho ligado **por cabo** ao roteador, com IP fixo, que responde DNS na
porta 53. O roteador passa a entregar esse IP como DNS para a casa inteira via
DHCP. Quando um aparelho pergunta por um domínio de anúncio/rastreio, o box
responde "não existe" (NXDOMAIN); o resto resolve normal. Um painel web em
`http://IP_DO_BOX:8080` mostra o que foi bloqueado e deixa gerir listas e feeds.

### O que ele NÃO é

- **Não é o gateway/roteador da casa.** O tráfego de internet continua indo
  direto pelo roteador. O box só responde DNS. Uma NIC de 100 Mbps e um
  Cortex-A7 saturariam a LAN se tudo passasse por ele.
- Não faz DPI, VPN, NAT nem resolvedor recursivo próprio. Ele encaminha para
  upstreams (Cloudflare/Quad9 por padrão) e filtra a resposta.

```
                      consulta DNS                encaminha o que não é bloqueado
  [ TV, celular ]  ───────────────▶  [ TV Box ]  ──────────────────▶  [ 1.1.1.1 / 9.9.9.9 ]
     da LAN         ◀───────────────  :53 DNS     ◀──────────────────
                   resposta real ou   :8080 web
                   NXDOMAIN (bloqueio)

  tráfego HTTP/HTTPS normal segue direto:  [ TV ] ──▶ [ roteador ] ──▶ internet
```

---

## 2. Pré-requisitos

### Hardware

| Item | Observação |
|------|------------|
| TV box MXQ Pro 5G | De preferência **Rockchip RK3228A** (ver Fase 0). Clones Amlogic exigem outro caminho. |
| Cartão microSD ≥ 8 GB | Classe 10. Para testar o boot antes de mexer no eMMC. |
| Cabo Ethernet | O box fica no cabo. Wi-Fi fica desligado. |
| Fonte do próprio box | Não alimente por USB do PC. |

### Máquina de desenvolvimento (para compilar)

- Qualquer PC/Mac com **Go ≥ 1.27** (`go version`).
- `git`, e um gravador de cartão (balenaEtcher, Raspberry Pi Imager ou `dd`).

### Conhecimento

- Linha de comando básica, `ssh`, editar um arquivo YAML.
- Acesso ao painel de administração do seu roteador (para mexer no DHCP).

---

## 3. Fase 0 — Confirme o SoC (não pule)

"MXQ Pro 5G" é um nome de caixa, não um modelo. A maioria é Rockchip RK3228A,
mas há clones Amlogic — e o caminho de Linux é **diferente**. Confirme **antes**
de apagar o Android.

Com o Android ainda instalado, num terminal (Termux):

```sh
getprop ro.board.platform   # rk322x / rk3228 / rk30board  → Rockchip (segue este guia)
cat /proc/cpuinfo           # "CPU architecture: 7" = ARMv7 32-bit
free -h                     # RAM real (anúncios de 4 GB costumam ser falsos)
```

- **rk322x / rk3228 / rk3229** → siga em frente.
- **amlogic / meson / s905** → este guia **não serve**; o plano B é rodar algo
  como AdGuard Home noutro host.

Detalhes e placas já documentadas: [HARDWARE.md](../deploy/armbian/HARDWARE.md).

---

## 4. Escolha o caminho de instalação

Há dois. Escolha **um**.

| | Caminho A — imagem pronta | Caminho B — Armbian genérico |
|--|--|--|
| Como é | Imagem Armbian mínima **com o daemon já dentro** | Você instala Armbian CLI e depois o daemon |
| Esforço | Build demorado 1x no PC, grava e pronto | Mais passos manuais no box |
| Melhor para | Reproduzir em vários boxes iguais | Um box só, ou quem já tem Armbian rodando |
| Guia | [armbian-image/README.md](../deploy/armbian-image/README.md) | Seções 5 a 7 abaixo |

> **Recomendado:** Caminho A se você vai montar mais de um, ou quer o resultado
> mais "appliance" (sem desktop, sem Wi-Fi, journal em RAM). Para um único box
> de teste, o Caminho B é mais direto de entender.

O restante deste guia cobre o **Caminho B** e a parte comum a ambos (compilar,
roteador, verificação, operação).

---

## 5. Instale o Linux no box (Caminho B)

Resumo; o passo a passo completo, com backup do Android e boot pelo SD primeiro,
está em [INSTALL.md](../deploy/armbian/INSTALL.md). Na ordem:

1. **Backup do Android** com o Multitool RK322x (grave no SD, ligue, *Backup flash*).
2. Grave uma imagem **Armbian RK322x CLI** (Bookworm ou Trixie, **não** XFCE) no SD
   e **teste o boot pelo SD** antes de tocar no eMMC.
3. `armbianEnv.txt` típico desta placa:
   ```
   verbosity=1
   extraargs=coherent_pool=2M
   overlay_prefix=rk322x
   fdtfile=rk322x-box.dtb
   overlays=cpu-hs emmc led-conf-default
   ```
4. Só depois de o SD funcionar: `armbian-config` → System → Install → **system on eMMC**.
5. Pacotes mínimos no box:
   ```sh
   sudo apt update
   sudo apt install -y nftables ca-certificates curl
   sudo systemctl enable --now nftables
   ```

**Não** instale ambiente gráfico — o orçamento de RAM do daemon é abaixo de 128 MB
e o XFCE sozinho já estoura isso.

### IP estático no Ethernet

Escolha um IP livre fora da faixa do DHCP do roteador (ex.: `192.168.1.53`).
Exemplo com Netplan em `/etc/netplan/10-ethernet.yaml`:

```yaml
network:
  version: 2
  renderer: networkd
  ethernets:
    eth0:                      # pode ser end0 — confirme com: ip -br link
      dhcp4: false
      addresses: [192.168.1.53/24]
      routes:
        - to: default
          via: 192.168.1.1
      nameservers:
        addresses: [1.1.1.1, 9.9.9.9]
```

```sh
sudo netplan apply
ip -br addr        # confirme o IP
ping -c2 1.1.1.1   # confirme a saída
```

Desligue o Wi-Fi (`nmcli radio wifi off`, ou simplesmente não configure `wlan0`).

---

## 6. Instale o daemon — caminho rápido (pacote pronto)

Esta é a forma recomendada: **não precisa de Go, nem compilar, nem copiar o
repositório**. Baixe o pacote da arquitetura do seu box na página de
[Releases](https://github.com/andersonvalentim/tvbox-blocker/releases) e instale.

Confira a arquitetura antes: `uname -m` → `armv7l` (RK3228A) usa `armhf`;
`aarch64` usa `arm64`.

### Opção A — pacote `.deb` (recomendado; trata upgrades)

No box, como root (ajuste a versão e a arquitetura):

```sh
ver=1.0.0; arch=armhf   # armhf (RK3228A) | arm64 | amd64
cd /tmp
curl -fLO https://github.com/andersonvalentim/tvbox-blocker/releases/download/v${ver}/tvbox-blocker_${ver}_${arch}.deb
curl -fLO https://github.com/andersonvalentim/tvbox-blocker/releases/download/v${ver}/SHA256SUMS
sha256sum -c SHA256SUMS --ignore-missing   # confira o checksum antes de instalar
apt install -y ./tvbox-blocker_${ver}_${arch}.deb
```

O `.deb` instala o binário, a config (sem sobrescrever a sua em upgrades), as
units systemd e o `nftables` como dependência, e já sobe o serviço. Atualizar
depois é só instalar o `.deb` mais novo.

### Opção B — tarball (sem apt / distro não-Debian)

```sh
ver=1.0.0; arch=armv7   # armv7 (RK3228A) | arm64 | amd64
cd /tmp
curl -fLO https://github.com/andersonvalentim/tvbox-blocker/releases/download/v${ver}/tvbox-blocker_${ver}_linux_${arch}.tar.gz
curl -fLO https://github.com/andersonvalentim/tvbox-blocker/releases/download/v${ver}/SHA256SUMS
sha256sum -c SHA256SUMS --ignore-missing
tar xzf tvbox-blocker_${ver}_linux_${arch}.tar.gz
cd tvbox-blocker_${ver}_linux_${arch}
sudo sh install.sh        # instalador self-contained, não precisa do repositório
```

Confirme (vale para as duas opções):

```sh
systemctl status tvbox-blocker --no-pager
tvbox-blocker -version
curl -s http://127.0.0.1:8080/api/status
ps -o rss= -C tvbox-blocker    # RSS em kB; deve ficar bem abaixo de 131072 (128 MB)
```

---

## 7. Alternativa: compilar do código-fonte (desenvolvedores)

Só se você vai mexer no código ou não quer usar os pacotes prontos. Precisa de
**Go ≥ 1.27** na máquina de desenvolvimento (o box é lento para compilar).

```sh
git clone https://github.com/andersonvalentim/tvbox-blocker
cd tvbox-blocker
go test ./...
make release VERSION=dev   # gera dist/ com tarballs + .deb (precisa do nfpm p/ os .deb)
# ou, só os binários crus:
sh deploy/crosscompile.sh
```

Copie o artefato para o box e instale como na seção 6. Para instalar a partir da
árvore do repositório (sem gerar pacote), ainda funciona o fluxo antigo:

```sh
rsync -a --exclude data ./ root@192.168.1.53:/root/tvbox-blocker/
# no box, como root:
cd /root/tvbox-blocker && sh deploy/armbian/install.sh
```

---

## 8. Ajuste a configuração (opcional)

`/etc/tvbox-blocker/config.yaml`. Os campos que você mais vai mexer:

```yaml
upstreams:                 # para quem encaminhar o que não é bloqueado
  - "1.1.1.1:53"
  - "9.9.9.9:53"

sink_mode: nxdomain        # nxdomain | zero  (veja a nota abaixo)

lists:
  refresh: 24h             # de quanto em quanto tempo rebaixa as feeds
  shrink_guard_pct: 50     # aborta a troca se a lista encolher além disto (feed quebrada)
  domain_feeds:
    - name: stevenblack
      url: https://raw.githubusercontent.com/StevenBlack/hosts/master/hosts
      format: hosts

firewall:
  enabled: true            # aplica também nftables local (tráfego do próprio box)

log:
  record: blocked          # blocked = só recusas (barato). all = também as encaminhadas.
```

- **`sink_mode: nxdomain`** é o padrão e o mais correto. Se alguma smart TV ou
  app se comportar mal com NXDOMAIN, troque para **`zero`** (responde `0.0.0.0`).
- Depois de editar, recarregue sem reiniciar: `sudo systemctl kill -s HUP tvbox-blocker`
  (o processo recarrega as listas no SIGHUP).

As feeds também podem ser geridas pela aba **Feeds** do painel web, sem editar o
YAML.

---

## 9. Aponte o roteador para o box (o passo que "liga" tudo)

No painel de administração do seu roteador, no **DHCP**:

- **DNS primário** = o IP estático do box (ex.: `192.168.1.53`).
- **DNS secundário** = **vazio**. Um segundo resolvedor (8.8.8.8 etc.) faz os
  aparelhos furarem o bloqueio e vazarem anúncios.
- **Não** defina o box como gateway nem como rota padrão.

Os aparelhos pegam o novo DNS só quando **renovam o lease** do DHCP (reconectar
ao Wi-Fi/cabo, ou reiniciar). Para testar na hora, configure o DNS manualmente
num aparelho.

> Se o box cair e o roteador não tiver DNS de fallback, a casa para de resolver
> nomes. **Isso é proposital** — um fallback vazaria anúncios. Tenha um plano
> (um segundo box, ou reverter o DHCP) se isso for problema na sua casa.

---

## 10. Clientes que furam o bloqueio (DoH / DNS privado)

Aparelhos com **DNS-over-HTTPS** não passam pelo sinkhole — eles resolvem por
conta própria. Para fechar isso:

- **Android:** Configurações → Rede → **DNS privado** → **Desligado**.
- **iOS:** sem perfil DoH instalado; deixe o DNS automático via DHCP.
- **Firefox / Chrome:** desligar "DNS over HTTPS" / "Secure DNS".
- Se o roteador permitir, **redirecione UDP/TCP 53 da LAN para o IP do box**,
  forçando todos a passarem por ele.
- **IPv6:** o daemon responde AAAA. Se a LAN anunciar outro DNS por IPv6, os
  clientes furam o bloqueio — anuncie só o box, ou desligue DNS IPv6 no roteador.

---

## 11. Verifique que está funcionando

Do próprio box ou de um aparelho da LAN:

```sh
dig @192.168.1.53 doubleclick.net    # deve dar NXDOMAIN (lista StevenBlack)
dig @192.168.1.53 example.com        # deve resolver normalmente
curl -s http://192.168.1.53:8080/api/status
```

Se o `doubleclick.net` resolver em vez de dar NXDOMAIN, provavelmente as feeds
ainda não carregaram — abra o painel e clique **atualizar feeds agora**, ou
`sudo systemctl kill -s HUP tvbox-blocker`.

---

## 12. Primeiro acesso ao painel (troque a senha!)

Abra `http://192.168.1.53:8080`. Login padrão: **admin / admin**.

> 🔐 **Troque a senha imediatamente**, na tela **conta**. O painel roda em HTTP
> puro na LAN — qualquer um na mesma rede que souber o IP alcança o login.

O painel mostra:

- **Dashboard:** consultas, % bloqueado, domínios na lista, clientes vistos.
- **Bloqueados:** as últimas recusas (só em memória; some ao reiniciar). O botão
  **liberar** cria uma regra de allow na hora.
- **Regras:** adicione bloqueio/allow de domínio ou CIDR. *Allowlist sempre vence
  a blocklist.* Prefixos privados, loopback e rota default são recusados por
  segurança (não dá para blackhole da própria LAN).
- **Feeds:** incorpore feeds de ameaça (formato `hosts`, `domains` ou `cidr`).

---

## 13. Operação do dia a dia

| Tarefa | Como |
|--------|------|
| Ver o que está bloqueando | Painel → Dashboard / Bloqueados |
| Liberar um domínio que quebrou algo | Painel → Bloqueados → **liberar**, ou Regras → allow |
| Adicionar uma feed | Painel → Feeds, ou `domain_feeds` no YAML |
| Forçar atualização de feeds | Painel → **atualizar feeds agora**, ou `curl -X POST .../api/reload` autenticado |
| Recarregar listas sem reiniciar | `sudo systemctl kill -s HUP tvbox-blocker` |
| Ver uso de RAM | `ps -o rss= -C tvbox-blocker` (kB; teto systemd = 128 MB) |
| Logs do serviço | `journalctl -u tvbox-blocker -f` |

As atualizações diárias de feed já acontecem sozinhas (timer systemd, com atraso
aleatório para não bater todo mundo no mesmo minuto).

---

## 14. Atualizar o daemon depois

Se você instalou pelo **`.deb`**, atualizar é baixar o `.deb` mais novo da nova
release e instalar por cima — o apt preserva sua config:

```sh
ver=1.1.0; arch=armhf
curl -fLO https://github.com/andersonvalentim/tvbox-blocker/releases/download/v${ver}/tvbox-blocker_${ver}_${arch}.deb
sudo apt install -y ./tvbox-blocker_${ver}_${arch}.deb
```

Pelo **tarball**, baixe o novo, extraia e rode `sudo sh install.sh` de novo. Em
qualquer caso o `config.yaml` e o banco em `/var/lib/tvbox-blocker/` são
preservados (o instalador não sobrescreve config existente).

---

## 15. Problemas comuns

| Sintoma | Causa provável / o que checar |
|---------|-------------------------------|
| `install.sh` diz "missing dist/..." | Você não rodou `deploy/crosscompile.sh` antes de copiar, ou copiou sem a pasta `dist/`. |
| Nada é bloqueado | Feeds ainda não carregaram (force reload); ou o aparelho usa DoH/DNS privado (seção 10); ou o roteador ainda entrega um DNS secundário. |
| Aparelhos não pegaram o novo DNS | Lease do DHCP não renovou — reconecte o aparelho ou reinicie-o. |
| Smart TV com erros de rede | Troque `sink_mode` para `zero` (responde 0.0.0.0 em vez de NXDOMAIN). |
| Serviço reiniciando em loop | Veja `journalctl -u tvbox-blocker`; cheque RAM (`ps -o rss=`), pode estar batendo no `MemoryMax=128M`. |
| HDMI preto no box | Acrescente `video=HDMI-A-1:1920x1080@60` em `extraargs` do `armbianEnv.txt`. |
| `uname -m` não é `armv7l` | Use o binário da arquitetura certa (`aarch64` → `arm64`). |

---

## 16. Voltar atrás (restaurar o Android)

Se quiser desfazer: grave o Multitool RK322x no SD, dê boot e use **Restore
flash** com o backup do Android que você fez na Fase 0. Por isso o backup do
começo é obrigatório — guarde-o.

---

### Referências do projeto

- Visão geral e API: [README.md](../README.md)
- Hardware e identificação do SoC: [HARDWARE.md](../deploy/armbian/HARDWARE.md)
- Instalação do Linux (detalhada): [INSTALL.md](../deploy/armbian/INSTALL.md)
- Imagem Armbian pronta (Caminho A): [armbian-image/README.md](../deploy/armbian-image/README.md)
- Análise de segurança e desempenho: [ANALISE.md](../ANALISE.md)
