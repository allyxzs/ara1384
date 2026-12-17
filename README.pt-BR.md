<p align="center"><img src="assets/demo.gif" alt="ARA 1384 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1384 logo" width="120"></p>

# ARA 1384 — Ateliê de Genealogia Cultural

**Espalhe o álbum da família sobre a mesa de memória — ancestrais, tradições, objetos e histórias viram projetos culturais para criar.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1384/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1384 lê uma genealogia cultural que você fornece — pessoas por geração (0 = protagonista, 1 = pais, 2 = avós…), ano de nascimento, lugar, tradições, objetos e histórias anotadas — e transforma em trabalho criativo:

- Completude por geração contra os 2^geração ancestrais esperados, em cartões polaroid sobre uma mesa de memória coral
- Fios culturais: portadores, gerações e lugares de cada tradição, sinalizando tradições de um só portador em risco de se apagar
- Placar de riqueza 0–100 combinando completude, tradições, histórias, objetos e lugares, mais uma lista honesta de lacunas
- Cinco ideias de projeto guiadas pelos dados — álbum de fios, mapa de migração, arquivo de vozes, oficina de resgate, exposição da mesa de memória — cada uma com placar e base nos seus dados
- Interface trilíngue EN (padrão) / PT / ES com preferência salva, CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1384](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. (Go, só biblioteca padrão)

```bash
./bin/ara1384 demo
./bin/ara1384 create exemplo/familia.json
./bin/ara1384 grafico assets/grafico.svg
./bin/ara1384 serve   # http://127.0.0.1:13840
make check
```

Adicione `--lang pt` ou `--lang es` a `demo`/`create` para o título em português ou espanhol.

## Demo determinística

```text
ARA 1384 — Ateliê de Genealogia Cultural (demo, 2026-12-17)
Almeida–Ribeiro (fictional) · 8 people · 4 generations · 83-year span · 4 places · richness 78/100
- thread bordado            3 carriers · 3 generations
- thread forro              1 carriers · 1 generations  [at risk: single carrier]
* [album 100] Album of threads: bordado across 3 generations — 3 carriers in Caruaru, Recife
* [audio 93] Voices archive: record Rosa Almeida — 12 stories already noted from Caruaru
* [rescue 88] Rescue workshop: teach forro to the next generation — single carrier — record and teach it before it fades
gaps: 4 · artifacts 8 · stories 48
```

## Exemplo de entrada

Veja [`exemplo/familia.json`](exemplo/familia.json) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1384","porta":13840}` |
| GET | `/api/demo` | resumo determinístico da demo |
| POST | `/api/create` | criar a partir de `{"family":"...","people":[...]}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Os dados da sua família nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

É um ateliê local sobre dados que você fornece. Ele **não** comprova ancestralidade e não substitui arquivos, cartórios ou genealogistas profissionais; completude e riqueza são convites criativos, não prova de linhagem. Histórias de família podem envolver pessoas vivas — peça consentimento antes de publicar o que criar.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
