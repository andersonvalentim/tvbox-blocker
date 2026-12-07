<div align="center">

<img src="docs/logo.png" alt="TVBox Blocker — sinkhole DNS para a LAN" width="460">

**Bloqueador de anúncios e trackers para a rede toda — rodando num TV box barato.**

Servidor DNS que recusa anúncios, rastreadores e malware por **domínio** _e_ por **IP/CIDR**,
feito para um MXQ Pro 5G (Rockchip RK3228A) aposentado. Um binário, &lt;128 MB de RAM.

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
- 📦 **Pacotes prontos** (`.deb`/tarball) e imagem Armbian para o RK3228A

## 🚀 Instalação rápida

No box, com os [pacotes prontos](https://github.com/andersonvalentim/tvbox-blocker/releases) — sem Go, sem compilar:

```sh
ver=1.0.0; arch=armhf   # armhf (RK3228A) · arm64 · amd64
curl -fLO https://github.com/andersonvalentim/tvbox-blocker/releases/download/v${ver}/tvbox-blocker_${ver}_${arch}.deb
sudo apt install -y ./tvbox-blocker_${ver}_${arch}.deb
```

Depois, no DHCP do roteador, aponte o **DNS primário** para o IP do box (secundário vazio) e abra
`http://IP_DO_BOX:8080` (login padrão **admin / admin** — troque a senha).

➡️ **Do zero ao funcionando** (hardware, Linux, roteador, verificação): **[guia de replicação](docs/REPLICAR.md)**.

## 🧠 Como funciona

```
                      consulta DNS                encaminha o que não é bloqueado
  [ TV, celular ]  ───────────────▶  [ TV Box ]  ──────────────────▶  [ 1.1.1.1 / 9.9.9.9 ]
     da LAN         ◀───────────────  :53 DNS     ◀──────────────────
                   resposta real ou   :8080 web
                   NXDOMAIN (bloqueio)

  tráfego HTTP/HTTPS normal segue direto:  [ TV ] ──▶ [ roteador ] ──▶ internet
```

O box só responde DNS — o tráfego de internet continua indo direto pelo roteador. O que o v1
**não** faz: DPI, VPN, resolvedor recursivo próprio, NAT, ser gateway.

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

Recarregar sem reiniciar: `systemctl kill -s HUP tvbox-blocker`. Feeds e regras também pela UI.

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
make release VERSION=1.0.0     # tarballs + .deb + checksums em dist/ (os .deb exigem nfpm)
# desenvolvimento local (portas altas, sem nft):
go run ./cmd/tvbox-blocker -config configs/config.dev.yaml
```

Releases são publicadas automaticamente (`.github/workflows/release.yml`) ao empurrar uma tag `v*`.

</details>

## 📚 Documentação

- **[Guia de replicação](docs/REPLICAR.md)** — do zero ao funcionando, passo a passo
- [Hardware / identificar o SoC](deploy/armbian/HARDWARE.md) · [Instalar o Linux](deploy/armbian/INSTALL.md) · [Imagem Armbian pronta](deploy/armbian-image/README.md)
- [Análise de segurança e desempenho](ANALISE.md)

## Licença

MIT.
