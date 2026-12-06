# Análise de segurança e desempenho — TVBox Blocker

Revisão de todo o código (daemon Go, API/UI, deploy). Testes passam (`go test -race ./...`)
e `go vet` está limpo. Os três achados de segurança de maior impacto e os pontos de
desempenho abaixo foram **validados na prática** numa instância isolada (não no seu ambiente).

---

## Resumo executivo

A arquitetura é sólida e enxuta para o alvo (appliance DNS de LAN num RK3228A): daemon único,
índice de sufixos + CIDR, allowlist com prioridade, bcrypt, shrink-guard, recusa de prefixos
perigosos (`safety.go`), `NoNewPrivileges`, `ip_forward=0`, validação de feed HTML. O código é
limpo e bem testado.

Os problemas concentram-se em **duas frentes**:

1. **Segurança** — o painel de administração confia em dados que vêm de qualquer dispositivo da
   LAN (nomes de consulta DNS) e não limita o tamanho de requisições não autenticadas.
2. **Desempenho** — algumas escolhas de estrutura de dados e de fluxo de recarga não escalam para
   o tamanho real das feeds de ameaça, e ficam perto do teto de RAM de 128 MB do próprio projeto.

---

## 1. Segurança

### 🔴 ALTA — Stored XSS via nome de consulta DNS → sequestro do painel admin
`internal/dns/server.go` (log do qname cru) + `web/app.js` (`logRows`, `renderTop` usam `innerHTML`)

Qualquer aparelho da LAN que consiga mandar uma consulta DNS ao box controla o conteúdo do
`qname`. Esse nome é gravado cru no log em memória e devolvido cru em `/api/overview` e `/api/log`.
No front, `logRows()` e `renderTop()` montam HTML por concatenação e injetam com `innerHTML`, sem
escapar. Quando o admin abre o painel, o HTML do atacante executa no contexto da sessão autenticada.

**Confirmado:** uma consulta a um domínio com payload (`<img src onerror=...>`) foi injetada no DOM
do dashboard e o `onerror` **disparou** dentro da sessão logada. Na prática, um dispositivo sem
credenciais (uma TV, um IoT, um convidado no Wi-Fi) consegue trocar a senha do admin, liberar
domínios ou apagar regras — basta o admin abrir o painel.

**Correção:** escapar no cliente — construir as linhas com `textContent`/`createElement` em vez de
`innerHTML`, ou escapar `qname`, `client` e `detail` antes de interpolar. Como é appliance, vale
também um CSP restritivo (`default-src 'self'; script-src 'self'`) servido junto do HTML.

### 🔴 ALTA — DoS não autenticado por corpo de requisição sem limite
`internal/api/auth.go:78` (`json.NewDecoder(r.Body).Decode`) — e todos os handlers POST

`/api/login` roda **antes** da autenticação e lê o corpo inteiro sem `http.MaxBytesReader`. Um
único POST grande força o processo a alocar o corpo todo.

**Confirmado:** um POST de 50 MiB em `/api/login` levou o RSS de ~10 MB para **~289 MB** de pico.
A unit systemd tem `MemoryMax=128M`, então o cgroup mata o processo → `Restart=on-failure` religa →
o serviço fica em *flapping* e a LAN perde resolução de nomes. Sem credencial nenhuma.

**Correção:** `r.Body = http.MaxBytesReader(w, r.Body, 64<<10)` em todos os handlers (um middleware
resolve de uma vez). Isso casa com o modelo de RAM apertado do projeto.

### 🟠 MÉDIA — Painel em HTTP puro na LAN
`configs/config.example.yaml` (`api: 0.0.0.0:8080`)

Usuário/senha e o cookie de sessão trafegam em claro. Numa LAN doméstica o risco é menor, mas
qualquer dispositivo comprometido no mesmo segmento vê a credencial. O cookie não tem `Secure`
(coerente, pois não há TLS) — o ponto é a ausência de TLS, não a flag.

**Correção:** TLS com certificado autoassinado persistente (ou documentar explicitamente o risco e
restringir o bind da API a uma interface de confiança). Para um appliance, basta gerar o cert uma
vez e guardá-lo no `data_dir`.

### 🟠 MÉDIA — Open resolver se a porta 53 vazar para a WAN
`internal/dns/server.go` (`forward`) + bind `0.0.0.0:53`

O servidor encaminha recursivamente **qualquer** consulta de qualquer origem, sem rate-limit nem
restrição de rede de origem. Se o roteador expuser a UDP/53 do box à internet (redirecionamento
mal feito), ele vira vetor de amplificação DNS para DDoS de terceiros.

**Correção:** restringir atendimento a prefixos de LAN (ACL simples por `w.RemoteAddr()`), ou ao
menos um rate-limit por cliente. Documentar que a 53 nunca deve ser exposta à WAN.

### 🟡 BAIXA — Enumeração de usuário por timing
`internal/store/auth.go:32` (`Authenticate`)

Para usuário inexistente, o bcrypt não roda e a resposta volta ~10x mais rápida (medido: `admin`
≈ 0,08 s vs. inexistente ≈ 0,01 s). Vaza se um nome existe. Impacto pequeno (só existe `admin` por
padrão), mas é trivial de corrigir comparando contra um hash *dummy* quando o usuário não existe.

