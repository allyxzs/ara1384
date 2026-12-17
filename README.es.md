<p align="center"><img src="assets/demo.gif" alt="ARA 1384 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1384 logo" width="120"></p>

# ARA 1384 — Taller de Genealogía Cultural

**Extiende el álbum familiar sobre la mesa de la memoria — ancestros, tradiciones, objetos e historias se convierten en proyectos culturales para crear.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1384/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1384 lee una genealogía cultural que aportas — personas por generación (0 = protagonista, 1 = padres, 2 = abuelos…), año de nacimiento, lugar, tradiciones, objetos e historias anotadas — y la convierte en trabajo creativo:

- Completitud por generación frente a los 2^generación ancestros esperados, en tarjetas polaroid sobre una mesa de la memoria coral
- Hilos culturales: portadores, generaciones y lugares de cada tradición, señalando tradiciones de un solo portador en riesgo de apagarse
- Puntaje de riqueza 0–100 que combina completitud, tradiciones, historias, objetos y lugares, más una lista honesta de vacíos
- Cinco ideas de proyecto guiadas por los datos — álbum de hilos, mapa de migración, archivo de voces, taller de rescate, exposición de la mesa de la memoria — cada una con puntaje y base en tus datos
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada, CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1384](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. (Go, solo biblioteca estándar)

```bash
./bin/ara1384 demo
./bin/ara1384 create exemplo/familia.json
./bin/ara1384 grafico assets/grafico.svg
./bin/ara1384 serve   # http://127.0.0.1:13840
make check
```

Añade `--lang pt` o `--lang es` a `demo`/`create` para el título en portugués o español.

## Demo determinista

```text
ARA 1384 — Taller de Genealogía Cultural (demo, 2026-12-17)
Almeida–Ribeiro (fictional) · 8 people · 4 generations · 83-year span · 4 places · richness 78/100
- thread bordado            3 carriers · 3 generations
- thread forro              1 carriers · 1 generations  [at risk: single carrier]
* [album 100] Album of threads: bordado across 3 generations — 3 carriers in Caruaru, Recife
* [audio 93] Voices archive: record Rosa Almeida — 12 stories already noted from Caruaru
* [rescue 88] Rescue workshop: teach forro to the next generation — single carrier — record and teach it before it fades
gaps: 4 · artifacts 8 · stories 48
```

## Ejemplo de entrada

Mira [`exemplo/familia.json`](exemplo/familia.json) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1384","porta":13840}` |
| GET | `/api/demo` | resumen determinista de la demo |
| POST | `/api/create` | crear desde `{"family":"...","people":[...]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Los datos de tu familia nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Es un taller local sobre datos que aportas. **No** comprueba la ascendencia y no sustituye archivos, registros civiles ni genealogistas profesionales; la completitud y la riqueza son invitaciones creativas, no prueba de linaje. Las historias familiares pueden involucrar a personas vivas: pide su consentimiento antes de publicar lo que crees.

## Licencia

MIT © 2026 allyxzs. Mira [LICENSE](LICENSE).
