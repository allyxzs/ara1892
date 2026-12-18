<p align="center"><img src="assets/demo.gif" alt="ARA 1892 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1892 logo" width="120"></p>

# ARA 1892 — Rotas de Peregrinação e Patrimônio

**Trilhas históricas pedra a pedra: etapas, subidas e noites — mapeadas na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1892/actions/workflows/ci.yml/badge.svg)

## O que faz

ARA 1892 agrupa etapas de trilhas históricas em dias de caminhada no seu ritmo, soma distância e ganho de elevação, pontua a dificuldade de cada etapa por quilômetros mais subida, sinaliza etapas sem água, encontra a etapa mais dura e soma a hospedagem no fim de cada dia contra o seu orçamento.

- Dashboard escuro premium com metáfora, paleta e interação próprias
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo offline determinística
- Gráfico SVG gerado pelo próprio código, reproduzível byte a byte

## Interface

![ARA 1892](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go 1.22+, só biblioteca padrão)

```bash
./bin/ara1892 demo
./bin/ara1892 route exemplo/stages.json
./bin/ara1892 grafico assets/grafico.svg
./bin/ara1892 serve   # http://127.0.0.1:18920
make check
```

## Demo determinística

```text
ARA 1892 — Pilgrimage and Heritage Routes (demo, 2026-12-18)
- day 1 Old Mill Bridge         18.0 km · difficulty  20.4 · lodging  55.00
- day 2 Stone Chapel            22.0 km · difficulty  26.1 · lodging  60.00
- day 3 Pine Ridge Pass         26.0 km · difficulty  33.8 · lodging  48.00
- day 4 River Ford Village      15.0 km · difficulty  16.8 · lodging  52.00
- day 5 Abbey of the Bells      20.0 km · difficulty  23.5 · lodging  65.00
- day 6 Summit Sanctuary        12.0 km · difficulty  18.2 · lodging   0.00
6 stages · 6 walking days · 113.0 km · 2580 m climb · lodging 280.00 · hardest Pine Ridge Pass
```

## Entrada de exemplo

Dados fictícios e fixos (data de referência 2026-12-18), totalmente offline — veja [`exemplo/`](exemplo/).

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1892","porta":18920}` |
| GET | `/api/demo` | plano da demo determinística em JSON |
| POST | `/api/route` | sua entrada JSON, no mesmo formato do exemplo |

## Testes

`make check` — testes unitários/de integração (incluindo paridade dos dicionários EN/PT/ES e os três READMEs), demo, comando no exemplo e diff byte a byte do gráfico.

## Privacidade

Local-first: o servidor escuta só em 127.0.0.1, sem conta, sem telemetria, sem CDN e sem chamada de rede externa. Sua entrada nunca sai da sua máquina.

## Limites honestos

Condições da trilha, pontos de água e abertura de sítios históricos mudam com estação e clima; consulte as autoridades oficiais da trilha antes de caminhar. As etapas da demo são fictícias.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
