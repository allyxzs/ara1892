<p align="center"><img src="assets/demo.gif" alt="ARA 1892 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1892 logo" width="120"></p>

# ARA 1892 — Rutas de Peregrinación y Patrimonio

**Senderos históricos piedra a piedra: etapas, subidas y noches — mapeados en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1892/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1892 agrupa etapas de senderos históricos en días de caminata a tu ritmo, suma distancia y desnivel, puntúa la dificultad de cada etapa por kilómetros más subida, marca etapas sin agua, encuentra la etapa más dura y suma el alojamiento al final de cada día frente a tu presupuesto.

- Panel oscuro premium con metáfora, paleta e interacción propias
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo offline determinista
- Gráfico SVG generado por el propio código, reproducible byte a byte

## Interfaz

![ARA 1892](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go 1.22+, solo biblioteca estándar)

```bash
./bin/ara1892 demo
./bin/ara1892 route exemplo/stages.json
./bin/ara1892 grafico assets/grafico.svg
./bin/ara1892 serve   # http://127.0.0.1:18920
make check
```

## Demo determinista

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

## Entrada de ejemplo

Datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente offline — mira [`exemplo/`](exemplo/).

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1892","porta":18920}` |
| GET | `/api/demo` | plan de la demo determinista en JSON |
| POST | `/api/route` | tu entrada JSON, con la misma forma que el ejemplo |

## Pruebas

`make check` — pruebas unitarias/de integración (incluyendo paridad de diccionarios EN/PT/ES y los tres README), demo, comando en el ejemplo y diff byte a byte del gráfico.

## Privacidad

Local-first: el servidor escucha solo en 127.0.0.1, sin cuenta, sin telemetría, sin CDN y sin llamadas de red externas. Tu entrada nunca sale de tu máquina.

## Límites honestos

El estado del sendero, los puntos de agua y la apertura de sitios históricos cambian con la estación y el clima; consulta a las autoridades oficiales antes de caminar. Las etapas de la demo son ficticias.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
