<div align="center">

<img src="docs/logo.png" alt="TVBox Blocker — sinkhole DNS para a LAN" width="460">

**Bloqueador de anúncios e trackers para a rede toda — rodando num TV box barato.**

Servidor DNS que recusa anúncios, rastreadores e malware por **domínio** _e_ por **IP/CIDR**,
feito para TV boxes baratos aposentados (MXQ Pro e similares). Um binário, ~30 MB de RAM.

![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![Plataforma](https://img.shields.io/badge/alvo-ARMv7%20%C2%B7%20ARM64%20%C2%B7%20x86--64-444)
![RAM](https://img.shields.io/badge/RAM-%3C128MB-5B9A7D)
![DNS](https://img.shields.io/badge/DNS-sinkhole%20LAN-4E7B9E)

<img src="docs/screenshot.png" alt="Painel do TVBox Blocker: consultas, bloqueios e ranking" width="860">

</div>

---

Transforma um TV box de prateleira num **sinkhole DNS da LAN**: o roteador entrega o IP do box
como DNS, e ele responde `NXDOMAIN` para o que está nas listas e encaminha o resto para um
upstream (Cloudflare/Quad9). Diferente dos sinkholes comuns, bloqueia também pelo **IP/CIDR da
resposta** — útil contra CNAME cloaking e feeds de ameaça. **Não** é o gateway da casa.

## ✨ Recursos

- 🚫 **Bloqueio por domínio e por IP/CIDR** na resposta DNS, com allowlist tendo prioridade
- 📡 **Feeds de ameaça** (hosts / domínios / CIDR) com atualização diária e *shrink guard*
- 🖥️ **Painel web** leve para ver bloqueios, ranking, regras e feeds (porta `:8080`)
- 🪶 **Pegada mínima**: binário Go único, teto de 128 MB de RAM, sem desktop
- 🔒 **Local e privado**: autenticação no dispositivo, log só em memória, sem nuvem
- 📦 **Instalação em uma linha**, além de `.deb`, tarball e imagem Armbian para o RK3228A

## ⚠️ Antes de instalar: qual é a sua placa?

"MXQ Pro 4K 5G" é nome de **caixa**, não de placa: aparelhos iguais por fora saem com SoCs
diferentes (Rockchip, Allwinner, Amlogic), e cada um precisa da **imagem Armbian feita para a sua
placa**. Imagem errada pode não dar boot; gravada no eMMC sem backup, pode apagar o Android de
fábrica. **Abra o box e confira a placa e o SoC** ([como identificar](deploy/armbian/HARDWARE.md))
antes de baixar qualquer coisa.

> [!CAUTION]
> **Baixe só imagens oficiais do Armbian**, do site [armbian.com](https://www.armbian.com/download/)
> (ou do [GitHub oficial do projeto](https://github.com/armbian)). Uma imagem de sistema roda como
> root no seu box, dentro da sua rede: um build de terceiros pode trazer qualquer coisa, e ninguém o
> audita. O [fórum do Armbian](https://forum.armbian.com/) serve para tirar dúvidas e conferir se a
> sua placa é compatível; não baixe imagens de links avulsos.
>
> **Exceção deste projeto:** para a placa Allwinner H313 (`IK316Q`) **não havia imagem oficial** quando testei, e
> eu tive que usar um build de terceiro, por falta de opção. Ele está documentado só como registro
> do teste ([detalhes e cuidados](deploy/armbian/HARDWARE.md#allwinner-h313--placa-ik316q-emcp_v41)).
> Não é uma recomendação: se você seguir esse caminho, é por sua conta e risco.

Placas já testadas:

| Caixa | Placa | SoC | Arquitetura | Linux | Imagem |
|-------|-------|-----|-------------|-------|--------|
| MXQ Pro 4K 5G | `R329Q_V8.1` / `R29_5G_LP3 V3.0` | Rockchip RK3228A | armv7 | [Armbian RK322x](deploy/armbian/INSTALL.md) | ✅ oficial ([armbian.com](https://www.armbian.com/boards/rk322x-box)) |
| MXQ Pro 4K 5G | `IK316Q-EMCP_V4.1` | Allwinner H313 | arm64 | [build `mxqpro-h313`](deploy/armbian/HARDWARE.md#allwinner-h313--placa-ik316q-emcp_v41) | ⚠️ de terceiro (sem opção oficial) |

O TVBox Blocker roda em qualquer Linux com systemd; se o Armbian oficial funcionar na sua placa,
ele deve funcionar também.

## 🚀 Instalação

Com o Armbian rodando no box e o cabo de rede ligado, **uma linha no box**:

```sh
curl -fsSL https://raw.githubusercontent.com/andersonvalentim/tvbox-blocker/main/deploy/get.sh | sudo sh
```

Ela detecta a arquitetura, baixa a última [Release](https://github.com/andersonvalentim/tvbox-blocker/releases),
confere o SHA256, instala o `nftables` se faltar, libera a porta 53 (desliga o stub do
`systemd-resolved`) e sobe o serviço. Para atualizar, rode a mesma linha de novo.

Depois:

1. Teste do seu computador: `dig @IP_DO_BOX doubleclick.net` deve dar `NXDOMAIN`.
2. Abra `http://IP_DO_BOX:8080` (login **admin / admin**) e **troque a senha**.
3. Fixe o IP do box e, no DHCP do roteador, aponte o **DNS primário** para ele (secundário vazio).

➡️ **Do zero ao funcionando** (placa, Linux, rede, roteador): **[guia de replicação](docs/REPLICAR.md)**.

## 🧠 Como funciona

<a href="docs/arquitetura.drawio.png"><img src="docs/arquitetura.drawio.png" alt="Arquitetura do TVBox-Blocker: os aparelhos da LAN consultam o DNS do box na porta 53. O servidor DNS pergunta ao Filter Engine se o nome está bloqueado, usa o cache em RAM e encaminha o resto a 1.1.1.1 e 9.9.9.9, checando também o CNAME e o IP da resposta. O painel na porta 8080 grava regras e feeds no SQLite. O Updater de listas baixa os feeds, troca os índices do Filter Engine e sincroniza o nftables; um timer diário do systemd manda SIGHUP para recarregar." width="100%"></a>

1. Os aparelhos da LAN perguntam ao box (porta 53) o IP de cada site.
2. Se o nome está numa lista de bloqueio, o box responde `NXDOMAIN` (ou `0.0.0.0`) e o anúncio nem carrega.
3. Senão, ele usa o cache ou encaminha a `1.1.1.1` / `9.9.9.9`, e ainda bloqueia a resposta se o CNAME ou o IP cair numa regra.
4. As listas vêm de feeds públicos e das suas regras no painel (porta 8080); são baixadas ao ligar e atualizadas a cada 24 h sem derrubar o DNS.

O box só responde DNS — o tráfego de internet continua indo direto pelo roteador. O que o v1
**não** faz: DPI, VPN, resolvedor recursivo próprio, NAT, ser gateway. O diagrama é editável:
abra [`docs/arquitetura.drawio`](docs/arquitetura.drawio) (ou o próprio PNG) no [draw.io](https://app.diagrams.net).

<details>
<summary>⚙️ <b>Configuração</b> (<code>/etc/tvbox-blocker/config.yaml</code>)</summary>

```yaml
upstreams: ["1.1.1.1:53", "9.9.9.9:53"]   # para quem encaminhar
sink_mode: nxdomain                        # nxdomain | zero (0.0.0.0)
lists:
  refresh: 24h
  shrink_guard_pct: 50                      # aborta a troca se a lista encolher demais
  domain_feeds:
    - { name: stevenblack, url: "https://raw.githubusercontent.com/StevenBlack/hosts/master/hosts", format: hosts }
firewall: { enabled: true }                 # nftables local (tráfego do próprio box)
log: { record: blocked }                    # blocked = só recusas (barato) | all
```

Recarregar as listas sem reiniciar: `sudo systemctl reload tvbox-blocker`. Feeds e regras também pela UI.

</details>

<details>
<summary>🔌 <b>API</b> (<code>/api/*</code>, cookie de sessão; exceto <code>POST /api/login</code>)</summary>

| Método | Caminho | Uso |
|--------|---------|-----|
| POST | `/api/login` · `/api/logout` | sessão |
| POST | `/api/password` | troca de senha |
| GET | `/api/overview?since=` | status + bloqueios novos + ranking (um request) |
| GET | `/api/status` · `/api/stats` · `/api/log` | status, contadores, log |
| GET/POST/DELETE | `/api/lists`, `/api/lists/{allow,block,cidr}` | regras locais |
| GET/POST/DELETE | `/api/feeds` | feeds de ameaça |
| POST | `/api/reload` | rebaixa as feeds |

Arquivos em `data_dir`: `allow.txt`, `block.txt`, `block.cidr` + SQLite. `SIGHUP` recarrega listas.

</details>

<details>
<summary>🛠️ <b>Build do código-fonte</b> (Go ≥ 1.27)</summary>

```sh
go test ./...
make deploy HOST=usuario@IP_DO_BOX   # compila o código local e instala/atualiza no box por SSH
make release VERSION=1.0.0           # tarballs + .deb + checksums em dist/ (os .deb exigem nfpm; apaga o dist/)
# desenvolvimento local (portas altas, sem nft):
go run ./cmd/tvbox-blocker -config configs/config.dev.yaml
```

Releases são publicadas automaticamente (`.github/workflows/release.yml`) ao empurrar uma tag `v*`.

</details>

## 📚 Documentação

- **[Guia de replicação](docs/REPLICAR.md)** — do zero ao funcionando, passo a passo
- [Placas testadas / identificar o SoC](deploy/armbian/HARDWARE.md) · [Armbian no RK322x](deploy/armbian/INSTALL.md) · [Imagem Armbian pronta (RK3228A)](deploy/armbian-image/README.md)
- [Análise de segurança e desempenho](ANALISE.md)
- Armbian: [downloads](https://www.armbian.com/download/) · [documentação](https://docs.armbian.com/) · [fórum](https://forum.armbian.com/)

## Licença

MIT.