### 🟡 BAIXA — Sessões sem rate-limit e sem limpeza
`internal/store/auth.go`

Não há lockout nem backoff no login (o custo do bcrypt ajuda, mas não substitui um limite). Tokens
duram 7 dias e só são apagados quando acessados após expirar — sessões expiradas acumulam na tabela
`sessions`. Vale um `DELETE ... WHERE expires_at < now` periódico e um limite de tentativas por IP.

### 🟢 Observações positivas
- `filter/safety.go` recusa rota default, loopback, multicast, link-local e privados — evita
  blackhole da própria LAN por uma feed envenenada. Bom.
- Shrink-guard contra feed truncada; recusa de conteúdo HTML; `LimitReader(32<<20)` no download.
- bcrypt com custo padrão; cookie `HttpOnly` + `SameSite=Lax`; `NoNewPrivileges`, capabilities
  mínimas, `ip_forward=0`.

---

## 2. Desempenho

Medições feitas com os pacotes reais (`internal/filter`) no scratchpad. O alvo real é um
Cortex-A7 (RK3228A), bem mais lento que a máquina de medição — os números x86 abaixo são **piso**;
no box os efeitos são maiores.

### 🔴 CRÍTICO — Busca de IP é O(n) linear, e roda por registro de cada resposta
`internal/filter/ip.go:45` (`Contains` varre `blocked` e `allowed` em laço)

`responseBlocked()` chama `ShouldBlockIP` para **cada A/AAAA de cada resposta encaminhada**, e
`Contains` percorre a lista inteira de prefixos a cada chamada.

| prefixos CIDR | linear (atual) | busca binária em faixas ordenadas |
|---|---|---|
| 1 000  | 8,1 µs  | 17 ns |
| 10 000 | 82 µs   | 21 ns |
| 50 000 | **419 µs** | 24 ns |

Feeds de IP de ameaça (ex.: Spamhaus DROP, FireHOL) têm dezenas de milhares de faixas. A 50k
prefixos são 419 µs por IP **no x86** — no A7 isso vira ordem de milissegundos por resposta,
multiplicado pelo nº de registros. Latência de DNS visível.

**Correção:** guardar os prefixos como faixas `[lo, hi]` em `uint32`/`uint128`, ordenadas e
mescladas na recarga, e consultar com `sort.Search` (busca binária). ~24 ns constante,
independentemente do tamanho. (É o que o nftables já faz com `flags interval`; o caminho em Go é
que ficou linear.)

### 🔴 CRÍTICO (design) — Cada edição de regra na UI re-baixa TODAS as feeds
`internal/api/server.go:204,230` (`mutate` chama `Updater.Reload()`) → `internal/lists/updater.go:93`

`Reload()` refaz tudo: lê o store, lê os arquivos locais **e faz HTTP GET de todas as feeds
habilitadas**, de forma síncrona dentro do handler HTTP. Ou seja, clicar em "bloquear um domínio"
ou "liberar" uma linha do log dispara o download e o parse da StevenBlack (~5 MB) e de qualquer
outra feed, e reconstrói o índice inteiro — a cada clique. No box, sobre a conexão doméstica, são
vários segundos com o handler bloqueado por uma operação local trivial.

**Correção:** separar os dois caminhos. Edição de regra local deve só reconstruir a partir do
store + arquivos + **cache das feeds já baixadas** (sem rede). Só `/api/reload` e o timer diário
devem tocar a rede. Guardar o conteúdo bruto das feeds em disco e re-parsear a partir dele.

### 🟠 ALTO — `map[string]struct{}` gasta 47–56 B/domínio (perto do teto de 128 MB)
`internal/filter/domain.go:11`

| domínios | texto bruto | map atual | blob ordenado |
|---|---|---|---|
| 100 000 | 1,7 MiB | 3,4 MiB (35 B/dom) | 0,9 MiB (10 B/dom) |
| 300 000 | 5,2 MiB | 13,3 MiB (47 B/dom) | 3,0 MiB (11 B/dom) |
| 1 000 000 | 17,3 MiB | 53,3 MiB (56 B/dom) | 8,3 MiB (9 B/dom) |

Com StevenBlack (~150k) + algumas feeds de malware passa fácil de 300k domínios → ~15 MB só de
índice, mais o pico transitório da recarga (constrói o índice novo antes de trocar o antigo — os
dois coexistem). Isso num cgroup de 128 MB.

**Correção:** domínios invertidos (`com.example.ads`), concatenados num único `[]byte` ordenado,
com busca binária por sufixo. ~5x menos memória, sem overhead de bucket de map e com muito menos
pressão de GC. Reduz também o pico da recarga.

### 🟠 MÉDIO — Cache de DNS faz *flush* total ao encher (não é LRU)
`internal/dns/cache.go:68` (`if len(c.items) >= c.max { c.items = make(...) }`)

Ao atingir `max_entries`, o cache inteiro é descartado de uma vez. A cada vez que enche, há um
*cliff*: todas as consultas voltam a ir ao upstream juntas. Num A7 e numa conexão doméstica isso é
um pico de latência periódico perceptível.

