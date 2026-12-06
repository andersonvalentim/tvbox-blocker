---
name: "TVBox Blocker"
description: "Appliance de rede doméstica escuro, denso e calmo para administração DNS em LAN."
---

## Overview

TVBox Blocker é um painel operacional de rede doméstica projetado para uso rápido à noite, na sala, diretamente pelo navegador em rede local. A interface assume o caráter de um appliance enxuto: superfícies escuras de baixo brilho para não ofuscar o ambiente, tipografia de produto limpa para rótulos e ações, e monoespaçada tabular para IPs, domínios e horários.

O tom visual é denso, direto e calmo — sem cartões de métricas gigantes, sem ilustrações decorativas, sem estética neon cyber e sem verde corporativo de segurança. O destaque cromático é reservado exclusivamente ao estado de operação (`online`) e à ação primária.

## Colors

A paleta parte de um azul-ardósia contido (`#4E7B9E`) sobre superfícies neutras profundas (`#111416` a `#282A2D`), evitando preto puro para impedir halação de texto claro no escuro. O estado `online` usa um verde-mineral discreto apenas no indicador da pill de status.

- **Primary:** Azul-ardósia para ações primárias (`gravar`) e estado ativo de navegação.
- **Status Online:** Verde-mineral contido (`#5B9A7D`) usado exclusivamente no ponto de estado `online · nxdomain`.
- **Surfaces:** Camadas tonais neutras em grafite frio para separar cabeçalho, tabela e painel lateral sem sombras pesadas.

```yaml
colors:
  status-online: "#5B9A7D"
  on-status-online: "#0B1F16"
  status-online-container: "#182821"
  on-status-online-container: "#9FD4BA"
  light:
    primary: "#346284"
    on-primary: "#FFFFFF"
    primary-container: "#4E7B9E"
    on-primary-container: "#FFFFFF"
    secondary: "#50606F"
    on-secondary: "#FFFFFF"
    secondary-container: "#D3E4F6"
    on-secondary-container: "#566675"
    tertiary: "#7E561E"
    on-tertiary: "#FFFFFF"
    tertiary-container: "#9A6E34"
    on-tertiary-container: "#FFFFFF"
    error: "#BA1A1A"
    on-error: "#FFFFFF"
    error-container: "#FFDAD6"
    on-error-container: "#93000A"
    background: "#F9F9FC"
    on-background: "#1A1C1E"
    surface: "#F9F9FC"
    surface-dim: "#D9DADD"
    surface-bright: "#F9F9FC"
    surface-container-lowest: "#FFFFFF"
    surface-container-low: "#F3F3F6"
    surface-container: "#EDEEF1"
    surface-container-high: "#E8E8EB"
    surface-container-highest: "#E2E2E5"
    on-surface: "#1A1C1E"
    surface-variant: "#DDE3EA"
    on-surface-variant: "#41474D"
    outline: "#72787E"
    outline-variant: "#C1C7CE"
    inverse-surface: "#2E3133"
    inverse-on-surface: "#F0F0F3"
    inverse-primary: "#9ECCF2"
  dark:
    primary: "#9ECCF2"
    on-primary: "#00344F"
    primary-container: "#4E7B9E"
    on-primary-container: "#FFFFFF"
    secondary: "#B8C8D9"
    on-secondary: "#22323F"
    secondary-container: "#3B4B59"
    on-secondary-container: "#AABACB"
    tertiary: "#F3BD7B"
    on-tertiary: "#462A00"
    tertiary-container: "#9A6E34"
    on-tertiary-container: "#FFFFFF"
    error: "#FFB4AB"
    on-error: "#690005"
    error-container: "#93000A"
    on-error-container: "#FFDAD6"
    background: "#111416"
    on-background: "#E2E2E5"
    surface: "#111416"
    surface-dim: "#111416"
    surface-bright: "#37393C"
    surface-container-lowest: "#0C0E11"
    surface-container-low: "#1A1C1E"
    surface-container: "#1E2022"
    surface-container-high: "#282A2D"
    surface-container-highest: "#333537"
    on-surface: "#E2E2E5"
    surface-variant: "#41474D"
    on-surface-variant: "#C1C7CE"
    outline: "#8B9198"
    outline-variant: "#41474D"
    inverse-surface: "#E2E2E5"
    inverse-on-surface: "#2E3133"
    inverse-primary: "#346384"
```

## Typography

O sistema combina **Mona Sans** para títulos e cabeçalhos de seção, **Commissioner** para rótulos, abas, botões e textos auxiliares, e **Fragment Mono** com dígitos tabulares para endereços IP, domínios, horários e contagens de ranking.

