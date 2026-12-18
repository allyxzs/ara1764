# ARA 1764 — Archery Score Lab

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![Demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1764 logo" width="96">

**Pontue as séries, leia o agrupamento e ajuste a mira com evidência.**

## O que faz

Laboratório de séries, agrupamento e marcas de mira do tiro com arco. Pontue as séries, leia o agrupamento e ajuste a mira com evidência.
Interface: target face rings — dark premium dashboard, accent `#a78bfa`, fully trilingual (English by default, Português, Español).

## Demo offline (saída real)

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

## Gráfico

![Chart](assets/grafico.svg)

## Como rodar

Requer Go 1.22+. Só biblioteca padrão.

```console
$ make check
$ make serve
```

## API local

| Rota | Descrição |
|---|---|
| `GET /` | Interface web trilíngue |
| `GET /api/health` | Verificação de saúde |
| `GET /api/demo` | Demo offline determinística em JSON |
| `POST /api/score` | Cálculo principal a partir de JSON |

`GET /api/health` returns `{"ok":true,"agente":"ara1764","porta":17640}`.

## Testes

Interface trilíngue (EN padrão, PT, ES; escolha salva em localStorage), núcleo, API local e gráfico determinístico são cobertos pelos testes.

```console
$ make test
$ make check
```

## Privacidade

Roda apenas em `127.0.0.1:17640`. Sem conta, sem telemetria, sem rede externa, zero dependências — seus dados nunca saem desta máquina.

## Limites honestos e segurança

Apenas ajuda de pontuação e mira. Atire só em estande adequado com para-balas seguro, siga os comandos do estande e a lei local, e nunca aponte para algo que não pretende atingir. Sugestões de mira são estimativas das flechas registradas.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
