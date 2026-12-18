# ARA 1764 — Archery Score Lab

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![Demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1764 logo" width="96">

**Score the ends, read the group and move the sight with evidence.**

## What it does

Archery ends, grouping and sight marks lab. Score the ends, read the group and move the sight with evidence.
Interface: target face rings — dark premium dashboard, accent `#a78bfa`, fully trilingual (English by default, Português, Español).

## Offline demo (real output)

```console
$ ./bin/ara1764 demo
ARA 1764 — Archery Score Lab (demo, 2026-12-18)
70 m, 2 ends of 6 arrows
end 1: 56 points (avg 9.33)
end 2: 55 points (avg 9.17)
total 111/120 | average 9.25 | X count 2 | group radius 2.7 cm
group centre dx +2.2 cm, dy +0.1 cm | consistency 83/100
Shoot only at a proper range; sight moves are estimates from logged arrows.
```

Example input: [`exemplo/ends.json`](exemplo/ends.json)

```console
$ ./bin/ara1764 score exemplo/ends.json
$ ./bin/ara1764 grafico assets/grafico.svg
$ ./bin/ara1764 serve   # http://127.0.0.1:17640/
```

## Interface

![Interface](assets/print.png)

## Chart

![Chart](assets/grafico.svg)

## How to run

Requires Go 1.22+. Standard library only.

```console
$ make check
$ make serve
```

## Local API

| Route | Description |
|---|---|
| `GET /` | Trilingual web interface |
| `GET /api/health` | Health check |
| `GET /api/demo` | Deterministic offline demo as JSON |
| `POST /api/score` | Main calculation from a JSON body |

`GET /api/health` returns `{"ok":true,"agente":"ara1764","porta":17640}`.

## Tests

Trilingual UI (EN default, PT, ES; choice saved in localStorage), core logic, local API and deterministic chart are covered by the test suite.

```console
$ make test
$ make check
```

## Privacy

Runs only on `127.0.0.1:17640`. No account, no telemetry, no external network, zero dependencies — your data never leaves this machine.

## Honest limits & safety

Scoring and sight-mark aid only. Shoot only at a proper range with a safe backstop, follow range commands and local law, and never draw toward anything you do not intend to shoot. Sight suggestions are estimates from your logged arrows.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