**Correção:** eviction incremental (LRU simples, ou remover só N entradas mais antigas / expiradas).
Além disso o cache guarda `msg.Copy()` na escrita **e** na leitura (duas cópias por consulta
encaminhada) — dá para servir cópia só na leitura.

### 🟡 MÉDIO — `forward()` abre socket novo por consulta, upstreams em série
`internal/dns/server.go:195`

Cada consulta cria um `mdns.Client` novo (novo socket UDP, sem reuso) e tenta os upstreams em
sequência — só vai ao segundo depois do timeout do primeiro (até 3 s de espera se o primário cai).

**Correção:** reaproveitar um cliente/conn, e disparar os upstreams em paralelo pegando a primeira
resposta (estratégia "first-win"), com timeout curto. Melhora latência de cache-miss e resiliência.

### 🟡 BAIXO — `/api/overview` varre o ring log várias vezes por poll de 2 s
`internal/api/server.go:89,101,93`

A UI chama `/api/overview` a cada 2 s (`web/app.js:395`). Cada chamada faz `Log.After(since,100)`,
de novo `Log.After(0,200)` só para contar clientes, e `Top(8)` — e cada `After` copia o ring
inteiro (`snapshot(r.cap)`). São 2 cópias do buffer de 1000 a cada 2 s, por cliente aberto.

**Correção:** um único `snapshot` por request, derivar blocked/clients/top da mesma passagem;
manter a contagem de clientes distintos incrementalmente no `Record`.

### Correção (bugs sutis ligados a desempenho)
- **Shrink-guard aborta silenciosamente a troca durante edição interativa.** Como cada edição
  chama `Reload()` com rede, se uma feed falhar nesse instante o `total` cai, o guard dispara,
  `Reload` retorna `Aborted` **sem erro**, e o handler responde `{"ok":true}`. O usuário vê sucesso
  mas a regra nova não entrou. Resolve-se junto com o item do reload (regra local nunca passa por
  rede nem por guard).
- **Chave de cache não normaliza caixa** (`cache.go:41`): `Example.com` e `example.com` viram
  entradas distintas — desperdício e inconsistência. Normalizar para minúsculas na chave.

---

## 3. Projetos similares

Já existem vários sinkholes DNS maduros; o diferencial deste projeto é **bloquear pelo IP/CIDR
resolvido na resposta** (contra feeds de ameaça), além do domínio — isso é incomum nos mainstream.

- **[Pi-hole](https://github.com/pi-hole/pi-hole)** — o mais popular. Bloqueia por domínio e tem
  *CNAME deep inspection*, mas **não** bloqueia pelo IP/CIDR resolvido. Mais pesado (PHP + dnsmasq
  + lighttpd); feito para Raspberry Pi, não para 128 MB de RAM.
- **[AdGuard Home](https://github.com/AdguardTeam/AdGuardHome)** — Go, binário único, UI rica,
  DoH/DoT nativo, builds ARMv7 32-bit oficiais. Filtragem é centrada em domínio; bloqueio por IP
  da resposta não é recurso central. Consome mais RAM que o seu alvo.
- **[blocky](https://github.com/0xERR0R/blocky)** — o vizinho mais próximo em filosofia: proxy DNS
  em Go, pegada pequena, config YAML, foco em simplicidade. Também é centrado em domínio, sem a
  camada de IP/CIDR + nftables local.
- **[Technitium DNS](https://github.com/TechnitiumSoftware/DnsServer)** — servidor completo
  (recursivo, DoH/DoT, zonas). Mais capaz e mais pesado; outra categoria.
- **[CoreDNS](https://github.com/coredns/coredns)** + plugins — blocos para montar algo próprio;
  não é um produto de bloqueio pronto.

**Conclusão:** não "reinventa a roda" — a combinação *bloqueio por IP resolvido contra feeds de
CIDR* + *nftables local* + *imagem Armbian mínima para um RK3228A específico* é um nicho que os
mainstream não cobrem. Para só bloquear anúncios por domínio num dispositivo com mais folga de RAM,
**blocky** ou **AdGuard Home** entregam pronto. Recomendo confirmar na doc atual de cada um a
situação do bloqueio por IP da resposta antes de descartá-los, caso esse recurso deixe de ser
requisito.

---

## Prioridades sugeridas

**Rápidas e de alto retorno**
1. Escapar saída no front (`textContent`) + CSP → mata o XSS. *(segurança alta)*
2. `http.MaxBytesReader` em todos os POSTs → mata o DoS de memória. *(segurança alta)*
3. Separar edição de regra local do download de feeds (sem rede no clique). *(desempenho + bug do guard)*

**Estruturais (quando sobrar fôlego)**
4. IP: faixas ordenadas + busca binária. *(latência de DNS)*
5. Domínios: blob invertido ordenado em vez de map. *(RAM, ~5x)*
6. Cache LRU incremental + chave normalizada; upstreams em paralelo.

**Higiene**
7. Hash dummy no login (timing), limpeza de sessões expiradas, rate-limit, ACL de origem na :53, TLS no painel.