```yaml
typography:
  headline-md:
    fontFamily: "Mona Sans"
    fontSize: 20px
    fontWeight: 600
    lineHeight: 26px
    letterSpacing: -0.2px
  title-md:
    fontFamily: "Mona Sans"
    fontSize: 15px
    fontWeight: 600
    lineHeight: 20px
    letterSpacing: -0.1px
  title-sm:
    fontFamily: "Commissioner"
    fontSize: 13px
    fontWeight: 600
    lineHeight: 18px
    letterSpacing: 0px
  body-md:
    fontFamily: "Commissioner"
    fontSize: 14px
    fontWeight: 400
    lineHeight: 20px
    letterSpacing: 0px
  body-sm:
    fontFamily: "Commissioner"
    fontSize: 12px
    fontWeight: 400
    lineHeight: 16px
    letterSpacing: 0px
  label-lg:
    fontFamily: "Commissioner"
    fontSize: 13px
    fontWeight: 500
    lineHeight: 18px
    letterSpacing: 0px
  label-md:
    fontFamily: "Commissioner"
    fontSize: 12px
    fontWeight: 500
    lineHeight: 16px
    letterSpacing: 0px
  label-sm:
    fontFamily: "Commissioner"
    fontSize: 11px
    fontWeight: 500
    lineHeight: 14px
    letterSpacing: 0.2px
  mono-md:
    fontFamily: "Fragment Mono"
    fontSize: 13px
    fontWeight: 400
    lineHeight: 18px
    letterSpacing: 0px
  mono-sm:
    fontFamily: "Fragment Mono"
    fontSize: 12px
    fontWeight: 400
    lineHeight: 16px
    letterSpacing: 0px
```

## Layout & Spacing

Em desktop (1440px), o painel usa largura máxima contida (`1280px` centralizado com respiro lateral) e grade assimétrica de 12 colunas: na tela principal, a tabela de consultas ocupa 8–9 colunas e o ranking lateral ocupa 3–4 colunas estreitas; na tela de regras, o formulário fica à esquerda e a lista de regras locais à direita. Em mobile, as colunas empilham em coluna única com as abas no topo. O ritmo segue base estrita de `4px` e `8px` para manter linhas de tabela compactas e escaneáveis.

```yaml
spacing:
  gutter-xs: 4px
  gutter-sm: 8px
  gutter-md: 16px
  gutter-lg: 24px
  gutter-xl: 32px
  section: 24px
  page-margin: 32px
```

## Elevation & Depth

A hierarquia visual usa **camadas tonais** (`surface` → `surface-container-low` → `surface-container`) combinadas com **bordas discretas de 1px** (`outline-variant`) para delimitar tabelas, campos e painéis. Não utiliza sombras difusas, glassmorphism ou `backdrop-blur`.

## Shapes

Cantos discretos e utilitários (`4px` a `8px`) compatíveis com uma ferramenta técnica de rede; pills reservadas apenas para o indicador de estado `online · nxdomain`.

```yaml
rounded:
  sm: 4px
  DEFAULT: 6px
  md: 8px
  lg: 10px
  full: 9999px
```

## Motion & Micro-interaction

Transições curtas e secas de cor e opacidade (`100ms` a `150ms`) para hover em linhas de tabela, botões e troca de abas. Nenhuma animação contínua ou decorativa; respeita `prefers-reduced-motion`.

```yaml
motion:
  state-change:
    duration: 120ms
    delay: 0ms
    timingFunction: ease-out
  surface-enter:
    duration: 180ms
    delay: 0ms
    timingFunction: cubic-bezier(0.2, 0, 0, 1)
```

## Voice & Content Strategy

Texto em **português do Brasil**, direto, operacional e sem jargão de marketing.

- **Tom:** Técnico, objetivo e calmo. Explica o comportamento real do DNS sem alarmismo ("Allowlist vence a blocklist. Prefixos privados e rota default são recusados.").
- **Capitalização:** Sentence case em títulos de seção, colunas, botões e hints (`Consultas bloqueadas`, `Mais bloqueados`, `liberar`, `gravar`, `atualizar feeds agora`).
- **Ações:** Verbos curtos no infinitivo (`liberar`, `gravar`, `remover`, `atualizar feeds agora`).
- **Dados:** Números com separador de milhar por espaço (`1 402`, `184 320`) e horários em 24h (`19:17`) com `tabular-nums`.
- **Estados vazios:** Frases curtas e factuais sem ilustrações (`Nada bloqueado ainda.`, `nenhuma regra local`).

## Components

Component implementations live as individual HTML sticker sheet files in
`components/`. Each file contains the canonical, styled HTML components with
`<!-- COMPONENT: name -->` comment markers. Read each file before use.

- **Badge** → `@components/badge.html` — `badge-numeric`, `badge-dot`
- **Button** → `@components/button.html` — `button-primary`, `button-icon`, `button-with-icon`
- **Input Field** → `@components/input-field.html` — `input-field-text`, `input-field-icon`
- **Table** → `@components/table.html` — `table-standard`, `table-interactive`, `table-selectable`
- **Tabs** → `@components/tabs.html` — `tabs-horizontal`, `tabs-with-icon`
