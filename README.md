# TVBox Blocker

Servidor DNS da LAN para o **MXQ Pro 5G** (Rockchip RK3228A). Bloqueia anúncios e trackers por **domínio** e por **IP/CIDR** nas respostas DNS. Não é o roteador da casa.

O box entra com IP estático no Ethernet. O DHCP do roteador aponta o DNS para ele.

> **Primeira vez? Siga o [guia de replicação passo a passo](docs/REPLICAR.md)** — do zero ao
> funcionando: hardware, instalação, roteador e verificação. O restante deste README é a
> referência técnica (arquitetura, build e API).

## O que este repositório contém

- Daemon Go único (`tvbox-blocker`): DNS `:53`, API/UI `:8080`
- Índice de sufixos de domínio + CIDR, allowlist com prioridade
- Atualizador de feeds (hosts / domínio / CIDR) com *shrink guard*
- nftables **local** (tráfego do próprio box). Bloqueio de IP da casa inteira acontece na **reescrita da resposta DNS**
- Pacote systemd + cross-compile ARMv7

O que o v1 **não** faz: DPI, VPN, Unbound recursivo, NAT, ser gateway.

## Hardware e Linux

Passo a passo completo e guiado em [docs/REPLICAR.md](docs/REPLICAR.md). Em resumo:

1. Confirme o SoC: [deploy/armbian/HARDWARE.md](deploy/armbian/HARDWARE.md)
2. Imagem mínima só para este projeto: [deploy/armbian-image/README.md](deploy/armbian-image/README.md) (`./compile.sh tvbox-blocker`)
3. Sem build do kernel: Armbian CLI genérico em [deploy/armbian/INSTALL.md](deploy/armbian/INSTALL.md) + `deploy/armbian/install.sh`
4. IP estático no cabo; Wi-Fi desligado

RK3228A é **32-bit** (`armv7l`). Use `dist/tvbox-blocker-linux-armv7`.

## Instalação

Para a maioria dos casos, use os **pacotes prontos** em
[Releases](https://github.com/c1r1l0x/tvbox-blocker/releases) (`.deb` ou tarball)
— sem Go, sem compilar. Passo a passo em [docs/REPLICAR.md](docs/REPLICAR.md) §6.

## Build (do código-fonte)

Na máquina de desenvolvimento:

```sh
go test ./...
sh deploy/crosscompile.sh         # binários crus em dist/
make release VERSION=1.0.0        # ou: tarballs + .deb + checksums em dist/ (os .deb exigem nfpm)
```

Para instalar a partir da árvore do repositório, copie-a para o box e, como root:

```sh
sh deploy/armbian/install.sh
```

Releases são publicadas automaticamente (`.github/workflows/release.yml`) ao
empurrar uma tag `v*`.

Desenvolvimento local (portas altas, sem nft):

```sh
mkdir -p data
go run ./cmd/tvbox-blocker -config configs/config.dev.yaml
dig @127.0.0.1 -p 53553 example.com
open http://127.0.0.1:8080
```

## Roteador (DHCP)

No DHCP do roteador:

- DNS primário = IP estático do box (ex.: `192.168.1.53`)
- DNS secundário = **vazio**. Um segundo resolvedor (8.8.8.8 etc.) vaza anúncios
- Não defina o box como gateway / default route

## Checklist DoH / Private DNS

Clientes com DNS-over-HTTPS **não passam** pelo sinkhole.

- Android: Configurações → Rede → DNS privado → **Desligado**
- iOS: sem perfil DoH; DNS automático via DHCP
- Firefox / Chrome: desligar “DNS over HTTPS” / “Secure DNS”
- Se o roteador permitir, redirecione UDP/TCP 53 da LAN para o IP do box

IPv6: o daemon responde AAAA. Se a LAN anunciar outro DNS IPv6, os clientes furam o bloqueio — anuncie só o box, ou desligue DNS IPv6 no roteador.

## Verificação

No box ou em um cliente da LAN:

```sh
dig @IP_DO_BOX doubleclick.net        # NXDOMAIN (lista StevenBlack)
dig @IP_DO_BOX example.com            # resposta real
curl -s http://IP_DO_BOX:8080/api/status
```

Administração: `http://IP_DO_BOX:8080`. Login padrão **admin / admin** — troque a senha na tela **conta**. Mostra as consultas DNS recusadas (não captura pacotes da LAN — isso saturaria o RK3228A). Log só em memória; por omissão não registra tráfego permitido. Feeds de ameaças (hosts / domains / CIDR) entram pela aba **Feeds**.

Teto de RAM: a unit systemd tem `MemoryMax=128M`. Confira com `ps -o rss= -C tvbox-blocker` (valor em kB).

Queda do box: se o roteador não tiver DNS de fallback, a internet para de resolver nomes. Isso é consciente. Fallback vazaria ads.

## API

A API `/api/*` (exceto `POST /api/login`) exige cookie de sessão.

| Método | Caminho | Uso |
|--------|---------|-----|
| POST | `/api/login` | `{"username":"admin","password":"admin"}` |
| POST | `/api/logout` | encerra sessão |
| GET | `/api/me` | usuário autenticado |
| POST | `/api/password` | `{"current":"…","next":"…"}` |
| GET | `/api/status` | uptime, listen, snapshot |
| GET | `/api/stats` | contadores |
| GET | `/api/overview?since=` | status + bloqueios novos + top (um request) |
| GET | `/api/log` | últimas recusas (`?action=all` inclui encaminhadas, se `log.record: all`) |
| GET | `/api/lists` | regras locais |
| POST | `/api/lists/allow` | `{"name":"cdn.exemplo.com"}` |
| POST | `/api/lists/block` | `{"name":"ads.exemplo.com"}` |
| POST | `/api/lists/cidr` | `{"cidr":"203.0.113.0/24"}` |
| DELETE | `/api/lists/block?name=` | remove domínio |
| GET | `/api/feeds` | feeds de ameaças |
| POST | `/api/feeds` | `{"name","url","format","category"}` — format: hosts \| domains \| cidr |
| DELETE | `/api/feeds?id=` | remove feed |
| POST | `/api/reload` | baixa feeds de novo |

Arquivos em `data_dir`: `allow.txt`, `block.txt`, `block.cidr`, além do SQLite.

SIGHUP no processo também recarrega as listas.
